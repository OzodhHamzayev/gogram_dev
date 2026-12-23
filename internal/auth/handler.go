package auth

import (
	"context"
	"errors"
	"gogram/internal/middleware"
	"gogram/internal/models"
	"gogram/internal/platform/httpx"
	"gogram/internal/user"
	"log/slog"
	"net/http"
	"strconv"
	"time"
)

type UserStore interface {
	GetByID(ctx context.Context, id int) (*user.User, error)
	FindOrCreateByEmail(ctx context.Context, email string) (int, error)
}

type OAuthAccountStore interface {
	FindOrCreateGoogleUser(ctx context.Context, gu *GoogleUser) (int, error)
}

type SessionStore interface {
	Create(ctx context.Context, subscriberID int, tokenHash []byte, userAgent, ip string, expiresAt time.Time) error
	FindByTokenHash(ctx context.Context, tokenHash []byte) (int64, int, error)
	Revoke(ctx context.Context, tokenHash []byte) error
	ListActive(ctx context.Context, subscriberID int) ([]Session, error)
	RevokeOwned(ctx context.Context, id int64, subscriberID int) (bool, error)
}

type Handler struct {
	GoogleOAuth   GoogleOAuthService
	OAuthAccounts OAuthAccountStore
	Users         UserStore
	Sessions      SessionStore

	GoogleRedirectURL string

	FrontendURL  string
	CookieSecure bool

	OTP OTP
}

type userResponse struct {
	ID          string `json:"id"`
	DisplayName string `json:"displayName"`
	Email       string `json:"email,omitempty"`
	AvatarURL   string `json:"avatarUrl,omitempty"`
}

type OTP interface {
	Start(ctx context.Context, rawEmail string) error
	Verify(ctx context.Context, rawEmail, code string) (string, error)
}

func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	subscriberID, ok := middleware.SubscriberID(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "UNAUTHENTICATED", "Not signed in.")
		return
	}

	user, err := h.Users.GetByID(r.Context(), subscriberID)
	if errors.Is(err, models.ErrNotFound) {
		httpx.WriteError(w, http.StatusUnauthorized, "UNAUTHENTICATED", "Not signed in.")
		return
	}
	if err != nil {
		slog.Error("load current user failed", "err", err)
		httpx.WriteError(w, http.StatusInternalServerError, "INTERNAL", "Internal server error.")
		return
	}

	displayName := user.Name
	if displayName == "" {
		displayName = user.Email
	}
	httpx.WriteJSON(w, http.StatusOK, userResponse{
		ID:          strconv.FormatInt(user.ID, 10),
		DisplayName: displayName,
		Email:       user.Email,
		AvatarURL:   user.AvatarURL,
	})
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(middleware.SessionCookieName); err == nil && c.Value != "" {
		if err := h.Sessions.Revoke(r.Context(), middleware.HashToken(c.Value)); err != nil {
			slog.Error("revoke session failed", "err", err)
			httpx.WriteError(w, http.StatusInternalServerError, "INTERNAL", "Internal server error.")
			return
		}
	}
	h.ClearSessionCookie(w)
	h.setCookie(w, loggedOutCookieName, "1", int(sessionTTL.Seconds()))
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) ClearSessionCookie(w http.ResponseWriter) {
	h.clearCookie(w, middleware.SessionCookieName)
}
