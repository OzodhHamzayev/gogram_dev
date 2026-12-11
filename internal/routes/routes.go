package routes

import (
	"gogram/internal/handler"
	"net/http"
)

func SetupRoutes(h *handler.Handler) *http.ServeMux {
	mux := http.NewServeMux()

	// Google bu manzillarni to'g'ridan-to'g'ri ochadi (Google Console'da ro'yxatdan o'tgan),
	// shuning uchun ular /api prefiksisiz qoladi.
	mux.HandleFunc("GET /auth/google/login", h.GoogleLogin)
	mux.HandleFunc("GET /auth/google/callback", h.GoogleCallback)

	// Frontend API (VITE_API_BASE_URL = http://127.0.0.1:8080/api).
	mux.HandleFunc("POST /api/auth/google/start", h.GoogleStart)
	mux.HandleFunc("GET /api/auth/me", h.Me)
	mux.HandleFunc("POST /api/auth/logout", h.Logout)

	return mux
}
