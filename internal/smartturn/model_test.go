package smartturn

import (
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/BenjaminBenetti/yap-man/internal/audio"
)

// folderVariable names the folder with the model, smart-turn-v3.2-F32.gguf. It
// is too large to keep here. The clips are the samples of transcribe.cpp:
// https://github.com/handy-computer/transcribe.cpp/tree/v0.6.0/samples.
const folderVariable = "YAP_SMART_TURN"

// load returns the model, or skips the test if it is not there.
func load(tb testing.TB) (*Model, string) {
	tb.Helper()
	folder := os.Getenv(folderVariable)
	if folder == "" {
		tb.Skip(folderVariable + " does not name the folder with the model")
	}
	model, err := Load(filepath.Join(folder, "smart-turn-v3.2-F32.gguf"))
	if err != nil {
		tb.Fatal(err)
	}
	return model, folder
}

// TestProbability compares what comes out with the original model, as measured
// by transcribe.cpp (docs/porting/families/smart_turn.md).
func TestProbability(t *testing.T) {
	model, folder := load(t)
	tests := map[string]float64{
		"":                        0.461506, // silence
		"jfk":                     0.948620,
		"turn-complete-en":        0.990633,
		"turn-incomplete-en":      0.005583,
		"turn-incomplete-en-long": 0.006419,
		"turn-uncertain-en":       0.274234,
	}
	for name, want := range tests {
		pcm := make([]byte, audio.BytesPerSecond)
		if name != "" {
			wav, err := os.ReadFile(filepath.Join(folder, name+".wav"))
			if err != nil {
				t.Log("no clip:", err)
				continue
			}
			pcm = wav[44:]
		}
		if got := model.probability(pcm); math.Abs(got-want) > 1e-4 {
			t.Errorf("%q: probability %.6f, want %.6f", name, got, want)
		}
	}
}

// BenchmarkEnded measures one judgement.
func BenchmarkEnded(b *testing.B) {
	model, _ := load(b)
	pcm := make([]byte, 8*audio.BytesPerSecond)
	for b.Loop() {
		model.Ended(pcm)
	}
}
