package user

import (
	"context"
	"errors"
	"gogram/internal/models"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type fakeStore struct {
	Store
	gotUsername string
	user        *User
	err         error
}

func (f *fakeStore) GetUserByUsername(_ context.Context, username string) (*User, error) {
	f.gotUsername = username
	return f.user, f.err
}

func TestGetProfile(t *testing.T) {
	kamila := &User{ID: 7, Name: "Kamila", Username: "kamila", Bio: "Salom", Email: "secret@x.com"}
	tests := []struct {
		name   string
		store  *fakeStore
		status int
		body   string
	}{
		{"found", &fakeStore{user: kamila}, http.StatusOK, `{"id":"7","name":"Kamila","username":"kamila","bio":"Salom"}`},
		{"not found", &fakeStore{err: models.ErrNotFound}, http.StatusNotFound, `"USER_NOT_FOUND"`},
		{"db error", &fakeStore{err: errors.New("db down")}, http.StatusInternalServerError, `"INTERNAL"`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mux := http.NewServeMux()
			mux.HandleFunc("GET /api/users/{username}", NewHandler(NewService(tt.store)).GetProfile)
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/users/kamila", nil))

			if rec.Code != tt.status {
				t.Errorf("status = %d, want %d", rec.Code, tt.status)
			}
			if !strings.Contains(rec.Body.String(), tt.body) {
				t.Errorf("body = %s, want %s", rec.Body, tt.body)
			}
			if tt.store.gotUsername != "kamila" {
				t.Errorf("username = %q, want kamila", tt.store.gotUsername)
			}
		})
	}
}
