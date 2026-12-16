package middleware

import (
	"encoding/json"
	"net/http"
	"net/url"
)

// RequireSameOrigin POST/PUT/PATCH/DELETE so'rovlarida Origin (bo'lmasa Referer)
// frontendURL bilan bir xil ekanini tekshiradi. GET/HEAD/OPTIONS tekshirilmaydi.
func RequireSameOrigin(frontendURL string) func(http.Handler) http.Handler {
	allowed := originOf(frontendURL)
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.Method {
			case http.MethodGet, http.MethodHead, http.MethodOptions:
				next.ServeHTTP(w, r)
				return
			}

			origin := requestOrigin(r)
			if origin == "" || origin == "null" || origin != allowed {
				forbidden(w)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func originOf(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return ""
	}
	return u.Scheme + "://" + u.Host
}

func requestOrigin(r *http.Request) string {
	if o := r.Header.Get("Origin"); o != "" {
		return o
	}
	return originOf(r.Header.Get("Referer"))
}

func forbidden(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusForbidden)
	_ = json.NewEncoder(w).Encode(map[string]string{
		"code":    "FORBIDDEN_ORIGIN",
		"message": "Request origin is not allowed.",
	})
}
