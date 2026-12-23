package otp

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/redis/go-redis/v9"
)

type fakeMailer struct {
	code string
	err  error
}

func (m *fakeMailer) SendCode(_ context.Context, _, code string) error {
	m.code = code
	return m.err
}

func newTestStore(t *testing.T) (*Store, *fakeMailer, string) {
	t.Helper()
	addr := os.Getenv("REDIS_ADDR")
	if addr == "" {
		addr = "localhost:6379"
	}
	rdb := redis.NewClient(&redis.Options{Addr: addr, Password: os.Getenv("REDIS_PASSWORD")})
	if err := rdb.Ping(t.Context()).Err(); err != nil {
		rdb.Close()
		t.Skipf("redis unavailable: %v", err)
	}
	email := strings.ToLower(t.Name()) + "@otp-test.invalid"
	clean := func() {
		rdb.Del(context.Background(), codeKey(email), attemptsKey(email), cooldownKey(email), hourlyKey(email))
	}
	clean()
	t.Cleanup(func() { clean(); rdb.Close() })

	m := &fakeMailer{}
	s, err := NewStore(rdb, m, "test-secret")
	if err != nil {
		t.Fatal(err)
	}
	return s, m, email
}

func wantErr(t *testing.T, got, want error) {
	t.Helper()
	if !errors.Is(got, want) {
		t.Fatalf("err = %v, want %v", got, want)
	}
}

func wrongCode(code string) string {
	if code == "000000" {
		return "000001"
	}
	return "000000"
}

func TestCodeWorksOnce(t *testing.T) {
	s, m, email := newTestStore(t)
	wantErr(t, s.Start(t.Context(), " "+strings.ToUpper(email)), nil)
	got, err := s.Verify(t.Context(), email, m.code)
	wantErr(t, err, nil)
	if got != email {
		t.Fatalf("email = %q, want %q", got, email)
	}
	_, err = s.Verify(t.Context(), email, m.code)
	wantErr(t, err, ErrInvalidCode)
}

func TestFifthAttemptAllowed(t *testing.T) {
	s, m, email := newTestStore(t)
	wantErr(t, s.Start(t.Context(), email), nil)
	for range maxAttempts - 1 {
		_, err := s.Verify(t.Context(), email, wrongCode(m.code))
		wantErr(t, err, ErrInvalidCode)
	}
	_, err := s.Verify(t.Context(), email, m.code)
	wantErr(t, err, nil)
}

func TestSixthAttemptBlocked(t *testing.T) {
	s, m, email := newTestStore(t)
	wantErr(t, s.Start(t.Context(), email), nil)
	for range maxAttempts {
		_, err := s.Verify(t.Context(), email, wrongCode(m.code))
		wantErr(t, err, ErrInvalidCode)
	}
	_, err := s.Verify(t.Context(), email, m.code)
	wantErr(t, err, ErrTooManyAttempts)
}

func TestSendLimits(t *testing.T) {
	s, _, email := newTestStore(t)
	for range maxPerHour {
		wantErr(t, s.Start(t.Context(), email), nil)
		wantErr(t, s.Start(t.Context(), email), ErrTooSoon)
		s.rdb.Del(t.Context(), cooldownKey(email))
	}
	wantErr(t, s.Start(t.Context(), email), ErrTooSoon)
}

func TestMailFailureAllowsRetry(t *testing.T) {
	s, m, email := newTestStore(t)
	m.err = errors.New("smtp down")
	wantErr(t, s.Start(t.Context(), email), m.err)
	m.err = nil
	wantErr(t, s.Start(t.Context(), email), nil)
}

func TestInvalidInput(t *testing.T) {
	for _, raw := range []string{"", "ali", "Ali <ali@x.com>"} {
		if _, err := NormalizeEmail(raw); !errors.Is(err, ErrInvalidEmail) {
			t.Errorf("NormalizeEmail(%q) err = %v", raw, err)
		}
	}
	if _, err := NewStore(nil, nil, ""); err == nil {
		t.Error("empty secret accepted")
	}
}
