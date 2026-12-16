package handler

import (
	"context"
	"errors"
	"gogram/internal/middleware"
	"gogram/internal/models"
	"log/slog"
	"net/http"
	"strconv"
	"time"
)

type UserStore interface {
	FindOrCreateGoogleUser(ctx context.Context, gu *models.GoogleUser) (int, error)
	GetByID(ctx context.Context, id int) (*models.User, error)
}

type SessionStore interface {
	Create(ctx context.Context, subscriberID int, tokenHash []byte, userAgent, ip string, expiresAt time.Time) error
	FindByTokenHash(ctx context.Context, tokenHash []byte) (int64, int, error)
	Revoke(ctx context.Context, tokenHash []byte) error
}

type Handler struct {
	GoogleOAuth GoogleOAuthService
	Users       UserStore
	Sessions    SessionStore

	GoogleRedirectURL string

	FrontendURL  string
	CookieSecure bool
}

type userResponse struct {
	ID          string `json:"id"`
	DisplayName string `json:"displayName"`
	Email       string `json:"email,omitempty"`
	AvatarURL   string `json:"avatarUrl,omitempty"`
}

func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	subscriberID, ok := middleware.SubscriberID(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "UNAUTHENTICATED", "Not signed in.")
		return
	}

	user, err := h.Users.GetByID(r.Context(), subscriberID)
	if errors.Is(err, models.ErrNotFound) {
		writeError(w, http.StatusUnauthorized, "UNAUTHENTICATED", "Not signed in.")
		return
	}
	if err != nil {
		slog.Error("load current user failed", "err", err)
		writeError(w, http.StatusInternalServerError, "INTERNAL", "Internal server error.")
		return
	}

	displayName := user.Name
	if displayName == "" {
		displayName = user.Email
	}
	writeJSON(w, http.StatusOK, userResponse{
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
			writeError(w, http.StatusInternalServerError, "INTERNAL", "Internal server error.")
			return
		}
	}
	h.ClearSessionCookie(w)
	h.setCookie(w, loggedOutCookieName, "1", int(sessionTTL.Seconds()))
	w.WriteHeader(http.StatusNoContent)
}

// ClearSessionCookie session cookie'ni o'chiradi (RequireAuth middleware ham ishlatadi).
func (h *Handler) ClearSessionCookie(w http.ResponseWriter) {
	h.clearCookie(w, middleware.SessionCookieName)
}
