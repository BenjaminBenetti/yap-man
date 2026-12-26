package dictation

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"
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
func (f *fakeStep) Clean(context.Context, string) (string, error) {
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
		clean         bool
		want          Result
		wantErr       error
		wantCleanings int
	}{
		{"cleaned", fakeStep{text: "um hi"}, fakeStep{text: "Hi."}, true, Result{"Hi.", "um hi", true}, nil, 1},
		{"not asked to clean", fakeStep{text: "um hi"}, fakeStep{text: "Hi."}, false, Result{"um hi", "um hi", false}, nil, 0},
		{"cleanup fails", fakeStep{text: "um hi"}, fakeStep{err: broken}, true, Result{"um hi", "um hi", false}, nil, 1},
		{"nothing said", fakeStep{}, fakeStep{text: "Hi."}, true, Result{}, nil, 0},
		{"speech fails", fakeStep{err: broken}, fakeStep{}, true, Result{}, broken, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var log bytes.Buffer
			service := NewService(&tt.speech, &tt.cleaner, slog.New(slog.NewTextHandler(&log, nil)))
			got, err := service.Dictate(t.Context(), nil, tt.clean)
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
