package auth

import (
	"context"
	"errors"
	"gogram/internal/middleware"
	"gogram/internal/otp"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type fakeOTP struct {
	gotEmail string
	gotCode  string
	email    string
	err      error
}

func (f *fakeOTP) Start(_ context.Context, rawEmail string) error {
	f.gotEmail = rawEmail
	return f.err
}

func (f *fakeOTP) Verify(_ context.Context, rawEmail, code string) (string, error) {
	f.gotEmail, f.gotCode = rawEmail, code
	return f.email, f.err
}

type fakeOTPUsers struct {
	UserStore
	gotEmail string
	err      error
}

func (f *fakeOTPUsers) FindOrCreateByEmail(_ context.Context, email string) (int, error) {
	f.gotEmail = email
	return 7, f.err
}

type fakeOTPSessions struct {
	SessionStore
	gotSubscriberID int
	err             error
}

func (f *fakeOTPSessions) Create(_ context.Context, subscriberID int, _ []byte, _, _ string, _ time.Time) error {
	f.gotSubscriberID = subscriberID
	return f.err
}

func postOTP(handler http.HandlerFunc, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	handler(rec, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body)))
	return rec
}

func sessionCookie(rec *httptest.ResponseRecorder) *http.Cookie {
	for _, c := range rec.Result().Cookies() {
		if c.Name == middleware.SessionCookieName {
			return c
		}
	}
	return nil
}

var otpErrorCases = []struct {
	name   string
	err    error
	status int
	code   string
}{
	{"invalid email", otp.ErrInvalidEmail, http.StatusBadRequest, "INVALID_EMAIL"},
	{"invalid code", otp.ErrInvalidCode, http.StatusUnauthorized, "INVALID_CODE"},
	{"too soon", otp.ErrTooSoon, http.StatusTooManyRequests, "OTP_TOO_SOON"},
	{"too many attempts", otp.ErrTooManyAttempts, http.StatusTooManyRequests, "TOO_MANY_ATTEMPTS"},
	{"unknown", errors.New("redis down"), http.StatusInternalServerError, "INTERNAL"},
}

func TestOTPStart_OK(t *testing.T) {
	fake := &fakeOTP{}
	rec := postOTP((&Handler{OTP: fake}).OTPStart, `{"email":"ali@x.com"}`)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", rec.Code)
	}
	if fake.gotEmail != "ali@x.com" {
		t.Errorf("email = %q, want ali@x.com", fake.gotEmail)
	}
}

func TestOTPStart_Errors(t *testing.T) {
	for _, tt := range otpErrorCases {
		t.Run(tt.name, func(t *testing.T) {
			rec := postOTP((&Handler{OTP: &fakeOTP{err: tt.err}}).OTPStart, `{"email":"ali@x.com"}`)
			if rec.Code != tt.status {
				t.Errorf("status = %d, want %d", rec.Code, tt.status)
			}
			if code := errorCode(t, rec); code != tt.code {
				t.Errorf("code = %q, want %q", code, tt.code)
			}
		})
	}
}

func TestOTPVerify_SignsIn(t *testing.T) {
	fake := &fakeOTP{email: "ali@x.com"}
	users := &fakeOTPUsers{}
	sessions := &fakeOTPSessions{}
	h := &Handler{OTP: fake, Users: users, Sessions: sessions, CookieSecure: true}

	rec := postOTP(h.OTPVerify, `{"email":"Ali@X.com","code":"004217"}`)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", rec.Code)
	}
	if fake.gotEmail != "Ali@X.com" || fake.gotCode != "004217" {
		t.Errorf("Verify got %q, %q", fake.gotEmail, fake.gotCode)
	}
	if users.gotEmail != "ali@x.com" {
		t.Errorf("user looked up by %q, want the normalized email", users.gotEmail)
	}
	if sessions.gotSubscriberID != 7 {
		t.Errorf("session subscriber = %d, want 7", sessions.gotSubscriberID)
	}
	c := sessionCookie(rec)
	if c == nil || c.Value == "" {
		t.Fatal("session cookie is missing")
	}
	if !c.HttpOnly || !c.Secure {
		t.Errorf("session cookie HttpOnly = %v, Secure = %v, want both true", c.HttpOnly, c.Secure)
	}
}

func TestOTPVerify_ErrorsSetNoCookie(t *testing.T) {
	type verifyCase struct {
		name       string
		otpErr     error
		userErr    error
		sessionErr error
		status     int
		code       string
	}
	cases := []verifyCase{
		{name: "user store", userErr: errors.New("db down"), status: http.StatusInternalServerError, code: "INTERNAL"},
		{name: "session store", sessionErr: errors.New("db down"), status: http.StatusInternalServerError, code: "INTERNAL"},
	}
	for _, c := range otpErrorCases {
		cases = append(cases, verifyCase{name: c.name, otpErr: c.err, status: c.status, code: c.code})
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			h := &Handler{
				OTP:      &fakeOTP{err: tt.otpErr},
				Users:    &fakeOTPUsers{err: tt.userErr},
				Sessions: &fakeOTPSessions{err: tt.sessionErr},
			}
			rec := postOTP(h.OTPVerify, `{"email":"ali@x.com","code":"123456"}`)
			if rec.Code != tt.status {
				t.Errorf("status = %d, want %d", rec.Code, tt.status)
			}
			if code := errorCode(t, rec); code != tt.code {
				t.Errorf("code = %q, want %q", code, tt.code)
			}
			if sessionCookie(rec) != nil {
				t.Error("session cookie was set on a failed sign-in")
			}
		})
	}
}

func TestOTP_InvalidJSON(t *testing.T) {
	h := &Handler{}
	for name, handler := range map[string]http.HandlerFunc{"start": h.OTPStart, "verify": h.OTPVerify} {
		t.Run(name, func(t *testing.T) {
			rec := postOTP(handler, `{`)
			if rec.Code != http.StatusBadRequest {
				t.Errorf("status = %d, want 400", rec.Code)
			}
		})
	}
}
