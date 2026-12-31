package chat

import (
	"errors"
	"gogram/internal/middleware"
	"gogram/internal/models"
	"gogram/internal/platform/httpx"
	"log/slog"
	"net/http"
	"strings"
)

type ChatUser struct {
	service *ChatService
}

func NewChatUser(service *ChatService) *ChatUser {
	return &ChatUser{service: service}
}

func (h *ChatUser) SearchUser(w http.ResponseWriter, r *http.Request) {
	search := strings.TrimSpace(r.URL.Query().Get("search"))
	if search == "" {
		httpx.WriteError(w, http.StatusBadRequest, "EMPTY_SEARCH", "Search text is required.")
		return
	}

	users, err := h.service.SearchUserByUsername(r.Context(), search)
	if err != nil {
		slog.Error("search users failed", "err", err)
		httpx.WriteError(w, http.StatusInternalServerError, "INTERNAL", "Internal server error.")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, users)
}

func (h *ChatUser) OpenPrivateChat(w http.ResponseWriter, r *http.Request) {
	var body struct {
		UserID int64 `json:"user_id,string"`
	}
	if err := httpx.DecodeJSON(w, r, &body); err != nil {
		return
	}

	userID, _ := middleware.SubscriberID(r.Context())
	chatID, created, err := h.service.OpenPrivateChat(r.Context(), int64(userID), body.UserID)
	switch {
	case errors.Is(err, ErrSelfChat):
		httpx.WriteError(w, http.StatusBadRequest, "SELF_CHAT", "You cannot chat with yourself.")
		return
	case errors.Is(err, models.ErrNotFound):
		httpx.WriteError(w, http.StatusNotFound, "USER_NOT_FOUND", "User not found.")
		return
	case err != nil:
		slog.Error("open private chat failed", "err", err)
		httpx.WriteError(w, http.StatusInternalServerError, "INTERNAL", "Internal server error.")
		return
	}

	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	httpx.WriteJSON(w, status, struct {
		ChatID int64 `json:"chat_id,string"`
	}{chatID})

}
