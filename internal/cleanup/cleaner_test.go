package cleanup

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/BenjaminBenetti/yap-man/internal/openai"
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
			got, err := NewCleaner(openai.NewClient(api.URL, "", api.Client()), "m", "none").Clean(t.Context(), said)
			if got != tt.want || !errors.Is(err, tt.wantErr) {
				t.Errorf("got %q, %v; want %q, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
