// Package turn splits a live microphone into the things someone says, for
// hands-free dictation.
package turn

import (
	"math"
	"slices"
	"time"

	"github.com/BenjaminBenetti/yap-man/internal/audio"
)

// Event is what a piece of audio meant for the turn in progress.
type Event int

// The events, in the order they happen in a turn. Paused can happen many times.
const (
	Nothing Event = iota
	// Started: someone began to talk.
	Started
	// Paused: they have been quiet long enough to wonder whether they are done.
	Paused
	// Ended: they have been quiet, or talking, for so long that the turn is over.
	Ended
)

// Timing is how long the pieces of a turn last.
type Timing struct {
	// Preroll is the audio kept from before speech was noticed.
	Preroll time.Duration
	// Onset is how much sound it takes to count as speech, and not as a click.
	Onset time.Duration
	// Pause is the quiet after which Paused is reported, and again every Pause.
	Pause time.Duration
	// GiveUp is the quiet that ends a turn in any case.
	GiveUp time.Duration
	// Longest is the length that ends a turn in any case.
	Longest time.Duration
}

// DefaultTiming suits someone who thinks while they talk.
var DefaultTiming = Timing{
	Preroll: 500 * time.Millisecond,
	Onset:   120 * time.Millisecond,
	Pause:   600 * time.Millisecond,
	GiveUp:  6 * time.Second,
	Longest: 5 * time.Minute,
}

// Loudness is judged against the background noise. Speech has to stand out from
// it to start a turn, and to fall back near it to count as quiet.
const (
	startRatio    = 3.0
	quietRatio    = 1.8
	quietestStart = 0.008
	quietestQuiet = 0.005
)

// Segmenter finds turns in audio. It is not safe for concurrent use.
type Segmenter struct {
	timing  Timing
	noise   noiseFloor
	recent  []byte
	turn    []byte
	talking bool
	sound   time.Duration
	quiet   time.Duration
	asked   int
}

// NewSegmenter returns a Segmenter that waits for someone to talk.
func NewSegmenter(timing Timing) *Segmenter {
	return &Segmenter{timing: timing}
}

// Feed adds a short piece of audio, about 20 ms, and reports what it meant.
func (s *Segmenter) Feed(pcm []byte) Event {
	level := audio.Loudness(pcm)
	noise := s.noise.update(level)
	if s.talking {
		return s.feedTurn(pcm, level < math.Max(noise*quietRatio, quietestQuiet))
	}
	return s.feedWaiting(pcm, level >= math.Max(noise*startRatio, quietestStart))
}

// Turn returns the audio of the turn so far. It is only valid until the next Feed.
func (s *Segmenter) Turn() []byte {
	return s.turn
}

// Quiet returns how long it has been quiet at the end of the turn.
func (s *Segmenter) Quiet() time.Duration {
	return s.quiet
}

// Continue puts audio from before in front of the turn in progress.
func (s *Segmenter) Continue(before []byte) {
	s.turn = slices.Concat(before, s.turn)
}

// Finish ends the turn, returns its audio and waits for the next one.
func (s *Segmenter) Finish() []byte {
	turn := s.turn
	s.turn, s.recent = nil, nil
	s.talking = false
	s.sound, s.quiet, s.asked = 0, 0, 0
	return turn
}

// feedWaiting listens for someone to start.
func (s *Segmenter) feedWaiting(pcm []byte, loud bool) Event {
	s.recent = append(s.recent, pcm...)
	if extra := len(s.recent) - audio.Bytes(s.timing.Preroll); extra > 0 {
		s.recent = s.recent[extra:]
	}
	if !loud {
		s.sound = max(s.sound-audio.Duration(pcm), 0)
		return Nothing
	}
	s.sound += audio.Duration(pcm)
	if s.sound < s.timing.Onset {
		return Nothing
	}
	s.talking = true
	s.turn = append([]byte(nil), s.recent...)
	s.quiet, s.asked = 0, 0
	return Started
}

// feedTurn listens for the end of a turn.
func (s *Segmenter) feedTurn(pcm []byte, isQuiet bool) Event {
	s.turn = append(s.turn, pcm...)
	if audio.Duration(s.turn) >= s.timing.Longest {
		return Ended
	}
	if !isQuiet {
		s.quiet, s.asked = 0, 0
		return Nothing
	}
	s.quiet += audio.Duration(pcm)
	if s.quiet >= s.timing.GiveUp {
		return Ended
	}
	if int(s.quiet/s.timing.Pause) > s.asked {
		s.asked++
		return Paused
	}
	return Nothing
}
