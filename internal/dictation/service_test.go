package dictation

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"

	"github.com/BenjaminBenetti/yap-man/internal/wording"
)

// fakeStep stands in for both steps: it returns fixed text or an error.
type fakeStep struct {
	text  string
	err   error
	calls int
}

// Transcribe returns the fixed text.
func (f *fakeStep) Transcribe(context.Context, []byte) (string, error) {
	f.calls++
	return f.text, f.err
}

// Clean returns the fixed text.
func (f *fakeStep) Clean(context.Context, string, wording.Style) (string, error) {
	f.calls++
	return f.text, f.err
}

// TestDictate checks which text is returned as each step works, fails or is skipped.
func TestDictate(t *testing.T) {
	broken := errors.New("broken")
	tests := []struct {
		name          string
		speech        fakeStep
		cleaner       fakeStep
		style         wording.Style
		want          Result
		wantErr       error
		wantCleanings int
	}{
		{"cleaned", fakeStep{text: "um hi"}, fakeStep{text: "Hi."}, wording.Tidy, Result{"Hi.", "um hi", true}, nil, 1},
		{"as said", fakeStep{text: "um hi"}, fakeStep{text: "Hi."}, wording.AsSaid, Result{"um hi", "um hi", false}, nil, 0},
		{"cleanup fails", fakeStep{text: "um hi"}, fakeStep{err: broken}, wording.Convey, Result{"um hi", "um hi", false}, nil, 1},
		{"nothing said", fakeStep{}, fakeStep{text: "Hi."}, wording.Convey, Result{}, nil, 0},
		{"speech fails", fakeStep{err: broken}, fakeStep{}, wording.Tidy, Result{}, broken, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var log bytes.Buffer
			service := NewService(&tt.speech, &tt.cleaner, slog.New(slog.NewTextHandler(&log, nil)))
			got, err := service.Dictate(t.Context(), nil, tt.style)
			if got != tt.want || !errors.Is(err, tt.wantErr) {
				t.Errorf("got %+v, %v; want %+v, %v", got, err, tt.want, tt.wantErr)
			}
			if tt.cleaner.calls != tt.wantCleanings {
				t.Errorf("cleaned %d times, want %d", tt.cleaner.calls, tt.wantCleanings)
			}
			if strings.Contains(log.String(), "um hi") {
				t.Error("the dictated text was logged")
			}
		})
	}
}
