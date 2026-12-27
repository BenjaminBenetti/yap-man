package local

import (
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BenjaminBenetti/yap-man/internal/audio"
	"github.com/BenjaminBenetti/yap-man/internal/wording"
)

// The real models are too large to test with each time. These variables name the
// folder that "yap-man local install" made, and one with recordings: WAV files,
// each beside a .txt file with a few words that have to be in the text.
const (
	homeVariable  = "YAP_LOCAL"
	clipsVariable = "YAP_LOCAL_CLIPS"
)

// TestServer has the real models turn recordings into text.
func TestServer(t *testing.T) {
	dir := os.Getenv(homeVariable)
	if dir == "" {
		t.Skip(homeVariable + " does not name the folder with the models")
	}
	const idle = 2 * time.Second
	server := NewServer(NewHome(dir), idle, slog.New(slog.DiscardHandler))
	defer server.Close()
	clips, err := filepath.Glob(filepath.Join(os.Getenv(clipsVariable), "*.wav"))
	if err != nil || len(clips) == 0 {
		t.Fatalf("there are no recordings: %v", err)
	}
	started := time.Now()
	server.Prepare(wording.Tidy)
	for _, clip := range clips {
		wav, err := os.ReadFile(clip)
		if err != nil {
			t.Fatal(err)
		}
		wanted, err := os.ReadFile(strings.TrimSuffix(clip, "wav") + "txt")
		if err != nil {
			t.Fatal(err)
		}
		pcm := wav[44:]
		for _, style := range []wording.Style{wording.AsSaid, wording.Tidy, wording.Convey} {
			text, err := server.Dictate(t.Context(), pcm, style)
			if err != nil {
				t.Fatal(err)
			}
			t.Logf("%s, %.0f s, %s, %.2f s: %s", filepath.Base(clip), audio.Duration(pcm).Seconds(), style, time.Since(started).Seconds(), text)
			for phrase := range strings.Lines(string(wanted)) {
				if !strings.Contains(strings.ToLower(text), strings.TrimSpace(phrase)) {
					t.Errorf("%s, %s: %q is missing", clip, style, strings.TrimSpace(phrase))
				}
			}
			started = time.Now()
		}
		if _, err := server.TurnEnded(t.Context(), pcm); err != nil {
			t.Error(err)
		}
	}
	time.Sleep(2 * idle)
	for _, model := range []*onDemand{server.speech, server.cleanup} {
		if model.isRunning() {
			t.Error("a model is still in memory")
		}
	}
}

// isRunning reports whether the program is there.
func (d *onDemand) isRunning() bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.current != nil
}
