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
	// It is twice as much when what the computer plays was taken out of the audio: that
	// also takes a bit out of the first word.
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

// shortestPause is the least quiet that says something: there is some in a word too.
const shortestPause = 300 * time.Millisecond

// Paced returns the timing for someone who takes pace times as long as usual over a
// pause. More than usual only moves the end, as wondering earlier does no harm.
func (t Timing) Paced(pace float64) Timing {
	t.Pause = max(scale(t.Pause, min(pace, 1)), shortestPause)
	t.GiveUp = scale(t.GiveUp, pace)
	return t
}

// scale returns factor times d.
func scale(d time.Duration, factor float64) time.Duration {
	return time.Duration(float64(d) * factor)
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
	timing Timing
	noise  noiseFloor
	// cleanNoise is the noise of a voice that was cleaned, which has hardly any.
	cleanNoise noiseFloor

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

// SetTiming changes the timing, also of the turn in progress.
func (s *Segmenter) SetTiming(timing Timing) {
	s.timing = timing
	s.asked = int(s.quiet / timing.Pause)
}

// Feed adds a short piece of audio, about 20 ms, and reports what it meant.
func (s *Segmenter) Feed(piece audio.Piece) Event {
	level := audio.Loudness(piece.Voice)
	floor, preroll := &s.noise, s.timing.Preroll
	if piece.IsCleaned {
		floor, preroll = &s.cleanNoise, 2*preroll
	}
	noise := floor.update(level)
	if s.talking {
		return s.feedTurn(piece.Sound, level < math.Max(noise*quietRatio, quietestQuiet))
	}
	return s.feedWaiting(piece.Sound, preroll, level >= math.Max(noise*startRatio, quietestStart))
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

// feedWaiting listens for someone to start, and keeps preroll of the audio.
func (s *Segmenter) feedWaiting(pcm []byte, preroll time.Duration, loud bool) Event {
	s.recent = append(s.recent, pcm...)
	if extra := len(s.recent) - audio.Bytes(preroll); extra > 0 {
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
