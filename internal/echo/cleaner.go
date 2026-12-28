package echo

import (
	"github.com/BenjaminBenetti/yap-man/internal/audio"
)

const (
	// audible is how loud something has to be played to matter, from 0 to 1. Programs
	// that only have the speakers open play silence.
	audible = 0.0003
	// tail is for how many hops the microphone is cleaned after the last sound: 2 s.
	// Rooms echo, and videos pause.
	tail = 125
	// warmUp is how many hops from before a sound the models hear first.
	warmUp = 10
)

// Canceller takes what the computer played out of what the microphone heard.
type Canceller interface {
	// Cancel returns one hop of heard without played. The result is only valid until
	// the next call.
	Cancel(heard, played []byte) (audio.Piece, error)
	// Close ends it.
	Close()
}

// pair is one hop of both.
type pair struct {
	heard, played []byte
}

// cleaner cleans the microphone only while the computer plays something. Even the
// best canceller damages a voice a bit, and it takes some of the processor.
type cleaner struct {
	open   func() (Canceller, error)
	report func(error)

	canceller Canceller
	// before are the last hops in which nothing was played.
	before []pair
	// left is how many hops are still to be cleaned if nothing more is played.
	left  int
	isOff bool
}

// clean returns the hop to go on with.
func (c *cleaner) clean(next pair) audio.Piece {
	if audio.Loudness(next.played) >= audible {
		c.left = tail
	}
	if c.isOff || c.left == 0 {
		c.before = append(c.before, next)
		if len(c.before) > warmUp {
			c.before = c.before[1:]
		}
		return audio.Plain(next.heard)
	}
	c.left--
	piece, err := c.cancel(next)
	if err != nil {
		c.giveUp(err)
		return audio.Plain(next.heard)
	}
	return piece
}

// cancel cleans one hop, and before that the ones that the canceller has missed.
func (c *cleaner) cancel(next pair) (audio.Piece, error) {
	if c.canceller == nil {
		canceller, err := c.open()
		if err != nil {
			return audio.Piece{}, err
		}
		c.canceller = canceller
	}
	for _, missed := range c.before {
		if _, err := c.canceller.Cancel(missed.heard, missed.played); err != nil {
			return audio.Piece{}, err
		}
	}
	c.before = nil
	return c.canceller.Cancel(next.heard, next.played)
}

// giveUp leaves the microphone as it is from here on, and says why.
func (c *cleaner) giveUp(err error) {
	if c.isOff {
		return
	}
	c.isOff = true
	c.close()
	c.report(err)
}

// close ends the canceller.
func (c *cleaner) close() {
	if c.canceller != nil {
		c.canceller.Close()
		c.canceller = nil
	}
}
