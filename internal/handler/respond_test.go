package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type sample struct {
	Name string `json:"name"`
}

func TestDecodeJSON(t *testing.T) {
	big := `{"name":"` + strings.Repeat("a", maxBodyBytes) + `"}`

	tests := []struct {
		name     string
		body     string
		wantErr  bool
		wantCode int
		wantJSON string
	}{
		{"valid", `{"name":"ozod"}`, false, 0, ""},
		{"valid with trailing space", "{\"name\":\"ozod\"}\n ", false, 0, ""},
		{"unknown field", `{"name":"a","foo":1}`, true, 400, "INVALID_REQUEST"},
		{"empty body", ``, true, 400, "INVALID_REQUEST"},
		{"two values", `{}{}`, true, 400, "INVALID_REQUEST"},
		{"broken json", `{"name":`, true, 400, "INVALID_REQUEST"},
		{"wrong type", `{"name":5}`, true, 400, "INVALID_REQUEST"},
		{"too large", big, true, 413, "PAYLOAD_TOO_LARGE"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tt.body))
			rec := httptest.NewRecorder()
			var dst sample

			err := decodeJSON(rec, req, &dst)

			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr {
				if dst.Name != "ozod" {
					t.Fatalf("dst.Name = %q", dst.Name)
				}
				if rec.Body.Len() != 0 {
					t.Fatal("response written on success")
				}
				return
			}
			if rec.Code != tt.wantCode {
				t.Fatalf("status = %d, want %d", rec.Code, tt.wantCode)
			}
			var body map[string]string
			if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
				t.Fatalf("decode error body: %v", err)
			}
			if body["code"] != tt.wantJSON {
				t.Fatalf("code = %q, want %q", body["code"], tt.wantJSON)
			}
		})
	}
}

func TestWriteJSON(t *testing.T) {
	rec := httptest.NewRecorder()
	writeJSON(rec, http.StatusCreated, map[string]int{"n": 1})

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Fatalf("Content-Type = %q", ct)
	}
	if got := strings.TrimSpace(rec.Body.String()); got != `{"n":1}` {
		t.Fatalf("body = %s", got)
	}
}
