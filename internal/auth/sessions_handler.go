package auth

import (
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"gogram/internal/middleware"
	"gogram/internal/platform/httpx"
)


type sessionResponse struct {
	ID           string `json:"id"`
	Device       string `json:"device"`
	LastActivity string `json:"lastActivity"`
	Current      bool   `json:"current"`

}

func (h *Handler) ListSessions(w http.ResponseWriter, r *http.Request) {
	subscriberID, ok1 := middleware.SubscriberID(r.Context())
	currentID, ok2 := middleware.SessionID(r.Context())
	if !ok1 || !ok2 {
		httpx.WriteError(w, http.StatusUnauthorized, "UNAUTHENTICATED", "Not signed in.")
		return
	}

	sessions, err := h.Sessions.ListActive(r.Context(), subscriberID)
	if err != nil {
		slog.Error("list sessions failed", "err", err)
		httpx.WriteError(w, http.StatusInternalServerError, "INTERNAL", "Internal server error.")
		return
	}

	resp := make([]sessionResponse, 0, len(sessions))
	for _, s := range sessions {
		device := s.UserAgent
		if device == "" {
			device = "Unknown device"
		}
		resp = append(resp, sessionResponse{
			ID:           strconv.FormatInt(s.ID, 10),
			Device:       device,
			LastActivity: s.LastSeenAt.UTC().Format(time.RFC3339),
			Current:      s.ID == currentID,
		})
	}
	httpx.WriteJSON(w, http.StatusOK, resp)
}

func (h *Handler) EndSession(w http.ResponseWriter, r *http.Request) {
	subscriberID, ok1 := middleware.SubscriberID(r.Context())
	currentID, ok2 := middleware.SessionID(r.Context())
	if !ok1 || !ok2 {
		httpx.WriteError(w, http.StatusUnauthorized, "UNAUTHENTICATED", "Not signed in.")
		return
	}

	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		httpx.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "Invalid session id.")
		return
	}

	if id == currentID {
		httpx.WriteError(w, http.StatusConflict, "CURRENT_SESSION", "Use logout to end the current session.")
		return
	}

	found, err := h.Sessions.RevokeOwned(r.Context(), id, subscriberID)
	if err != nil {
		slog.Error("revoke session failed", "err", err, "session_id", id)
		httpx.WriteError(w, http.StatusInternalServerError, "INTERNAL", "Internal server error.")
		return
	}
	if !found {
		httpx.WriteError(w, http.StatusNotFound, "NOT_FOUND", "Session not found.")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
