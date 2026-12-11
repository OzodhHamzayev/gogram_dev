package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"gogram/internal/models"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"google.golang.org/api/option"
	"google.golang.org/api/idtoken"
)

const googleTokenURL = "https://oauth2.googleapis.com/token"

// defaultHTTPClient has a timeout so a slow Google response can't hang the request.
var defaultHTTPClient = &http.Client{Timeout: 10 * time.Second}

type GoogleOAuthService struct {
	ClientID     string
	RedirectURL  string
	ClientSecret string

	// HTTPClient is optional; nil means defaultHTTPClient.
	HTTPClient *http.Client
}



func (g *GoogleOAuthService) AuthURL(
	state string,
	codeChallenge string,
	selectAccount bool,
) string {
	params := url.Values{}

	params.Add("client_id", g.ClientID)
	params.Add("redirect_uri", g.RedirectURL)
	params.Add("response_type", "code")
	params.Add("scope", "openid email profile")
	params.Add("state", state)
	params.Add("code_challenge", codeChallenge)
	params.Add("code_challenge_method", "S256")
	// Without prompt, Google silently re-authorizes a user who is still signed in
	// to Google and has consented before, so logout looks like it did nothing.
	// select_account always shows the account chooser.
	params.Add("prompt", "consent")

	return "https://accounts.google.com/o/oauth2/v2/auth?" + params.Encode()
}

func (g *GoogleOAuthService) ExchangeCode(ctx context.Context, code, codeVerifier string) (*models.GoogleToken, error) {
	data := url.Values{}
	data.Set("code", code)
	data.Set("code_verifier", codeVerifier)
	data.Set("client_id", g.ClientID)
	data.Set("client_secret", g.ClientSecret)
	data.Set("redirect_uri", g.RedirectURL)
	data.Set("grant_type", "authorization_code")

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, googleTokenURL, strings.NewReader(data.Encode()))
	if err != nil {
		return nil, fmt.Errorf("build token request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")

	resp, err := g.client().Do(req)
	if err != nil {
		return nil, fmt.Errorf("send token request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, fmt.Errorf("read token response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		var e struct {
			Error       string `json:"error"`
			Description string `json:"error_description"`
		}
		_ = json.Unmarshal(body, &e)
		return nil, fmt.Errorf("google token endpoint: status %d: %s: %s", resp.StatusCode, e.Error, e.Description)
	}

	var token models.GoogleToken
	if err := json.Unmarshal(body, &token); err != nil {
		return nil, fmt.Errorf("decode token response: %w", err)
	}
	if token.AccessToken == "" {
		return nil, errors.New("google token response has no access_token")
	}

	return &token, nil
}

func (g *GoogleOAuthService) client() *http.Client {
	if g.HTTPClient != nil {
		return g.HTTPClient
	}
	return defaultHTTPClient
}



func (g *GoogleOAuthService) VerifyIDToken(ctx context.Context, rawIDToken string) (*models.GoogleUser, error) {
	if rawIDToken == "" {
		return nil, errors.New("id_token is empty")
	}

	validator, err := idtoken.NewValidator(ctx, option.WithHTTPClient(g.client()))
	if err != nil {
		return nil, fmt.Errorf("create id_token validator: %w", err)
	}

	payload, err := validator.Validate(ctx, rawIDToken, g.ClientID)
	if err != nil {
		return nil, fmt.Errorf("validate id_token: %w", err)
	}

	email, _ := payload.Claims["email"].(string)
	emailVerified, _ := payload.Claims["email_verified"].(bool)
	name, _ := payload.Claims["name"].(string)
	picture, _ := payload.Claims["picture"].(string)

	if payload.Subject == "" {
		return nil, errors.New("id_token has no subject")
	}
	if !emailVerified {
		return nil, errors.New("google email is not verified")
	}
	return &models.GoogleUser{
		Sub:           payload.Subject,
		Email:         email,
		EmailVerified: emailVerified,
		Name:          name,
		Picture:       picture,
	}, nil
}
