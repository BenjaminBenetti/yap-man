package echo

import (
	"bytes"
	"errors"
	"testing"

	"github.com/BenjaminBenetti/yap-man/internal/audio"
)

// loud is a hop with sound.
var loud = bytes.Repeat([]byte{0, 16}, hop/2)

// fakeCanceller counts what it is asked, and fails after a number of hops if that is set.
type fakeCanceller struct {
	hops, failsAfter int
	first            []byte
	isClosed         bool
}

// Cancel returns the hop, with silence for a voice.
func (f *fakeCanceller) Cancel(heard, _ []byte) (audio.Piece, error) {
	if f.hops == 0 {
		f.first = bytes.Clone(heard)
	}
	f.hops++
	if f.failsAfter > 0 && f.hops > f.failsAfter {
		return audio.Piece{}, errors.New("broken")
	}
	return audio.Piece{Sound: heard, Voice: silence, IsCleaned: true}, nil
}

// Close notes that it was closed.
func (f *fakeCanceller) Close() {
	f.isClosed = true
}

// TestCleaner checks that the microphone is only cleaned while something is played, and
// a bit longer.
func TestCleaner(t *testing.T) {
	fake := &fakeCanceller{}
	opened := 0
	c := &cleaner{
		open:   func() (Canceller, error) { opened++; return fake, nil },
		report: func(err error) { t.Errorf("reported %v", err) },
	}
	cleaned := func(played []byte, hops int) int {
		count := 0
		for i := range hops {
			heard := bytes.Repeat([]byte{byte(i), 1}, hop/2)
			if piece := c.clean(pair{heard, played}); piece.IsCleaned {
				count++
			} else if !bytes.Equal(piece.Voice, heard) {
				t.Fatal("the microphone was changed")
			}
		}
		return count
	}
	if got := cleaned(silence, 100); got != 0 || opened != 0 {
		t.Errorf("cleaned %d hops of silence, opened %d", got, opened)
	}
	if got := cleaned(loud, 50); got != 50 || fake.hops != 50+warmUp || fake.first[0] != 100-warmUp {
		t.Errorf("cleaned %d of 50 hops, the canceller got %d from hop %d", got, fake.hops, fake.first[0])
	}
	if got := cleaned(silence, 500); got != tail-1 {
		t.Errorf("cleaned %d hops after the last sound", got)
	}
	if got := cleaned(loud, 1); got != 1 || opened != 1 {
		t.Errorf("cleaned %d hops later, opened %d", got, opened)
	}
	c.close()
	if !fake.isClosed {
		t.Error("the canceller is still open")
	}
}

// TestCleanerGivesUp checks that a canceller that does not work is reported once, and
// that the microphone goes on without it.
func TestCleanerGivesUp(t *testing.T) {
	for name, open := range map[string]func() (Canceller, error){
		"it is missing": func() (Canceller, error) { return nil, errors.New("missing") },
		"it breaks":     func() (Canceller, error) { return &fakeCanceller{failsAfter: 3}, nil },
	} {
		reports, opened := 0, 0
		c := &cleaner{
			open:   func() (Canceller, error) { opened++; return open() },
			report: func(error) { reports++ },
		}
		var last audio.Piece
		for range 10 {
			last = c.clean(pair{loud, loud})
		}
		if reports != 1 || opened != 1 || last.IsCleaned || !bytes.Equal(last.Voice, loud) {
			t.Errorf("%s: %d reports, opened %d times, cleaned %v", name, reports, opened, last.IsCleaned)
		}
	}
}
