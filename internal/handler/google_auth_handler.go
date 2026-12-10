package handler

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"gogram/internal/models"
	"log"
	"log/slog"
	"net/http"
	"net/url"
)

type GoogleOAuthService interface {
	AuthURL(state string, codeChallenge string) string
	ExchangeCode(ctx context.Context, code, codeVerifier string) (*models.GoogleToken, error)
	VerifyIDToken(ctx context.Context, rawIDToken string) (*models.GoogleUser, error)
}

func (h *Handler) GoogleLogin(w http.ResponseWriter, r *http.Request) {
	slog.Debug("google login started", "remote_addr", r.RemoteAddr)

	// Cookies are per host: localhost and 127.0.0.1 are different sites. If the
	// login was opened on another host than the callback, move to the callback's
	// host first, otherwise the oauth_state cookie is missing on the callback.
	if cb, err := url.Parse(h.GoogleRedirectURL); err == nil && cb.Host != "" && r.Host != cb.Host {
		target := cb.Scheme + "://" + cb.Host + r.URL.RequestURI()
		slog.Debug("redirecting login to callback host", "from", r.Host, "to", cb.Host)
		http.Redirect(w, r, target, http.StatusFound)
		return
	}
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		slog.Error("failed to generate oauth state", "err", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	state := base64.RawURLEncoding.EncodeToString(b)

	cookie := &http.Cookie{
		Name:     "oauth_state",
		Value:    state,
		Path:     "/",
		HttpOnly: true,
		Secure:   false,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   300,
	}

	b = make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		slog.Error("failed to generate pkce code verifier", "err", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	codeVerifier := base64.RawURLEncoding.EncodeToString(b)

	verifierCookie := &http.Cookie{
		Name:     "oauth_verifier",
		Value:    codeVerifier,
		Path:     "/",
		HttpOnly: true,
		Secure:   false,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   300,
	}

	sum := sha256.Sum256([]byte(codeVerifier))

	codeChallenge := base64.RawURLEncoding.EncodeToString(sum[:])

	http.SetCookie(w, cookie)
	http.SetCookie(w, verifierCookie)

	authURL := h.GoogleOAuth.AuthURL(state, codeChallenge)

	slog.Info("redirecting to google oauth", "remote_addr", r.RemoteAddr)

	http.Redirect(w, r, authURL, http.StatusTemporaryRedirect)
}

func (h *Handler) GoogleCallback(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	state := query.Get("state")
	code := query.Get("code")

	stateCookie, err := r.Cookie("oauth_state")

	if err != nil {
		slog.Warn("oauth state cookie missing", "err", err, "remote_addr", r.RemoteAddr)
		http.Error(w, "OAuth session expired or missing, please log in again", http.StatusBadRequest)
		return
	}
	verifierCookie, err := r.Cookie("oauth_verifier")

	if err != nil {
		slog.Warn("oauth verifier cookie missing", "err", err, "remote_addr", r.RemoteAddr)
		http.Error(w, "verifier not should be empty", http.StatusBadRequest)
		return
	}

	if state != stateCookie.Value {
		slog.Warn("oauth state mismatch", "remote_addr", r.RemoteAddr)
		http.Error(w, "Invalid OAuth state", http.StatusBadRequest)
		return
	}

	if code == "" || state == "" {
		slog.Warn("oauth callback missing code or state", "remote_addr", r.RemoteAddr)
		http.Error(w, "Missing code or state", http.StatusBadRequest)
		return
	}

	// TODO: use the token to fetch the Google user, then create a session.
	token, err := h.GoogleOAuth.ExchangeCode(r.Context(), code, verifierCookie.Value)
	if err != nil {
		slog.Error("google token exchange failed", "err", err)
		http.Error(w, "Token exchange failed", http.StatusInternalServerError)
		return
	}

	googleUser, err := h.GoogleOAuth.VerifyIDToken(r.Context(), token.IDToken)
	if err != nil {
		slog.Error("failed to verify id token", "err", err)
		http.Error(w, "Failed to verify id token", http.StatusUnauthorized)
		return
	}

	log.Print(googleUser.Sub)
	log.Print(googleUser.Email)
	log.Print(googleUser.EmailVerified)
	log.Print(googleUser.Name)
	log.Print(googleUser.Picture)


	slog.Info("google oauth callback succeeded")
	slog.Info("google oauth callback succeeded", "remote_addr", r.RemoteAddr)

}
