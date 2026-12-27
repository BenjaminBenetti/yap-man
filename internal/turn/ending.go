package turn

import (
	"math"
	"time"

	"github.com/BenjaminBenetti/yap-man/internal/audio"
)

// Ending finds the end of the last word after someone let go of the key. People
// let go while they still say it, and sound takes a while to arrive.
//
//	talking ... key up ──► last word ──► settled quiet ──► done
//	            └──────── at most longestEnding ────────┘
//
// It is not safe for concurrent use.
type Ending struct {
	noise   noiseFloor
	loudest float64
	quiet   time.Duration
	after   time.Duration
	keyUp   bool
}

const (
	// settled is the quiet that says the last word is over. It is longer than
	// the gap inside a word such as "sto-p".
	settled = 250 * time.Millisecond
	// LongestEnding is when to stop waiting for quiet: someone else is talking.
	LongestEnding = 1500 * time.Millisecond
	// voiceRatio is how far below the loudest moment quiet is at least. In a
	// short recording without any gaps, the voice itself passes for the noise.
	voiceRatio = 0.25
)

// KeyUp notes that the key was let go.
func (e *Ending) KeyUp() {
	e.keyUp = true
}

// Feed adds a short piece of audio, and reports whether the recording is done.
func (e *Ending) Feed(pcm []byte) bool {
	level := audio.Loudness(pcm)
	e.loudest = max(e.loudest, level)
	limit := math.Min(e.noise.update(level)*quietRatio, e.loudest*voiceRatio)
	if level < math.Max(limit, quietestQuiet) {
		e.quiet += audio.Duration(pcm)
	} else {
		e.quiet = 0
	}
	if !e.keyUp {
		return false
	}
	e.after += audio.Duration(pcm)
	return e.after >= LongestEnding || (e.after >= settled && e.quiet >= settled)
}
