package routes

import (
	"gogram/internal/handler"
	"net/http"
)

func SetupRoutes(h *handler.Handler, auth func(http.Handler) http.Handler) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /auth/google/login", h.GoogleLogin)
	mux.HandleFunc("GET /auth/google/callback", h.GoogleCallback)

	mux.HandleFunc("POST /api/auth/google/start", h.GoogleStart)
	mux.Handle("GET /api/auth/me", auth(http.HandlerFunc(h.Me)))
	mux.HandleFunc("POST /api/auth/logout", h.Logout)

	return mux
}
