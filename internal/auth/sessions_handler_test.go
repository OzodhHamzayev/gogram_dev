package auth

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"gogram/internal/middleware"
)

type fakeSessionStore struct {
	sessions []Session
	owned    map[int64]bool

	gotListFor     int
	revokeCalls    int
	gotRevokeID    int64
	gotRevokeOwner int
}

func (f *fakeSessionStore) Create(context.Context, int, []byte, string, string, time.Time) error {
	return nil
}
func (f *fakeSessionStore) FindByTokenHash(context.Context, []byte) (int64, int, error) {
	return 0, 0, nil
}
func (f *fakeSessionStore) Revoke(context.Context, []byte) error { return nil }

func (f *fakeSessionStore) ListActive(_ context.Context, subscriberID int) ([]Session, error) {
	f.gotListFor = subscriberID
	return f.sessions, nil
}

func (f *fakeSessionStore) RevokeOwned(_ context.Context, id int64, subscriberID int) (bool, error) {
	f.revokeCalls++
	f.gotRevokeID = id
	f.gotRevokeOwner = subscriberID
	return f.owned[id], nil
}

const (
	testSubscriberID      = 42
	testCurrentSessionID  = int64(10)
	testOtherOwnSessionID = int64(11)
	testForeignSessionID  = int64(99)
)

func authedRequest(method, target string) *http.Request {
	req := httptest.NewRequest(method, target, nil)
	return req.WithContext(middleware.WithAuth(req.Context(), testSubscriberID, testCurrentSessionID))
}

func errorCode(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	var body struct {
		Code string `json:"code"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode error body: %v", err)
	}
	return body.Code
}

func TestListSessions_OK(t *testing.T) {
	last := time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC)
	store := &fakeSessionStore{sessions: []Session{
		{ID: testCurrentSessionID, UserAgent: "Mozilla/5.0 (X11; Linux x86_64) Chrome/157.0.0.0 Safari/537.36", LastSeenAt: last},
		{ID: testOtherOwnSessionID, UserAgent: "", LastSeenAt: last.Add(-time.Hour)},
	}}
	h := &Handler{Sessions: store}

	rec := httptest.NewRecorder()
	h.ListSessions(rec, authedRequest(http.MethodGet, "/api/sessions"))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if store.gotListFor != testSubscriberID {
		t.Fatalf("ListActive subscriberID = %d, want %d", store.gotListFor, testSubscriberID)
	}

	var got []sessionResponse
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("len = %d, want 2", len(got))
	}
	if got[0].ID != "10" || !got[0].Current {
		t.Errorf("first = %+v, want id \"10\" and current=true", got[0])
	}
	if got[1].ID != "11" || got[1].Current {
		t.Errorf("second = %+v, want id \"11\" and current=false", got[1])
	}
	if got[0].LastActivity != "2026-12-19T10:00:00Z" {
		t.Errorf("lastActivity = %q, want RFC3339 UTC", got[0].LastActivity)
	}
	if got[0].Device != "Chrome · Linux" {
		t.Errorf("device = %q, want \"Chrome · Linux\"", got[0].Device)
	}
}

func TestListSessions_EmptyIsArray(t *testing.T) {
	h := &Handler{Sessions: &fakeSessionStore{sessions: []Session{}}}

	rec := httptest.NewRecorder()
	h.ListSessions(rec, authedRequest(http.MethodGet, "/api/sessions"))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if body := rec.Body.String(); body != "[]\n" {
		t.Fatalf("body = %q, want \"[]\\n\"", body)
	}
}

func TestEndSession(t *testing.T) {
	tests := []struct {
		name        string
		id          string
		wantStatus  int
		wantCode    string
		wantRevoked bool
	}{
		{"current session -> 409", "10", http.StatusConflict, "SESSION_CURRENT", false},
		{"foreign session -> 404", "99", http.StatusNotFound, "NOT_FOUND", true},
		{"missing session -> 404", "12345", http.StatusNotFound, "NOT_FOUND", true},
		{"own other session -> 204", "11", http.StatusNoContent, "", true},
		{"non-numeric id -> 400", "abc", http.StatusBadRequest, "INVALID_REQUEST", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := &fakeSessionStore{owned: map[int64]bool{testOtherOwnSessionID: true}}
			h := &Handler{Sessions: store}

			req := authedRequest(http.MethodDelete, "/api/sessions/"+tt.id)
			req.SetPathValue("id", tt.id)
			rec := httptest.NewRecorder()
			h.EndSession(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if tt.wantCode != "" {
				if got := errorCode(t, rec); got != tt.wantCode {
					t.Errorf("code = %q, want %q", got, tt.wantCode)
				}
			}
			if tt.wantStatus == http.StatusNoContent && rec.Body.Len() != 0 {
				t.Errorf("204 body = %q, want empty", rec.Body.String())
			}

			if (store.revokeCalls > 0) != tt.wantRevoked {
				t.Fatalf("RevokeOwned called = %v, want %v", store.revokeCalls > 0, tt.wantRevoked)
			}
			if tt.wantRevoked && store.gotRevokeOwner != testSubscriberID {
				t.Errorf("RevokeOwned subscriberID = %d, want %d", store.gotRevokeOwner, testSubscriberID)
			}
		})
	}
}
