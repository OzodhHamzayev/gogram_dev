package service

import (
	"net/url"
	"testing"
)

func TestAuthURL_Prompt(t *testing.T) {
	tests := []struct {
		name          string
		selectAccount bool
		want          string
	}{
		{"select account", true, "select_account"},
		{"consent", false, "consent"},
	}

	g := &GoogleOAuthService{ClientID: "id", RedirectURL: "http://localhost/cb"}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			raw := g.AuthURL("state", "challenge", tt.selectAccount)

			u, err := url.Parse(raw)
			if err != nil {
				t.Fatalf("parse AuthURL: %v", err)
			}
			if got := u.Query().Get("prompt"); got != tt.want {
				t.Errorf("prompt = %q, want %q", got, tt.want)
			}
		})
	}
}
