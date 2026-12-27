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
// each beside a .txt file with a few words that have to be in the text. The last
// one can name what to run them on.
const (
	homeVariable   = "YAP_LOCAL"
	clipsVariable  = "YAP_LOCAL_CLIPS"
	deviceVariable = "YAP_LOCAL_DEVICE"
)

// TestServer has the real models of each size turn recordings into text.
func TestServer(t *testing.T) {
	for size := range lineups {
		t.Run(string(size), func(t *testing.T) { testServer(t, size) })
	}
}

// testServer is TestServer for one size.
func testServer(t *testing.T, size Size) {
	dir := os.Getenv(homeVariable)
	if dir == "" {
		t.Skip(homeVariable + " does not name the folder with the models")
	}
	home := NewHome(dir, size)
	if !home.IsInstalled() {
		t.Skip("these are not downloaded")
	}
	const idle = 2 * time.Second
	server := NewServer(home, os.Getenv(deviceVariable), idle, slog.New(slog.DiscardHandler))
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
	if server.IsLoaded() {
		t.Error("a model is still in memory")
	}
}
