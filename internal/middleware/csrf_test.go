package middleware

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRequireSameOrigin(t *testing.T) {
	const front = "http://127.0.0.1:5173"

	tests := []struct {
		name    string
		method  string
		origin  string
		referer string
		want    int
	}{
		{"GET no origin", http.MethodGet, "", "", 200},
		{"GET foreign origin", http.MethodGet, "http://evil.com", "", 200},
		{"HEAD foreign origin", http.MethodHead, "http://evil.com", "", 200},
		{"OPTIONS", http.MethodOptions, "http://evil.com", "", 200},
		{"POST same origin", http.MethodPost, front, "", 200},
		{"POST foreign origin", http.MethodPost, "http://evil.com", "", 403},
		{"POST referer same", http.MethodPost, "", front + "/chats/1", 200},
		{"POST referer foreign", http.MethodPost, "", "http://evil.com/x", 403},
		{"POST no origin no referer", http.MethodPost, "", "", 403},
		{"POST origin null", http.MethodPost, "null", "", 403},
		{"POST other port", http.MethodPost, "http://127.0.0.1:5174", "", 403},
		{"POST localhost vs 127.0.0.1", http.MethodPost, "http://localhost:5173", "", 403},
		{"PUT foreign", http.MethodPut, "http://evil.com", "", 403},
		{"PATCH foreign", http.MethodPatch, "http://evil.com", "", 403},
		{"DELETE foreign", http.MethodDelete, "http://evil.com", "", 403},
		{"DELETE same origin", http.MethodDelete, front, "", 200},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			called := false
			next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				called = true
				w.WriteHeader(http.StatusOK)
			})

			req := httptest.NewRequest(tt.method, "/api/auth/logout", nil)
			if tt.origin != "" {
				req.Header.Set("Origin", tt.origin)
			}
			if tt.referer != "" {
				req.Header.Set("Referer", tt.referer)
			}
			rec := httptest.NewRecorder()

			RequireSameOrigin(front)(next).ServeHTTP(rec, req)

			if rec.Code != tt.want {
				t.Fatalf("status = %d, want %d", rec.Code, tt.want)
			}
			if tt.want == http.StatusForbidden {
				if called {
					t.Fatal("next handler was called on forbidden request")
				}
				var body map[string]string
				if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
					t.Fatalf("decode body: %v", err)
				}
				if body["code"] != "FORBIDDEN_ORIGIN" {
					t.Fatalf("code = %q, want FORBIDDEN_ORIGIN", body["code"])
				}
			} else if !called {
				t.Fatal("next handler was not called")
			}
		})
	}
}

func TestRequireSameOriginBadFrontendURL(t *testing.T) {
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})
	req := httptest.NewRequest(http.MethodPost, "/", nil)
	rec := httptest.NewRecorder()

	RequireSameOrigin("not a url")(next).ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", rec.Code)
	}
}
