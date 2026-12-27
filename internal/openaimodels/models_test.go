package openaimodels

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

// serve returns the address of an OpenAI that answers with status and body.
func serve(t *testing.T, status int, body string) string {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/models" || r.Header.Get("Authorization") != "Bearer secret" {
			t.Errorf("asked for %s with %q", r.URL.Path, r.Header.Get("Authorization"))
		}
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)
	return server.URL + "/v1"
}

// TestFetch reads the list that a ChatGPT login gets.
func TestFetch(t *testing.T) {
	url := serve(t, http.StatusOK, `{"models": [
		{"slug": "gpt-a", "display_name": "GPT A", "visibility": "list", "input_modalities": ["text", "image"],
		 "supported_reasoning_levels": [{"effort": "none"}, {"effort": "low"}, {"effort": "ultra"}], "default_reasoning_level": "low",
		 "service_tiers": [{"id": "default", "name": "Default"}, {"id": "priority", "name": "Fast"}, {"id": "ultrafast"}]},
		{"slug": "gpt-hidden", "visibility": "hide"},
		{"slug": "gpt-blind", "visibility": "list", "input_modalities": ["text"]},
		{"slug": "gpt-b", "visibility": "list"}
	]}`)
	got, err := Fetch(context.Background(), http.DefaultClient, url, "secret")
	if err != nil {
		t.Fatal(err)
	}
	want := []Model{
		{
			Choice:  Choice{ID: "gpt-a", Name: "GPT A"},
			Effort:  "low",
			Efforts: []Choice{{ID: "off", Name: "None"}, {ID: "low", Name: "Low"}},
			Speeds:  []Choice{{ID: "standard", Name: "Standard"}, {ID: "priority", Name: "Fast"}, {ID: "ultrafast", Name: "Ultrafast"}},
		},
		{Choice: Choice{ID: "gpt-b", Name: "gpt-b"}, Speeds: []Choice{{ID: "standard", Name: "Standard"}}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}
}

// TestFetchWithKey reads the list that an API key gets, which has only IDs.
func TestFetchWithKey(t *testing.T) {
	got, err := Fetch(context.Background(), http.DefaultClient, serve(t, http.StatusOK, `{"data": [{"id": "gpt-a"}]}`), "secret")
	if err != nil || len(got) != 1 || got[0].ID != "gpt-a" || got[0].Name != "gpt-a" {
		t.Errorf("got %+v, %v", got, err)
	}
}

// TestFetchFails words what goes wrong for people.
func TestFetchFails(t *testing.T) {
	for _, test := range []struct {
		status     int
		body, want string
	}{
		{http.StatusUnauthorized, `{}`, "sign out and in again"},
		{http.StatusInternalServerError, `{}`, "500"},
		{http.StatusOK, `{"models": []}`, "no models"},
		{http.StatusOK, `<html>`, "reading OpenAI's models"},
	} {
		_, err := Fetch(context.Background(), http.DefaultClient, serve(t, test.status, test.body), "secret")
		if err == nil || !strings.Contains(err.Error(), test.want) {
			t.Errorf("%d %s: got %v, want %q", test.status, test.body, err, test.want)
		}
	}
}
