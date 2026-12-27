package serverclient

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/BenjaminBenetti/yap-man/internal/wording"
)

// to returns a fixed connection.
func to(url string) func() (Connection, error) {
	return func() (Connection, error) { return Connection{URL: url, Key: "k"}, nil }
}

// TestClient checks the requests against a stand-in server.
func TestClient(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if r.Header.Get("Authorization") != "Bearer k" || strings.HasPrefix(string(body), "RIFF") != (r.Header.Get("Content-Type") == "audio/wav") {
			t.Errorf("%s: key %q, body %.4q", r.URL, r.Header.Get("Authorization"), body)
		}
		switch r.URL.String() {
		case "/v1/dictations?style=convey":
			_, _ = io.WriteString(w, `{"text":"Hi.","raw":"um hi","cleaned":true}`)
		case "/v1/dictations?style=as-said":
			_, _ = io.WriteString(w, `{"text":"um hi","raw":"um hi"}`)
		case "/v1/status":
			_, _ = io.WriteString(w, `{"status":"ok"}`)
		case "/v1/drafts":
			_, _ = io.WriteString(w, `{"text":"um h"}`)
		case "/v1/turns":
			_, _ = io.WriteString(w, `{"ended":true}`)
		case "/v1/edits":
			if string(body) != `{"change":"make it b","text":"a"}` {
				t.Errorf("edit: %s", body)
			}
			_, _ = io.WriteString(w, `{"text":"b"}`)
		}
	}))
	defer server.Close()
	client := New(to(server.URL+"/"), server.Client())
	for style, want := range map[wording.Style]string{wording.Convey: "Hi.", wording.AsSaid: "um hi"} {
		if got, err := client.Dictate(t.Context(), nil, style); got != want || err != nil {
			t.Errorf("%s: %q, %v", style, got, err)
		}
	}
	if err := client.Check(t.Context()); err != nil {
		t.Errorf("check: %v", err)
	}
	if got, err := client.Draft(t.Context(), nil); got != "um h" || err != nil {
		t.Errorf("draft: %q, %v", got, err)
	}
	if ended, err := client.TurnEnded(t.Context(), nil); !ended || err != nil {
		t.Errorf("turn: %v, %v", ended, err)
	}
	if got, err := client.Edit(t.Context(), "a", "make it b"); got != "b" || err != nil {
		t.Errorf("edit: %q, %v", got, err)
	}
}

// TestClientErrors checks that problems are worded for a person.
func TestClientErrors(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = io.WriteString(w, `{"error":"missing or wrong key"}`)
	}))
	client := New(to(server.URL), server.Client())
	if _, err := client.Dictate(t.Context(), nil, wording.Tidy); err == nil || err.Error() != "missing or wrong key" {
		t.Errorf("wrong key: %v", err)
	}
	server.Close()
	if _, err := client.Dictate(t.Context(), nil, wording.Tidy); err == nil || !strings.Contains(err.Error(), "cannot be reached") {
		t.Errorf("server down: %v", err)
	}
	notSetUp := errors.New("not set up")
	client = New(func() (Connection, error) { return Connection{}, notSetUp }, server.Client())
	if err := client.Check(t.Context()); !errors.Is(err, notSetUp) {
		t.Errorf("not set up: %v", err)
	}
}

// TestCheckOtherServer checks that some other website is not taken for a server.
func TestCheckOtherServer(t *testing.T) {
	for page, status := range map[string]int{"<html>Welcome</html>": 200, `{"hello":"world"}`: 200, "not found": 404} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(status)
			_, _ = io.WriteString(w, page)
		}))
		if err := New(to(server.URL), server.Client()).Check(t.Context()); !errors.Is(err, errNotOurs) {
			t.Errorf("%s: %v", page, err)
		}
		server.Close()
	}
}

// TestEditOldServer checks what is said about a server from before there were edits.
func TestEditOldServer(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	defer server.Close()
	if _, err := New(to(server.URL), server.Client()).Edit(t.Context(), "a", "b"); !errors.Is(err, errTooOld) {
		t.Errorf("got %v", err)
	}
}
