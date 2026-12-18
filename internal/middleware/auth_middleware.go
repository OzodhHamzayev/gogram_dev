package middleware

import (
	"context"
	"crypto/sha256"
	"errors"
	"gogram/internal/platform/httpx"
	"log/slog"
	"net/http"

	"gogram/internal/models"
)

// SessionCookieName session token saqlanadigan cookie nomi.
const SessionCookieName = "session"

// SessionFinder token hash bo'yicha faol sessiyani topadi.
// Topilmasa models.ErrNotFound (yoki uni o'rab olgan xato) qaytaradi.
type SessionFinder interface {
	FindByTokenHash(ctx context.Context, tokenHash []byte) (sessionID int64, subscriberID int, err error)
}

type ctxKey int

const (
	subscriberKey ctxKey = iota
	sessionKey
)

// HashToken session tokenining SHA-256 hash'i. Bazada faqat shu saqlanadi.
func HashToken(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}

// RequireAuth session cookie'ni tekshiradi va subscriberID, sessionID ni context'ga qo'yadi.
// Sessiya topilmasa clearCookie chaqiriladi va 401 UNAUTHENTICATED qaytadi.
func RequireAuth(store SessionFinder, clearCookie func(http.ResponseWriter)) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			c, err := r.Cookie(SessionCookieName)
			if err != nil || c.Value == "" {
				httpx.WriteError(w, http.StatusUnauthorized, "UNAUTHENTICATED", "Not signed in.")
				return
			}

			sessionID, subscriberID, err := store.FindByTokenHash(r.Context(), HashToken(c.Value))
			if errors.Is(err, models.ErrNotFound) {
				clearCookie(w)
				httpx.WriteError(w, http.StatusUnauthorized, "UNAUTHENTICATED", "Session expired.")
				return
			}
			if err != nil {
				slog.Error("session lookup failed", "err", err)
				httpx.WriteError(w, http.StatusInternalServerError, "INTERNAL", "Internal server error.")
				return
			}

			ctx := WithAuth(r.Context(), subscriberID, sessionID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// WithAuth context'ga subscriberID va sessionID qo'yadi (middleware va testlar uchun).
func WithAuth(ctx context.Context, subscriberID int, sessionID int64) context.Context {
	ctx = context.WithValue(ctx, subscriberKey, subscriberID)
	return context.WithValue(ctx, sessionKey, sessionID)
}

// SubscriberID RequireAuth qo'ygan foydalanuvchi ID'si.
func SubscriberID(ctx context.Context) (int, bool) {
	id, ok := ctx.Value(subscriberKey).(int)
	return id, ok
}

// SessionID RequireAuth qo'ygan sessiya ID'si.
func SessionID(ctx context.Context) (int64, bool) {
	id, ok := ctx.Value(sessionKey).(int64)
	return id, ok
}
