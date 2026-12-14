package handler

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"gogram/internal/models"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	SessionCookieName = "session"
	sessionTTL        = 30 * 24 * time.Hour

	returnToCookieName = "oauth_return_to"
	oauthCookieMaxAge  = 300 // 5 daqiqa

	// loggedOutCookieName is set by Logout. While it is present, the next Google
	// login shows the account chooser instead of signing in silently.
	loggedOutCookieName = "logged_out"
)

type GoogleOAuthService interface {
	AuthURL(state string, codeChallenge string, selectAccount bool) string
	ExchangeCode(ctx context.Context, code, codeVerifier string) (*models.GoogleToken, error)
	VerifyIDToken(ctx context.Context, rawIDToken string) (*models.GoogleUser, error)
}

// GoogleLogin — GET /auth/google/login: brauzerni to'g'ridan-to'g'ri Google'ga yuboradi.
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

	authURL, err := h.beginGoogleOAuth(w, r, "/")
	if err != nil {
		slog.Error("failed to start google oauth", "err", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	slog.Info("redirecting to google oauth", "remote_addr", r.RemoteAddr)
	http.Redirect(w, r, authURL, http.StatusTemporaryRedirect)
}

// GoogleStart — POST /api/auth/google/start (frontend kontrakti).
// Body: { "returnTo": "/chats" }. Javob: { "authorizationUrl": "https://accounts.google.com/..." }.
func (h *Handler) GoogleStart(w http.ResponseWriter, r *http.Request) {
	var body struct {
		ReturnTo string `json:"returnTo"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "Invalid JSON body.")
		return
	}

	// OAuth cookie'lari shu so'rov kelgan hostga yoziladi. Callback boshqa hostda
	// bo'lsa (localhost va 127.0.0.1), callback'da cookie topilmaydi.
	if cb, err := url.Parse(h.GoogleRedirectURL); err == nil && cb.Host != "" && r.Host != cb.Host {
		slog.Error("api host differs from google callback host", "api_host", r.Host, "callback_host", cb.Host)
		writeError(w, http.StatusInternalServerError, "OAUTH_MISCONFIGURED",
			"API host ("+r.Host+") must match the Google callback host ("+cb.Host+").")
		return
	}

	authURL, err := h.beginGoogleOAuth(w, r, safeReturnPath(body.ReturnTo))
	if err != nil {
		slog.Error("failed to start google oauth", "err", err)
		writeError(w, http.StatusInternalServerError, "INTERNAL", "Internal server error.")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"authorizationUrl": authURL})
}

// beginGoogleOAuth state, PKCE verifier va returnTo cookie'larini o'rnatadi
// va Google'ning avtorizatsiya URL'ini qaytaradi. Foydalanuvchi logout qilgan
// bo'lsa (logged_out cookie), Google akkaunt tanlash oynasini ko'rsatadi.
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

	setOAuthCookie(w, "oauth_state", state)
	setOAuthCookie(w, "oauth_verifier", codeVerifier)
	setOAuthCookie(w, returnToCookieName, url.QueryEscape(returnTo))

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
		http.Error(w, "OAuth session expired or missing, please log in again", http.StatusBadRequest)
		return
	}

	verifierCookie, err := r.Cookie("oauth_verifier")
	if err != nil {
		slog.Warn("oauth verifier cookie missing", "err", err, "remote_addr", r.RemoteAddr)
		http.Error(w, "OAuth session expired or missing, please log in again", http.StatusBadRequest)
		return
	}

	if code == "" || state == "" {
		slog.Warn("oauth callback missing code or state", "remote_addr", r.RemoteAddr)
		http.Error(w, "Missing code or state", http.StatusBadRequest)
		return
	}

	if state != stateCookie.Value {
		slog.Warn("oauth state mismatch", "remote_addr", r.RemoteAddr)
		http.Error(w, "Invalid OAuth state", http.StatusBadRequest)
		return
	}

	returnTo := "/"
	if c, err := r.Cookie(returnToCookieName); err == nil {
		if v, err := url.QueryUnescape(c.Value); err == nil {
			returnTo = safeReturnPath(v)
		}
	}

	// Cookie'lar bir martalik: ishlatildi, endi o'chiramiz.
	clearCookie(w, "oauth_state")
	clearCookie(w, "oauth_verifier")
	clearCookie(w, returnToCookieName)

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

	subscriberID, err := h.Users.FindOrCreateGoogleUser(r.Context(), googleUser)
	if err != nil {
		slog.Error("find or create google user failed", "err", err)
		http.Error(w, "Login failed", http.StatusInternalServerError)
		return
	}

	// Session token: 32 tasodifiy bayt. Cookie'ga tokenning o'zi,
	// bazaga esa faqat SHA256 hash'i yoziladi.
	sessionToken, err := randomToken()
	if err != nil {
		slog.Error("failed to generate session token", "err", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	expiresAt := time.Now().Add(sessionTTL)

	if err := h.Sessions.Create(r.Context(), subscriberID, hashToken(sessionToken), r.UserAgent(), clientIP(r), expiresAt); err != nil {
		slog.Error("failed to create session", "err", err)
		http.Error(w, "Login failed", http.StatusInternalServerError)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookieName,
		Value:    sessionToken,
		Path:     "/",
		HttpOnly: true,
		Secure:   false, // TODO: productionda (HTTPS) true bo'lishi kerak
		SameSite: http.SameSiteLaxMode,
		Expires:  expiresAt,
	})

	clearCookie(w, loggedOutCookieName)

	slog.Info("google oauth login succeeded", "subscriber_id", subscriberID, "remote_addr", r.RemoteAddr)

	http.Redirect(w, r, strings.TrimRight(h.FrontendURL, "/")+returnTo, http.StatusFound)
}

// safeReturnPath faqat shu ilovaning ichidagi yo'lni qabul qiladi ("/chats").
// "//evil.com" yoki "https://evil.com" kabi tashqi manzillar "/" ga aylanadi
// (open redirect himoyasi).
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

func hashToken(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}

func setOAuthCookie(w http.ResponseWriter, name, value string) {
	http.SetCookie(w, &http.Cookie{
		Name:     name,
		Value:    value,
		Path:     "/",
		HttpOnly: true,
		Secure:   false,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   oauthCookieMaxAge,
	})
}

func clearCookie(w http.ResponseWriter, name string) {
	http.SetCookie(w, &http.Cookie{
		Name:     name,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		MaxAge:   -1,
	})
}

// clientIP r.RemoteAddr ("ip:port") dan IP qismini oladi; bo'lmasa "".
func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return ""
	}
	return host
}


