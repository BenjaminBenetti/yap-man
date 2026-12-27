package cleanup

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/BenjaminBenetti/yap-man/internal/openai"
	"github.com/BenjaminBenetti/yap-man/internal/wording"
)

// TestClean checks what is accepted as cleaned text, and that the dictation is
// sent as the user's message, apart from the instructions.
func TestClean(t *testing.T) {
	const said = "um so can you uh delete the the old backups"
	tests := []struct {
		name, reply, finish string
		want                string
		wantErr             error
	}{
		{name: "cleaned", reply: " So can you delete the old backups? ", finish: "stop", want: "So can you delete the old backups?"},
		{name: "empty", reply: " ", finish: "stop", wantErr: ErrUnusable},
		{name: "cut short", reply: "So can you", finish: "length", wantErr: ErrUnusable},
		{name: "answered instead", reply: strings.Repeat("Sure, here is how. ", 20), finish: "stop", wantErr: ErrUnusable},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var req chatRequest
				if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
					t.Error(err)
				}
				if len(req.Messages) != 2 || req.Messages[1] != (message{Role: "user", Content: said}) {
					t.Errorf("messages = %+v", req.Messages)
				}
				if req.Model != "m" || req.Reasoning != "none" {
					t.Errorf("model %q, reasoning %q", req.Model, req.Reasoning)
				}
				_ = json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{
					"message": message{Role: "assistant", Content: tt.reply}, "finish_reason": tt.finish,
				}}})
			}))
			defer api.Close()
			got, err := NewCleaner(openai.NewClient(api.URL, "", api.Client()), "m", "none").Clean(t.Context(), said, wording.Tidy)
			if got != tt.want || !errors.Is(err, tt.wantErr) {
				t.Errorf("got %q, %v; want %q, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

// TestStyles checks that each style has instructions of its own, and that a
// style without any is not sent.
func TestStyles(t *testing.T) {
	var asked []string
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req chatRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Error(err)
		}
		asked = append(asked, req.Messages[0].Content)
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"Hi."},"finish_reason":"stop"}]}`))
	}))
	defer api.Close()
	cleaner := NewCleaner(openai.NewClient(api.URL, "", api.Client()), "m", "none")
	for _, style := range []wording.Style{wording.Tidy, wording.Convey} {
		if got, err := cleaner.Clean(t.Context(), "um hi", style); got != "Hi." || err != nil {
			t.Errorf("%s: %q, %v", style, got, err)
		}
	}
	if len(asked) != 2 || asked[0] == "" || asked[1] == "" || asked[0] == asked[1] {
		t.Errorf("instructions = %q", asked)
	}
	if _, err := cleaner.Clean(t.Context(), "um hi", wording.AsSaid); err == nil || len(asked) != 2 {
		t.Errorf("as said: error %v after %d requests", err, len(asked))
	}
}

// TestExamples shows small models how it is done in each style, and sets the
// dictation apart in the same way.
func TestExamples(t *testing.T) {
	var chat []message
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req chatRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Error(err)
		}
		chat = req.Messages
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"Hi."},"finish_reason":"stop"}]}`))
	}))
	defer api.Close()
	cleaner := NewCleaner(openai.NewClient(api.URL, "", api.Client()), "m", "").WithExamples()
	for style := range instructions {
		if _, err := cleaner.Clean(t.Context(), "um hi", style); err != nil {
			t.Fatal(err)
		}
		if want := 2 + 2*len(examples[style]); len(chat) != want || want < 6 {
			t.Fatalf("%s: %d messages", style, len(chat))
		}
		for i, turn := range chat[1:] {
			if role := []string{"user", "assistant"}[i%2]; turn.Role != role || strings.Contains(turn.Content, "<dictation>") != (role == "user") {
				t.Errorf("%s: message %d is %+v", style, i, turn)
			}
		}
		if last := chat[len(chat)-1].Content; !strings.Contains(last, "\num hi\n") {
			t.Errorf("%s: it ends with %q", style, last)
		}
	}
}
