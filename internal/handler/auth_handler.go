package handler

import (
	"context"
	"encoding/json"
	"errors"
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
	FindByTokenHash(ctx context.Context, tokenHash []byte) (int, error)
	Revoke(ctx context.Context, tokenHash []byte) error
}

type Handler struct {
	GoogleOAuth GoogleOAuthService
	Users       UserStore
	Sessions    SessionStore

	GoogleRedirectURL string

	FrontendURL string
}

type userResponse struct {
	ID          string `json:"id"`
	DisplayName string `json:"displayName"`
	Email       string `json:"email,omitempty"`
	AvatarURL   string `json:"avatarUrl,omitempty"`
}

func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	subscriberID, ok := h.currentSubscriber(w, r)
	if !ok {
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
	if c, err := r.Cookie(SessionCookieName); err == nil && c.Value != "" {
		if err := h.Sessions.Revoke(r.Context(), hashToken(c.Value)); err != nil {
			slog.Error("revoke session failed", "err", err)
			writeError(w, http.StatusInternalServerError, "INTERNAL", "Internal server error.")
			return
		}
	}
	clearCookie(w, SessionCookieName)
	http.SetCookie(w, &http.Cookie{
		Name:     loggedOutCookieName,
		Value:    "1",
		Path:     "/",
		HttpOnly: true,
		Secure:   false, // TODO: productionda (HTTPS) true bo'lishi kerak
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(sessionTTL.Seconds()),
	})
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) currentSubscriber(w http.ResponseWriter, r *http.Request) (int, bool) {
	c, err := r.Cookie(SessionCookieName)
	if err != nil || c.Value == "" {
		writeError(w, http.StatusUnauthorized, "UNAUTHENTICATED", "Not signed in.")
		return 0, false
	}

	subscriberID, err := h.Sessions.FindByTokenHash(r.Context(), hashToken(c.Value))
	if errors.Is(err, models.ErrNotFound) {
		clearCookie(w, SessionCookieName)
		writeError(w, http.StatusUnauthorized, "UNAUTHENTICATED", "Session expired.")
		return 0, false
	}
	if err != nil {
		slog.Error("session lookup failed", "err", err)
		writeError(w, http.StatusInternalServerError, "INTERNAL", "Internal server error.")
		return 0, false
	}
	return subscriberID, true
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]string{"code": code, "message": message})
}
