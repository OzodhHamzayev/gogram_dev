package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"gogram/internal/middleware"
	"gogram/internal/platform/httpx"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	sessionTTL = 30 * 24 * time.Hour

	returnToCookieName = "oauth_return_to"
	oauthCookieMaxAge  = 300 // 5 daqiqa

	loggedOutCookieName = "logged_out"
)

type GoogleOAuthService interface {
	AuthURL(state string, codeChallenge string, selectAccount bool) string
	ExchangeCode(ctx context.Context, code, codeVerifier string) (*GoogleToken, error)
	VerifyIDToken(ctx context.Context, rawIDToken string) (*GoogleUser, error)
}

// GoogleLogin — GET /auth/google/login: brauzerni to'g'ridan-to'g'ri Google'ga yuboradi.
func (h *Handler) GoogleLogin(w http.ResponseWriter, r *http.Request) {
	slog.Debug("google login started", "remote_addr", r.RemoteAddr)

	if cb, err := url.Parse(h.GoogleRedirectURL); err == nil && cb.Host != "" && r.Host != cb.Host {
		target := cb.Scheme + "://" + cb.Host + r.URL.RequestURI()
		slog.Debug("redirecting login to callback host", "from", r.Host, "to", cb.Host)
		http.Redirect(w, r, target, http.StatusFound)
		return
	}

	authURL, err := h.beginGoogleOAuth(w, r, "/")
	if err != nil {
		slog.Error("failed to start google oauth", "err", err)
		httpx.WriteError(w, http.StatusInternalServerError, "INTERNAL", "Internal server error.")
		return
	}

	slog.Info("redirecting to google oauth", "remote_addr", r.RemoteAddr)
	http.Redirect(w, r, authURL, http.StatusTemporaryRedirect)
}

func (h *Handler) GoogleStart(w http.ResponseWriter, r *http.Request) {
	var body struct {
		ReturnTo string `json:"returnTo"`
	}
	if err := httpx.DecodeJSON(w, r, &body); err != nil {
		return
	}

	if cb, err := url.Parse(h.GoogleRedirectURL); err == nil && cb.Host != "" && r.Host != cb.Host {
		slog.Error("api host differs from google callback host", "api_host", r.Host, "callback_host", cb.Host)
		httpx.WriteError(w, http.StatusInternalServerError, "OAUTH_MISCONFIGURED",
			"API host ("+r.Host+") must match the Google callback host ("+cb.Host+").")
		return
	}

	authURL, err := h.beginGoogleOAuth(w, r, safeReturnPath(body.ReturnTo))
	if err != nil {
		slog.Error("failed to start google oauth", "err", err)
		httpx.WriteError(w, http.StatusInternalServerError, "INTERNAL", "Internal server error.")
		return
	}

	httpx.WriteJSON(w, http.StatusOK, map[string]string{"authorizationUrl": authURL})
}

func (h *Handler) beginGoogleOAuth(w http.ResponseWriter, r *http.Request, returnTo string) (string, error) {
	state, err := randomToken()
	if err != nil {
		return "", err
	}
	codeVerifier, err := randomToken()
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256([]byte(codeVerifier))
	codeChallenge := base64.RawURLEncoding.EncodeToString(sum[:])

	h.setCookie(w, "oauth_state", state, oauthCookieMaxAge)
	h.setCookie(w, "oauth_verifier", codeVerifier, oauthCookieMaxAge)
	h.setCookie(w, returnToCookieName, url.QueryEscape(returnTo), oauthCookieMaxAge)

	_, err = r.Cookie(loggedOutCookieName)
	selectAccount := err == nil

	return h.GoogleOAuth.AuthURL(state, codeChallenge, selectAccount), nil
}

func (h *Handler) GoogleCallback(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	state := query.Get("state")
	code := query.Get("code")

	stateCookie, err := r.Cookie("oauth_state")
	if err != nil {
		slog.Warn("oauth state cookie missing", "err", err, "remote_addr", r.RemoteAddr)
		httpx.WriteError(w, http.StatusBadRequest, "OAUTH_SESSION_EXPIRED", "OAuth session expired or missing, please log in again.")
		return
	}

	verifierCookie, err := r.Cookie("oauth_verifier")
	if err != nil {
		slog.Warn("oauth verifier cookie missing", "err", err, "remote_addr", r.RemoteAddr)
		httpx.WriteError(w, http.StatusBadRequest, "OAUTH_SESSION_EXPIRED", "OAuth session expired or missing, please log in again.")
		return
	}

	if code == "" || state == "" {
		slog.Warn("oauth callback missing code or state", "remote_addr", r.RemoteAddr)
		httpx.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "Missing code or state.")
		return
	}

	if state != stateCookie.Value {
		slog.Warn("oauth state mismatch", "remote_addr", r.RemoteAddr)
		httpx.WriteError(w, http.StatusBadRequest, "INVALID_STATE", "Invalid OAuth state.")
		return
	}

	returnTo := "/"
	if c, err := r.Cookie(returnToCookieName); err == nil {
		if v, err := url.QueryUnescape(c.Value); err == nil {
			returnTo = safeReturnPath(v)
		}
	}

	h.clearCookie(w, "oauth_state")
	h.clearCookie(w, "oauth_verifier")
	h.clearCookie(w, returnToCookieName)

	token, err := h.GoogleOAuth.ExchangeCode(r.Context(), code, verifierCookie.Value)
	if err != nil {
		slog.Error("google token exchange failed", "err", err)
		httpx.WriteError(w, http.StatusBadGateway, "OAUTH_EXCHANGE_FAILED", "Token exchange failed.")
		return
	}

	googleUser, err := h.GoogleOAuth.VerifyIDToken(r.Context(), token.IDToken)
	if err != nil {
		slog.Error("failed to verify id token", "err", err)
		httpx.WriteError(w, http.StatusUnauthorized, "UNAUTHENTICATED", "Failed to verify id token.")
		return
	}

	subscriberID, err := h.OAuthAccounts.FindOrCreateGoogleUser(r.Context(), googleUser)
	if err != nil {
		slog.Error("find or create google user failed", "err", err)
		httpx.WriteError(w, http.StatusInternalServerError, "INTERNAL", "Login failed.")
		return
	}

	// Session token: 32 tasodifiy bayt. Cookie'ga tokenning o'zi,
	// bazaga esa faqat SHA256 hash'i yoziladi.
	sessionToken, err := randomToken()
	if err != nil {
		slog.Error("failed to generate session token", "err", err)
		httpx.WriteError(w, http.StatusInternalServerError, "INTERNAL", "Internal server error.")
		return
	}
	expiresAt := time.Now().Add(sessionTTL)

	if err := h.Sessions.Create(r.Context(), subscriberID, middleware.HashToken(sessionToken), r.UserAgent(), clientIP(r), expiresAt); err != nil {
		slog.Error("failed to create session", "err", err)
		httpx.WriteError(w, http.StatusInternalServerError, "INTERNAL", "Login failed.")
		return
	}

	h.setCookie(w, middleware.SessionCookieName, sessionToken, int(sessionTTL.Seconds()))
	h.clearCookie(w, loggedOutCookieName)

	slog.Info("google oauth login succeeded", "subscriber_id", subscriberID, "remote_addr", r.RemoteAddr)

	http.Redirect(w, r, strings.TrimRight(h.FrontendURL, "/")+returnTo, http.StatusFound)
}

func (h *Handler) setCookie(w http.ResponseWriter, name, value string, maxAge int) {
	http.SetCookie(w, &http.Cookie{
		Name:     name,
		Value:    value,
		Path:     "/",
		HttpOnly: true,
		Secure:   h.CookieSecure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   maxAge,
	})
}

func safeReturnPath(p string) string {
	if !strings.HasPrefix(p, "/") || strings.HasPrefix(p, "//") || strings.ContainsAny(p, "\\\r\n") {
		return "/"
	}
	return p
}

func randomToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", errors.New("generate random token: " + err.Error())
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func (h *Handler) clearCookie(w http.ResponseWriter, name string) {
	h.setCookie(w, name, "", -1)
}

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return ""
	}
	return host
}
