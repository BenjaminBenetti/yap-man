package edit

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/BenjaminBenetti/yap-man/internal/chat"
)

// fakeModel gives a fixed reply, and keeps what it was asked.
type fakeModel struct {
	reply string
	err   error
	asked []chat.Message
}

// Ask returns the reply.
func (f *fakeModel) Ask(_ context.Context, messages []chat.Message, _ chat.Limits) (string, error) {
	f.asked = messages
	return f.reply, f.err
}

// TestEdit checks what becomes of a reply.
func TestEdit(t *testing.T) {
	tests := []struct {
		name, text, reply, want string
		err, wantErr            error
	}{
		{name: "changed", text: "See you Monday.", reply: "<new_text>\nSee you Tuesday.", want: "See you Tuesday."},
		{name: "space around it", text: "\n  a\n\nb\n", reply: "<new_text>\na\n\nc", want: "\n  a\n\nc\n"},
		{name: "thinks first", text: "a", reply: "They want b in <new_text>. Wait, c is closer.\n\n<new_text>\nc", want: "c"},
		{name: "only thinks", text: "a", reply: "Let me reconsider. The user wants b.", wantErr: ErrUnusable},
		{name: "nothing marked", text: "a", reply: "<new_text>\n", wantErr: ErrUnusable},
		{name: "nothing left", text: "a", reply: "", wantErr: ErrUnusable},
		{name: "no text", text: " \n", reply: "<new_text>b", wantErr: ErrUnusable},
		{name: "cut off", text: "a", reply: "<new_text>b", err: chat.ErrCutOff, wantErr: chat.ErrCutOff},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewEditor(&fakeModel{reply: tt.reply, err: tt.err}).Edit(t.Context(), tt.text, "change it")
			if got != tt.want || !errors.Is(err, tt.wantErr) {
				t.Errorf("got %q, %v; want %q, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

// TestMessages checks that the model is shown how it is done, in the same form
// as what it is asked.
func TestMessages(t *testing.T) {
	model := &fakeModel{reply: "<new_text>b"}
	if _, err := NewEditor(model).Edit(t.Context(), "Is it a?", "make it b"); err != nil {
		t.Fatal(err)
	}
	if want := 2 + 2*len(examples); len(model.asked) != want {
		t.Fatalf("%d messages, want %d", len(model.asked), want)
	}
	for i, message := range model.asked[1:] {
		if role := []string{"user", "assistant"}[i%2]; message.Role != role || strings.Contains(message.Content, "<change>") != (role == "user") || strings.HasPrefix(message.Content, resultStart) != (role == "assistant") {
			t.Errorf("message %d is %+v", i, message)
		}
	}
	last := model.asked[len(model.asked)-1].Content
	if !strings.Contains(last, "\nIs it a?\n") || !strings.Contains(last, "\nmake it b\n") {
		t.Errorf("it ends with %q", last)
	}
}
