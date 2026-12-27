package chat

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/BenjaminBenetti/yap-man/internal/openai"
)

// TestAsk checks the request, and which replies count as complete.
func TestAsk(t *testing.T) {
	tests := []struct {
		name, reply, want string
		wantErr           error
	}{
		{"complete", `{"choices":[{"message":{"content":" Hi.\n"},"finish_reason":"stop"}]}`, "Hi.", nil},
		{"cut short", `{"choices":[{"message":{"content":"Hi"},"finish_reason":"length"}]}`, "", ErrCutOff},
		{"goes on after the end", `{"choices":[{"message":{"content":"Hi.\n</end>\nWait, no."},"finish_reason":"stop"}]}`, "Hi.", nil},
		{"nothing", `{"choices":[]}`, "", ErrCutOff},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var got request
				if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
					t.Error(err)
				}
				if got.Model != "m" || got.Reasoning != "none" || got.MaxTokens != 9 || !slices.Equal(got.Stop, []string{"</end>"}) || r.URL.Path != "/chat/completions" {
					t.Errorf("%s got %+v", r.URL.Path, got)
				}
				if len(got.Messages) != 2 || got.Messages[0] != System("Be brief.") || got.Messages[1] != User("Hello") {
					t.Errorf("messages = %+v", got.Messages)
				}
				_, _ = w.Write([]byte(tt.reply))
			}))
			defer api.Close()
			model := NewModel(openai.NewClient(api.URL, "", api.Client()), "m", "none")
			got, err := model.Ask(t.Context(), []Message{System("Be brief."), User("Hello")}, Limits{Tokens: 9, Stop: "</end>"})
			if got != tt.want || !errors.Is(err, tt.wantErr) {
				t.Errorf("got %q, %v; want %q, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
