package chat

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"sync"
	"testing"

	"gogram/internal/middleware"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestGenerateDirectKey(t *testing.T) {
	if a, b := GenerateDirectKey(12, 5), GenerateDirectKey(5, 12); a != "5:12" || a != b {
		t.Fatalf("keys = %q, %q, want 5:12", a, b)
	}
}

func openChat(h *ChatUser, userID int64, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/api/chats/private", strings.NewReader(body))
	req = req.WithContext(middleware.WithAuth(req.Context(), int(userID), 1))
	rec := httptest.NewRecorder()
	h.OpenPrivateChat(rec, req)
	return rec
}

func peer(id int64) string {
	return `{"user_id":"` + strconv.FormatInt(id, 10) + `"}`
}

func TestOpenPrivateChat_RejectsBadInput(t *testing.T) {
	h := NewChatUser(NewChatService(nil))
	for name, body := range map[string]string{"self": peer(1), "broken json": `{`, "not a number": `{"user_id":"abc"}`} {
		if rec := openChat(h, 1, body); rec.Code != http.StatusBadRequest {
			t.Errorf("%s: status = %d, want 400", name, rec.Code)
		}
	}
}

func TestOpenPrivateChat_Database(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	db, err := pgxpool.New(t.Context(), url)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	newUser := func() (id int64) {
		if err := db.QueryRow(t.Context(), `INSERT INTO subscriber DEFAULT VALUES RETURNING id`).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	h := NewChatUser(NewChatService(NewChatRepository(db)))
	a, b, c := newUser(), newUser(), newUser()

	first := openChat(h, a, peer(b))
	if first.Code != http.StatusCreated {
		t.Fatalf("first open: %d %s", first.Code, first.Body)
	}
	again := openChat(h, b, peer(a))
	if again.Code != http.StatusOK || again.Body.String() != first.Body.String() {
		t.Errorf("reopen: %d %s, want 200 %s", again.Code, again.Body, first.Body)
	}
	for _, id := range []int64{1 << 30, 1 << 40} {
		if rec := openChat(h, a, peer(id)); rec.Code != http.StatusNotFound {
			t.Errorf("missing user %d: status = %d, want 404", id, rec.Code)
		}
	}

	codes := make([]int, 20)
	var wg sync.WaitGroup
	for i := range codes {
		wg.Go(func() {
			from, to := a, c
			if i%2 == 1 {
				from, to = c, a
			}
			codes[i] = openChat(h, from, peer(to)).Code
		})
	}
	wg.Wait()
	created := 0
	for _, code := range codes {
		if code == http.StatusCreated {
			created++
		} else if code != http.StatusOK {
			t.Errorf("parallel open: status = %d", code)
		}
	}
	if created != 1 {
		t.Errorf("created = %d, want 1", created)
	}
	var members int
	if err := db.QueryRow(t.Context(), `SELECT count(*) FROM chat_members m JOIN chats c ON c.id = m.chat_id WHERE c.direct_key = $1`, GenerateDirectKey(a, c)).Scan(&members); err != nil || members != 2 {
		t.Errorf("members = %d, err = %v, want 2", members, err)
	}
}
