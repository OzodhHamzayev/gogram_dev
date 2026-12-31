package user

import (
	"errors"
	"gogram/internal/models"
	"gogram/internal/platform/httpx"
	"log/slog"
	"net/http"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

type profileResponse struct {
	ID       int64  `json:"id,string"`
	Name     string `json:"name"`
	Username string `json:"username"`
	Bio      string `json:"bio"`
}

func (h *Handler) GetProfile(w http.ResponseWriter, r *http.Request) {
	u, err := h.service.GetByUsername(r.Context(), r.PathValue("username"))
	if errors.Is(err, models.ErrNotFound) {
		httpx.WriteError(w, http.StatusNotFound, "USER_NOT_FOUND", "User not found.")
		return
	}
	if err != nil {
		slog.Error("load profile failed", "err", err)
		httpx.WriteError(w, http.StatusInternalServerError, "INTERNAL", "Internal server error.")
		return
	}

	httpx.WriteJSON(w, http.StatusOK, profileResponse{
		ID:       u.ID,
		Name:     u.Name,
		Username: u.Username,
		Bio:      u.Bio,
	})
}
