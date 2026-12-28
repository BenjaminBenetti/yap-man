package echo

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/BenjaminBenetti/yap-man/internal/audio"
)

// device plays the same sound over and over, as fast as a real one, and fails after a
// while if that is set.
type device struct {
	pcm   []byte
	fails time.Duration
	tries int
}

// errDevice is how a device fails.
var errDevice = errors.New("unplugged")

// Record passes on the sound.
func (d *device) Record(ctx context.Context, sink func(audio.Piece)) error {
	d.tries++
	for at := time.Duration(0); ctx.Err() == nil; at += 20 * time.Millisecond {
		if d.fails > 0 && at >= d.fails {
			return errDevice
		}
		time.Sleep(20 * time.Millisecond)
		sink(audio.Plain(d.pcm))
	}
	return nil
}

// newDevice returns a device whose sound has this byte in it.
func newDevice(level byte) *device {
	return &device{pcm: bytes.Repeat([]byte{0, level}, pieceLength/2)}
}

// TestRecorder records with something playing: pieces have the usual length, and all of
// the sound is there.
func TestRecorder(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, stop := context.WithTimeout(t.Context(), 4*time.Second)
		defer stop()
		fake := &fakeCanceller{}
		r := NewRecorder(newDevice(3), newDevice(16), func() (Canceller, error) { return fake, nil }, func(err error) { t.Error(err) })
		var length time.Duration
		cleaned := 0
		err := r.Record(ctx, func(piece audio.Piece) {
			if len(piece.Sound) != pieceLength || len(piece.Voice) != pieceLength || piece.Sound[1] != 3 {
				t.Fatalf("a piece of %d and %d bytes, with %d", len(piece.Sound), len(piece.Voice), piece.Sound[1])
			}
			length += audio.Duration(piece.Sound)
			if piece.IsCleaned {
				cleaned++
			}
		})
		if err != nil || length < 3800*time.Millisecond || cleaned < 185 {
			t.Errorf("got %v, %d pieces of it cleaned, %v", length, cleaned, err)
		}
		if !fake.isClosed {
			t.Error("the canceller is still open")
		}
	})
}

// TestRecorderDevices checks what happens when a device fails: without the speakers it
// goes on, and tries them again.
func TestRecorderDevices(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		microphone, speakers := newDevice(3), newDevice(16)
		microphone.fails, speakers.fails = 9*time.Second, 100*time.Millisecond
		r := NewRecorder(microphone, speakers, func() (Canceller, error) { return &fakeCanceller{}, nil }, func(err error) { t.Error(err) })
		var length time.Duration
		err := r.Record(t.Context(), func(piece audio.Piece) { length += audio.Duration(piece.Sound) })
		if !errors.Is(err, errDevice) || length < 8800*time.Millisecond || speakers.tries < 4 {
			t.Errorf("got %v and %v, after trying the speakers %d times", length, err, speakers.tries)
		}
	})
}

// slowCanceller takes longer for a hop than the hop lasts.
type slowCanceller struct{ fakeCanceller }

// Cancel takes twice as long as there is time.
func (s *slowCanceller) Cancel(heard, played []byte) (audio.Piece, error) {
	time.Sleep(32 * time.Millisecond)
	return s.fakeCanceller.Cancel(heard, played)
}

// TestRecorderSlow checks that a slow computer goes on without cleaning, and catches up.
func TestRecorderSlow(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, stop := context.WithTimeout(t.Context(), 20*time.Second)
		defer stop()
		var reported []error
		r := NewRecorder(newDevice(3), newDevice(16), func() (Canceller, error) { return &slowCanceller{}, nil }, func(err error) { reported = append(reported, err) })
		var length time.Duration
		if err := r.Record(ctx, func(piece audio.Piece) { length += audio.Duration(piece.Sound) }); err != nil {
			t.Error(err)
		}
		if len(reported) != 1 || !errors.Is(reported[0], errSlow) || length < 19800*time.Millisecond {
			t.Errorf("reported %v, and got %v", reported, length)
		}
	})
}
