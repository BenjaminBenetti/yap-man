package engine

import (
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/BenjaminBenetti/yap-man/internal/audio"
)

// interruptible is a rig in hands-free mode, which has a microphone of its own here: the
// one without what the computer plays. So it can be told apart from that of a hold.
type interruptible struct {
	*rig
	microphone *fakeMic
}

// newInterruptible starts hands-free mode, and lets it hear some quiet.
func newInterruptible(t *testing.T, server *fakeServer) *interruptible {
	t.Helper()
	r := &interruptible{rig: newRig(t, server)}
	r.microphone = r.mic
	r.commands <- Command{Command: "start", Mode: HandsFree, CancelEcho: true}
	r.expect(Event{Event: "state", State: Listening})
	r.sayFreely(noise(0, time.Second))
	return r
}

// sayFreely says something that only hands-free mode hears.
func (r *interruptible) sayFreely(pcm []byte) {
	r.t.Helper()
	r.mic = r.echoless
	r.say(pcm)
}

// sayHeld says something with the key held. Both microphones hear it.
func (r *interruptible) sayHeld(pcm []byte) {
	r.t.Helper()
	r.sayFreely(pcm)
	r.mic = r.microphone
	r.say(pcm)
}

// letGo ends a hold, and checks that hands-free mode goes on.
func (r *interruptible) letGo() {
	r.t.Helper()
	r.commands <- Command{Command: "stop", Mode: Hold}
	r.expect(Event{Event: "state", State: Working})
	r.sayHeld(noise(0, time.Second))
	r.expect(Event{Event: "state", State: Listening})
}

// expectLength checks how long the last recording was that the server got.
func (r *interruptible) expectLength(least, most time.Duration) {
	r.t.Helper()
	got := r.server.texts()
	if last := got[len(got)-1]; last < least || last > most {
		r.t.Errorf("the last recording is %v long, want %v to %v", last, least, most)
	}
}

// TestHoldInterrupts checks that what is said in a hold is a text of its own, and that
// hands-free mode hears nothing of it and goes on afterwards.
func TestHoldInterrupts(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := newInterruptible(t, &fakeServer{ended: true})
		for range 2 {
			r.commands <- Command{Command: "start", Mode: Hold}
			r.sayHeld(talking(3 * time.Second))
			r.letGo()
			got := <-r.events
			if got.Event != "text" || got.Submit {
				t.Fatalf("got %+v, want the text of the hold", got)
			}
			r.expectLength(3*time.Second, 4*time.Second)
			r.sayFreely(noise(0, 6*time.Second))
			r.expectNothing()
		}
		r.sayFreely(talking(time.Second))
		r.sayFreely(noise(0, 4*time.Second))
		r.expect(Event{Event: "text", Text: "text 3", Submit: true})
		r.expectLength(time.Second, 3*time.Second)
	})
}

// TestHoldInterruptsTurn checks that what was being said before a hold still becomes a
// text, without what is said in the hold.
func TestHoldInterruptsTurn(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := newInterruptible(t, &fakeServer{ended: true})
		r.sayFreely(talking(time.Second))
		r.commands <- Command{Command: "start", Mode: Hold}
		r.sayHeld(talking(5 * time.Second))
		r.letGo()
		r.expect(Event{Event: "text", Text: "text 1"})
		r.expectLength(5*time.Second, 6*time.Second)
		r.sayFreely(noise(0, 4*time.Second))
		r.expect(Event{Event: "text", Text: "text 2", Submit: true})
		r.expectLength(time.Second, 3*time.Second)
	})
}

// TestHoldInterruptsText checks that a text that is on its way when a hold starts comes
// while the key is held, and says whom it is for.
func TestHoldInterruptsText(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := newInterruptible(t, &fakeServer{ended: true})
		r.sayFreely(talking(time.Second))
		r.sayFreely(noise(0, time.Second))
		r.expectDraft(Event{Event: "draft", ID: 1, Submit: true})
		r.commands <- Command{Command: "start", Mode: Hold}
		r.expectDraft(Event{Event: "draft", ID: 2})
		r.sayHeld(talking(3 * time.Second))
		r.expect(Event{Event: "text", Text: "text 1", Submit: true})
		r.letGo()
		r.expect(Event{Event: "text", Text: "text 2"})
	})
}

// TestTypedSpace checks that hands-free mode misses nothing when the key turns out to be
// typed, and that it is not dropped by a second discard or the end of no hold.
func TestTypedSpace(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := newInterruptible(t, &fakeServer{ended: true})
		r.sayFreely(talking(time.Second))
		r.commands <- Command{Command: "start", Mode: Hold}
		r.sayHeld(talking(time.Second))
		r.commands <- Command{Command: "discard"}
		r.commands <- Command{Command: "discard"}
		r.commands <- Command{Command: "stop", Mode: Hold}
		r.sayFreely(talking(time.Second))
		r.sayFreely(noise(0, 4*time.Second))
		r.expect(Event{Event: "text", Text: "text 1", Submit: true})
		r.expectLength(3*time.Second, 5*time.Second)
		r.expectNothing()
	})
}

// TestHoldInterruptsSettings checks that hands-free mode follows its settings during a
// hold.
func TestHoldInterruptsSettings(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := newInterruptible(t, &fakeServer{ended: true})
		r.commands <- Command{Command: "start", Mode: Hold}
		r.sayHeld(talking(time.Second))
		r.letGo()
		r.expect(Event{Event: "text", Text: "text 1"})

		r.commands <- Command{Command: "start", Mode: Hold}
		r.commands <- Command{Command: "pace", Pace: 2}
		r.commands <- Command{Command: "discard"}
		r.sayFreely(talking(time.Second))
		r.sayFreely(noise(0, 2*patience-rewriting-300*time.Millisecond))
		r.expectNothing()
		r.sayFreely(noise(0, time.Second))
		r.expect(Event{Event: "text", Text: "text 2", Submit: true})
	})
}

// TestHoldInterruptsCancel checks that cancelling drops the hold and what it interrupted.
func TestHoldInterruptsCancel(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := newInterruptible(t, &fakeServer{ended: true})
		r.sayFreely(talking(time.Second))
		r.commands <- Command{Command: "start", Mode: Hold}
		r.sayHeld(talking(time.Second))
		r.commands <- Command{Command: "cancel"}
		r.expect(Event{Event: "state", State: Idle})
		r.expectDraft(Event{Event: "dropped", ID: 2})
		r.expectDraft(Event{Event: "dropped", ID: 1})
		r.expectNothing()
		if got := r.server.texts(); len(got) != 0 {
			t.Errorf("recordings of %v were sent", got)
		}
	})
}

// TestHoldInterruptsFailure checks that a hold is not lost with the microphone of what
// it interrupted.
func TestHoldInterruptsFailure(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := newInterruptible(t, &fakeServer{ended: true})
		r.commands <- Command{Command: "start", Mode: Hold}
		r.sayHeld(talking(time.Second))
		r.echoless.fail <- errors.New("the microphone stopped")
		r.expect(Event{Event: "error", Message: "the microphone stopped"})
		r.mic = r.microphone
		r.say(talking(time.Second))
		r.commands <- Command{Command: "stop", Mode: Hold}
		r.expect(Event{Event: "state", State: Working})
		r.say(noise(0, time.Second))
		r.expect(Event{Event: "text", Text: "text 1"})
		r.expect(Event{Event: "state", State: Idle})
	})
}

// TestLongHold checks that not all of a long hold is kept for what it interrupted.
func TestLongHold(t *testing.T) {
	piece := audio.Plain(noise(0, 20*time.Millisecond))
	interrupted := &session{mode: HandsFree}
	e := &Engine{session: &session{mode: Hold}, interrupted: interrupted}
	for range 2 * missable {
		e.hear(t.Context(), interrupted, piece)
	}
	if got := len(interrupted.missed); got != missable {
		t.Errorf("%d pieces are kept, want %d", got, missable)
	}
}
