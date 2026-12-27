package serverclient

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/BenjaminBenetti/yap-man/internal/wording"
)

// TestClient checks both requests against a stand-in server.
func TestClient(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if r.Header.Get("Authorization") != "Bearer k" || !strings.HasPrefix(string(body), "RIFF") {
			t.Errorf("%s: key %q, body %.4q", r.URL, r.Header.Get("Authorization"), body)
		}
		switch r.URL.String() {
		case "/v1/dictations?style=convey":
			_, _ = io.WriteString(w, `{"text":"Hi.","raw":"um hi","cleaned":true}`)
		case "/v1/dictations?style=as-said":
			_, _ = io.WriteString(w, `{"text":"um hi","raw":"um hi"}`)
		case "/v1/drafts":
			_, _ = io.WriteString(w, `{"text":"um h"}`)
		case "/v1/turns":
			_, _ = io.WriteString(w, `{"ended":true}`)
		}
	}))
	defer server.Close()
	client := New(server.URL+"/", "k", server.Client())
	for style, want := range map[wording.Style]string{wording.Convey: "Hi.", wording.AsSaid: "um hi"} {
		if got, err := client.Dictate(t.Context(), nil, style); got != want || err != nil {
			t.Errorf("%s: %q, %v", style, got, err)
		}
	}
	if got, err := client.Draft(t.Context(), nil); got != "um h" || err != nil {
		t.Errorf("draft: %q, %v", got, err)
	}
	if ended, err := client.TurnEnded(t.Context(), nil); !ended || err != nil {
		t.Errorf("turn: %v, %v", ended, err)
	}
}

// TestClientErrors checks that problems are worded for a person.
func TestClientErrors(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = io.WriteString(w, `{"error":"missing or wrong key"}`)
	}))
	client := New(server.URL, "k", server.Client())
	if _, err := client.Dictate(t.Context(), nil, wording.Tidy); err == nil || err.Error() != "missing or wrong key" {
		t.Errorf("wrong key: %v", err)
	}
	server.Close()
	if _, err := client.Dictate(t.Context(), nil, wording.Tidy); err == nil || !strings.Contains(err.Error(), "cannot be reached") {
		t.Errorf("server down: %v", err)
	}
}
