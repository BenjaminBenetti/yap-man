package speech

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/BenjaminBenetti/yap-man/internal/openai"
)

// TestTranscribe checks the request a transcription API gets and the text returned.
func TestTranscribe(t *testing.T) {
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/audio/transcriptions" || r.Header.Get("Authorization") != "Bearer k" {
			t.Errorf("got %s with %q", r.URL.Path, r.Header.Get("Authorization"))
		}
		if r.FormValue("model") != "m" || r.FormValue("language") != "en" {
			t.Errorf("model %q, language %q", r.FormValue("model"), r.FormValue("language"))
		}
		file, _, err := r.FormFile("file")
		if err != nil {
			t.Fatal(err)
		}
		if got, _ := io.ReadAll(file); string(got) != "RIFFdata" {
			t.Errorf("file = %q", got)
		}
		_, _ = io.WriteString(w, `{"text":" hello there "}`)
	}))
	defer api.Close()

	transcriber := NewTranscriber(openai.NewClient(api.URL+"/v1/", "k", api.Client()), "m", "en")
	got, err := transcriber.Transcribe(t.Context(), []byte("RIFFdata"))
	if err != nil || got != "hello there" {
		t.Errorf("got %q, %v", got, err)
	}
}

// TestTranscribeError checks that a refusal is an error that names the step.
func TestTranscribeError(t *testing.T) {
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "nope", http.StatusUnauthorized)
	}))
	defer api.Close()

	_, err := NewTranscriber(openai.NewClient(api.URL, "", api.Client()), "m", "").Transcribe(t.Context(), nil)
	if want := "speech to text: the server answered 401 Unauthorized"; err == nil || err.Error() != want {
		t.Errorf("error = %v, want %q", err, want)
	}
}
