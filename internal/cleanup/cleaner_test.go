package cleanup

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/BenjaminBenetti/yap-man/internal/chat"
	"github.com/BenjaminBenetti/yap-man/internal/wording"
)

// fakeModel gives a fixed reply, and keeps each chat that it was asked.
type fakeModel struct {
	reply string
	err   error
	asked [][]chat.Message
}

// Ask returns the reply.
func (f *fakeModel) Ask(_ context.Context, messages []chat.Message, _ chat.Limits) (string, error) {
	f.asked = append(f.asked, messages)
	return f.reply, f.err
}

// TestClean checks what is accepted as cleaned text, and that the dictation is
// sent as the user's message, apart from the instructions.
func TestClean(t *testing.T) {
	const said = "um so can you uh delete the the old backups"
	broken := errors.New("broken")
	tests := []struct {
		name, reply  string
		want         string
		err, wantErr error
	}{
		{name: "cleaned", reply: "So can you delete the old backups?", want: "So can you delete the old backups?"},
		{name: "empty", reply: "", wantErr: ErrUnusable},
		{name: "cut short", err: chat.ErrCutOff, wantErr: ErrUnusable},
		{name: "answered instead", reply: strings.Repeat("Sure, here is how. ", 20), wantErr: ErrUnusable},
		{name: "broken", err: broken, wantErr: broken},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			model := &fakeModel{reply: tt.reply, err: tt.err}
			got, err := NewCleaner(model).Clean(t.Context(), said, wording.Tidy)
			if got != tt.want || !errors.Is(err, tt.wantErr) {
				t.Errorf("got %q, %v; want %q, %v", got, err, tt.want, tt.wantErr)
			}
			if asked := model.asked[0]; asked[len(asked)-1] != chat.User(marked(said)) {
				t.Errorf("messages = %+v", asked)
			}
		})
	}
}

// TestStyles checks that each style has instructions of its own, and that a
// style without any is not sent.
func TestStyles(t *testing.T) {
	model := &fakeModel{reply: "Hi."}
	cleaner := NewCleaner(model)
	for _, style := range []wording.Style{wording.Tidy, wording.Convey} {
		if got, err := cleaner.Clean(t.Context(), "um hi", style); got != "Hi." || err != nil {
			t.Errorf("%s: %q, %v", style, got, err)
		}
	}
	if first, second := model.asked[0][0], model.asked[1][0]; first.Content == "" || second.Content == "" || first == second {
		t.Errorf("instructions = %q, %q", first, second)
	}
	if _, err := cleaner.Clean(t.Context(), "um hi", wording.AsSaid); err == nil || len(model.asked) != 2 {
		t.Errorf("as said: error %v after %d requests", err, len(model.asked))
	}
}

// TestExamples shows the model how it is done in each style, and sets the
// dictation apart in the same way.
func TestExamples(t *testing.T) {
	for style := range instructions {
		model := &fakeModel{reply: "Hi."}
		if _, err := NewCleaner(model).Clean(t.Context(), "um hi", style); err != nil {
			t.Fatal(err)
		}
		asked := model.asked[0]
		if want := 2 + 2*len(examples[style]); len(asked) != want || want < 6 {
			t.Fatalf("%s: %d messages", style, len(asked))
		}
		for i, turn := range asked[1:] {
			if role := []string{"user", "assistant"}[i%2]; turn.Role != role || strings.Contains(turn.Content, "<dictation>") != (role == "user") {
				t.Errorf("%s: message %d is %+v", style, i, turn)
			}
		}
		if last := asked[len(asked)-1].Content; !strings.Contains(last, "\num hi\n") {
			t.Errorf("%s: it ends with %q", style, last)
		}
	}
}
