package chat

import (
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
