package chat

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSearchUser_EmptySearch(t *testing.T) {
	for _, target := range []string{"/api/users", "/api/users?search=", "/api/users?search=%20%20"} {
		rec := httptest.NewRecorder()
		NewChatUser(nil).SearchUser(rec, httptest.NewRequest(http.MethodGet, target, nil))
		if rec.Code != http.StatusBadRequest {
			t.Errorf("%s: status = %d, want 400", target, rec.Code)
		}
	}
}
