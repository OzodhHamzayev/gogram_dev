package handler

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"gogram/internal/models"
	"net/http"
	"net/http/httptest"
	"testing"
)

// fakeGoogleOAuth records the arguments GoogleLogin passes to AuthURL.
type fakeGoogleOAuth struct {
	authURL       string
	gotState      string
	gotChallenge  string
	gotSelect     bool
	authURLCalled int
}

func (f *fakeGoogleOAuth) AuthURL(state, codeChallenge string, selectAccount bool) string {
	f.authURLCalled++
	f.gotSelect = selectAccount
	f.gotState = state
	f.gotChallenge = codeChallenge
	return f.authURL
}

func (f *fakeGoogleOAuth) ExchangeCode(ctx context.Context, code, codeVerifier string) (*models.GoogleToken, error) {
	return nil, nil
}

func (f *fakeGoogleOAuth) VerifyIDToken(ctx context.Context, rawIDToken string) (*models.GoogleUser, error) {
	return nil, nil
}

// doGoogleLogin runs GoogleLogin once and returns the response and the fake.
func doGoogleLogin(t *testing.T) (*http.Response, *fakeGoogleOAuth) {
	t.Helper()

	fake := &fakeGoogleOAuth{authURL: "https://accounts.google.com/o/oauth2/v2/auth?test=1"}
	h := &Handler{GoogleOAuth: fake}

	req := httptest.NewRequest(http.MethodGet, "/auth/google/login", nil)
	rec := httptest.NewRecorder()

	h.GoogleLogin(rec, req)

	return rec.Result(), fake
}

func findCookie(t *testing.T, res *http.Response, name string) *http.Cookie {
	t.Helper()

	for _, c := range res.Cookies() {
		if c.Name == name {
			return c
		}
	}
	t.Fatalf("cookie %q not set", name)
	return nil
}

func TestGoogleLogin_RedirectsToAuthURL(t *testing.T) {
	res, fake := doGoogleLogin(t)

	if res.StatusCode != http.StatusTemporaryRedirect {
		t.Errorf("status = %d, want %d", res.StatusCode, http.StatusTemporaryRedirect)
	}
	if got := res.Header.Get("Location"); got != fake.authURL {
		t.Errorf("Location = %q, want %q", got, fake.authURL)
	}
	if fake.authURLCalled != 1 {
		t.Errorf("AuthURL called %d times, want 1", fake.authURLCalled)
	}
}

func TestGoogleLogin_SetsSecureCookies(t *testing.T) {
	res, _ := doGoogleLogin(t)

	for _, name := range []string{"oauth_state", "oauth_verifier"} {
		t.Run(name, func(t *testing.T) {
			c := findCookie(t, res, name)

			if c.Value == "" {
				t.Error("value is empty")
			}
			if !c.HttpOnly {
				t.Error("HttpOnly = false, want true")
			}
			if c.SameSite != http.SameSiteLaxMode {
				t.Errorf("SameSite = %v, want Lax", c.SameSite)
			}
			if c.MaxAge != 300 {
				t.Errorf("MaxAge = %d, want 300", c.MaxAge)
			}
			if c.Path != "/" {
				t.Errorf("Path = %q, want %q", c.Path, "/")
			}
		})
	}
}

func TestGoogleLogin_StateMatchesCookie(t *testing.T) {
	res, fake := doGoogleLogin(t)

	stateCookie := findCookie(t, res, "oauth_state")
	if fake.gotState != stateCookie.Value {
		t.Errorf("state passed to AuthURL = %q, cookie = %q", fake.gotState, stateCookie.Value)
	}

	// 32 random bytes in base64url without padding is 43 characters.
	if len(stateCookie.Value) != 43 {
		t.Errorf("state length = %d, want 43", len(stateCookie.Value))
	}
}

func TestGoogleLogin_PKCEChallengeIsS256OfVerifier(t *testing.T) {
	res, fake := doGoogleLogin(t)

	verifier := findCookie(t, res, "oauth_verifier").Value

	// RFC 7636: the verifier must be 43–128 characters.
	if len(verifier) < 43 || len(verifier) > 128 {
		t.Errorf("verifier length = %d, want 43..128", len(verifier))
	}

	sum := sha256.Sum256([]byte(verifier))
	want := base64.RawURLEncoding.EncodeToString(sum[:])

	if fake.gotChallenge != want {
		t.Errorf("code_challenge = %q, want BASE64URL(SHA256(verifier)) = %q", fake.gotChallenge, want)
	}
}

func TestGoogleLogin_GeneratesFreshValuesEachCall(t *testing.T) {
	res1, _ := doGoogleLogin(t)
	res2, _ := doGoogleLogin(t)

	for _, name := range []string{"oauth_state", "oauth_verifier"} {
		v1 := findCookie(t, res1, name).Value
		v2 := findCookie(t, res2, name).Value
		if v1 == v2 {
			t.Errorf("%s is the same across two logins: %q", name, v1)
		}
	}

	if findCookie(t, res1, "oauth_state").Value == findCookie(t, res1, "oauth_verifier").Value {
		t.Error("state and verifier must be different values")
	}
}

func TestGoogleLogin_RedirectsToCallbackHost(t *testing.T) {
	fake := &fakeGoogleOAuth{authURL: "https://accounts.google.com/auth"}
	h := &Handler{GoogleOAuth: fake, GoogleRedirectURL: "http://127.0.0.1:8080/auth/google/callback"}

	req := httptest.NewRequest(http.MethodGet, "http://localhost:8080/auth/google/login", nil)
	rec := httptest.NewRecorder()
	h.GoogleLogin(rec, req)
	res := rec.Result()

	want := "http://127.0.0.1:8080/auth/google/login"
	if res.StatusCode != http.StatusFound || res.Header.Get("Location") != want {
		t.Fatalf("got %d %q, want 302 %q", res.StatusCode, res.Header.Get("Location"), want)
	}
	if len(res.Cookies()) != 0 {
		t.Errorf("cookies set on the wrong host: %v", res.Cookies())
	}
	if fake.authURLCalled != 0 {
		t.Errorf("AuthURL called before moving to the callback host")
	}
}

func TestGoogleLogin_SelectAccountOnlyAfterLogout(t *testing.T) {
	for _, loggedOut := range []bool{false, true} {
		fake := &fakeGoogleOAuth{authURL: "https://accounts.google.com/o/oauth2/v2/auth?test=1"}
		h := &Handler{GoogleOAuth: fake}

		req := httptest.NewRequest(http.MethodGet, "/auth/google/login", nil)
		if loggedOut {
			req.AddCookie(&http.Cookie{Name: loggedOutCookieName, Value: "1"})
		}
		h.GoogleLogin(httptest.NewRecorder(), req)

		if fake.gotSelect != loggedOut {
			t.Errorf("logged_out cookie = %v: selectAccount = %v, want %v", loggedOut, fake.gotSelect, loggedOut)
		}
	}
}
