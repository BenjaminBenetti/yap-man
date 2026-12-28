// Package echo takes what the computer plays out of what the microphone hears, so that
// a video is not taken for someone who talks.
//
//	microphone ─┐                 ┌─ nothing is played ─► as it is ─────────┐
//	            ├─► pairer ─► cleaner                                       ├─► Piece
//	speakers  ──┘                 └─ a video ─► yap-echo ─► Voice, Sound ───┘
//
// yap-echo is a small program that runs two models of LocalVQE
// (https://github.com/localai-org/LocalVQE): see the folder echo.
package echo

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/BenjaminBenetti/yap-man/internal/audio"
)

const (
	// pieceLength is how much audio is passed on at a time, in bytes. It is as much as
	// without cleaning.
	pieceLength = audio.BytesPerSecond / 50
	// backlog is how many pieces of audio can wait: about 4 s of both devices.
	backlog = 400
	// behind is how many of them mean that the computer cannot keep up.
	behind = backlog / 2
	// speakersPause is how long to wait before trying the speakers again.
	speakersPause = 2 * time.Second
)

// errSlow means that cleaning takes longer than talking.
var errSlow = errors.New("this computer is too slow for it")

// Source passes audio to sink until ctx is done. The audio is only valid during the call.
type Source interface {
	Record(ctx context.Context, sink func(audio.Piece)) error
}

// Recorder records the microphone without what the computer plays.
type Recorder struct {
	microphone Source
	speakers   Source
	open       func() (Canceller, error)
	report     func(error)
}

// NewRecorder returns a Recorder. open starts a canceller, and report is told why the
// microphone is left as it is, if something does not work.
func NewRecorder(microphone, speakers Source, open func() (Canceller, error), report func(error)) *Recorder {
	return &Recorder{microphone: microphone, speakers: speakers, open: open, report: func(err error) {
		report(fmt.Errorf("echo cancellation is off for now: %w", err))
	}}
}

// arrival is a piece of audio from one of the devices. All go through one channel, which
// keeps them in order.
type arrival struct {
	pcm      []byte
	isPlayed bool
}

// Record passes audio to sink as it comes in, until ctx is done. The audio is
// only valid during the call. Stopping through ctx is not an error.
func (r *Recorder) Record(ctx context.Context, sink func(audio.Piece)) error {
	// Both devices are closed when it returns.
	var devices sync.WaitGroup
	defer devices.Wait()
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	arrivals := make(chan arrival, backlog)
	pass := func(isPlayed bool) func(audio.Piece) {
		return func(piece audio.Piece) {
			select {
			case arrivals <- arrival{bytes.Clone(piece.Sound), isPlayed}:
			case <-ctx.Done():
			}
		}
	}
	devices.Go(func() { r.followSpeakers(ctx, pass(true)) })
	ended := make(chan error, 1)
	devices.Go(func() { ended <- r.microphone.Record(ctx, pass(false)) })

	cleaning := &cleaner{open: r.open, report: r.report}
	defer cleaning.close()
	pairs, pieces := pairer{}, regrouper{sink: sink}
	for {
		select {
		case err := <-ended:
			return err
		case next := <-arrivals:
			if len(arrivals) >= behind {
				cleaning.giveUp(errSlow)
			}
			if next.isPlayed {
				pairs.play(next.pcm)
			} else {
				pairs.hear(next.pcm)
			}
		}
		for {
			heard, played, ok := pairs.next()
			if !ok {
				break
			}
			pieces.add(cleaning.clean(pair{heard, played}))
		}
	}
}

// followSpeakers records what the computer plays until ctx is done. There may be no
// speakers for a while, and then nothing is played.
func (r *Recorder) followSpeakers(ctx context.Context, sink func(audio.Piece)) {
	for ctx.Err() == nil {
		_ = r.speakers.Record(ctx, sink)
		select {
		case <-time.After(speakersPause):
		case <-ctx.Done():
		}
	}
}

// regrouper makes hops into pieces of the usual length.
type regrouper struct {
	sink    func(audio.Piece)
	waiting audio.Piece
}

// add takes a hop, and passes on the pieces that are complete.
func (g *regrouper) add(next audio.Piece) {
	g.waiting.Sound = append(g.waiting.Sound, next.Sound...)
	g.waiting.Voice = append(g.waiting.Voice, next.Voice...)
	g.waiting.IsCleaned = next.IsCleaned
	for len(g.waiting.Sound) >= pieceLength {
		g.sink(audio.Piece{
			Sound:     g.waiting.Sound[:pieceLength],
			Voice:     g.waiting.Voice[:pieceLength],
			IsCleaned: g.waiting.IsCleaned,
		})
		g.waiting.Sound = g.waiting.Sound[pieceLength:]
		g.waiting.Voice = g.waiting.Voice[pieceLength:]
	}
}
