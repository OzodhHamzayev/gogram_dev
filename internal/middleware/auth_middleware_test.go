package middleware

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"gogram/internal/models"
)

type fakeSessions struct {
	sessionID    int64
	subscriberID int
	err          error
	gotHash      []byte
	calls        int
	touched      []int64 // [Claude] TouchLastSeen chaqirilgan sessionID'lar
}

func (f *fakeSessions) FindByTokenHash(_ context.Context, h []byte) (int64, int, error) {
	f.calls++
	f.gotHash = h
	return f.sessionID, f.subscriberID, f.err
}

// [Claude] SessionFinder'ga TouchLastSeen qo'shilgani uchun fake ham uni implement qiladi.
func (f *fakeSessions) TouchLastSeen(_ context.Context, sessionID int64) error {
	f.touched = append(f.touched, sessionID)
	return nil
}

type authResult struct {
	rec          *httptest.ResponseRecorder
	nextCalled   bool
	cleared      bool
	subscriberID int
	sessionID    int64
}

func runAuth(t *testing.T, store SessionFinder, cookie *http.Cookie) authResult {
	t.Helper()
	var res authResult
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		res.nextCalled = true
		res.subscriberID, _ = SubscriberID(r.Context())
		res.sessionID, _ = SessionID(r.Context())
	})
	clear := func(http.ResponseWriter) { res.cleared = true }

	req := httptest.NewRequest(http.MethodGet, "/api/auth/me", nil)
	if cookie != nil {
		req.AddCookie(cookie)
	}
	res.rec = httptest.NewRecorder()
	RequireAuth(store, clear)(next).ServeHTTP(res.rec, req)
	return res
}

func assertErrorCode(t *testing.T, rec *httptest.ResponseRecorder, status int, code string) {
	t.Helper()
	if rec.Code != status {
		t.Fatalf("status = %d, want %d", rec.Code, status)
	}
	var body map[string]string
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body["code"] != code {
		t.Fatalf("code = %q, want %q", body["code"], code)
	}
}

func TestRequireAuthNoCookie(t *testing.T) {
	store := &fakeSessions{}
	res := runAuth(t, store, nil)

	assertErrorCode(t, res.rec, http.StatusUnauthorized, "UNAUTHENTICATED")
	if res.nextCalled || store.calls != 0 || res.cleared {
		t.Fatalf("next=%v calls=%d cleared=%v, want all false/0", res.nextCalled, store.calls, res.cleared)
	}
}

func TestRequireAuthEmptyCookie(t *testing.T) {
	store := &fakeSessions{}
	res := runAuth(t, store, &http.Cookie{Name: SessionCookieName, Value: ""})

	assertErrorCode(t, res.rec, http.StatusUnauthorized, "UNAUTHENTICATED")
	if res.nextCalled || store.calls != 0 {
		t.Fatal("next or store was called for empty cookie")
	}
}

func TestRequireAuthSessionNotFound(t *testing.T) {
	store := &fakeSessions{err: fmt.Errorf("session: %w", models.ErrNotFound)}
	res := runAuth(t, store, &http.Cookie{Name: SessionCookieName, Value: "stale"})

	assertErrorCode(t, res.rec, http.StatusUnauthorized, "UNAUTHENTICATED")
	if !res.cleared {
		t.Fatal("cookie was not cleared")
	}
	if res.nextCalled {
		t.Fatal("next was called")
	}
}

func TestRequireAuthStoreError(t *testing.T) {
	store := &fakeSessions{err: errors.New("db down")}
	res := runAuth(t, store, &http.Cookie{Name: SessionCookieName, Value: "tok"})

	assertErrorCode(t, res.rec, http.StatusInternalServerError, "INTERNAL")
	if res.cleared {
		t.Fatal("cookie must not be cleared on DB error")
	}
	if res.nextCalled {
		t.Fatal("next was called")
	}
}

func TestRequireAuthValidSession(t *testing.T) {
	store := &fakeSessions{sessionID: 77, subscriberID: 42}
	res := runAuth(t, store, &http.Cookie{Name: SessionCookieName, Value: "good-token"})

	if !res.nextCalled {
		t.Fatalf("next not called, status = %d", res.rec.Code)
	}
	if res.subscriberID != 42 || res.sessionID != 77 {
		t.Fatalf("ctx ids = (%d, %d), want (42, 77)", res.subscriberID, res.sessionID)
	}
	if !bytes.Equal(store.gotHash, HashToken("good-token")) {
		t.Fatal("store received wrong token hash")
	}
	if res.cleared {
		t.Fatal("cookie cleared for valid session")
	}
	// [Claude] faol sessiyada last_seen yangilanishi kerak.
	if len(store.touched) != 1 || store.touched[0] != 77 {
		t.Fatalf("TouchLastSeen calls = %v, want [77]", store.touched)
	}
}

func TestHashTokenIsSHA256(t *testing.T) {
	// sha256("abc")
	want := "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"
	if got := fmt.Sprintf("%x", HashToken("abc")); got != want {
		t.Fatalf("HashToken = %s, want %s", got, want)
	}
}

func TestContextHelpersEmpty(t *testing.T) {
	if _, ok := SubscriberID(context.Background()); ok {
		t.Fatal("SubscriberID ok on empty context")
	}
	if _, ok := SessionID(context.Background()); ok {
		t.Fatal("SessionID ok on empty context")
	}
}
