package routes

import (
	"gogram/internal/auth"
	"gogram/internal/chat"
	"net/http"
)

func SetupRoutes(h *auth.Handler, users *chat.ChatUser, requireAuth func(http.Handler) http.Handler) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /auth/google/login", h.GoogleLogin)
	mux.HandleFunc("GET /auth/google/callback", h.GoogleCallback)

	mux.HandleFunc("POST /api/auth/google/start", h.GoogleStart)
	mux.Handle("GET /api/auth/me", requireAuth(http.HandlerFunc(h.Me)))
	mux.HandleFunc("POST /api/auth/logout", h.Logout)

	mux.Handle("GET /api/sessions", requireAuth(http.HandlerFunc(h.ListSessions)))
	mux.Handle("DELETE /api/sessions/{id}", requireAuth(http.HandlerFunc(h.EndSession)))

	mux.HandleFunc("POST /api/auth/otp/start", h.OTPStart)
	mux.HandleFunc("POST /api/auth/otp/verify", h.OTPVerify)

	mux.Handle("GET /api/users", requireAuth(http.HandlerFunc(users.SearchUser)))
	return mux
}
