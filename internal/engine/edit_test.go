package engine

import (
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

// TestEdit checks an edit: one thing is said, the text is changed that way, and
// it listens no more.
func TestEdit(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := newRig(t, &fakeServer{ended: true})
		r.start(Edit)
		r.commands <- Command{Command: "text", Text: "old"}
		r.commands <- Command{Command: "text", Text: "too late"}
		r.say(noise(0, 10*time.Second))
		r.expectNothing()
		r.say(noise(40, time.Second))
		r.say(noise(0, 700*time.Millisecond))
		r.expect(Event{Event: "edited", Text: "old|text 1 as-said"})
		r.expect(Event{Event: "state", State: Idle})
		r.expectNothing()
		if got := r.server.prepared; len(got) != 1 || got[0] != "edit" {
			t.Errorf("prepared %q", got)
		}
	})
}

// TestEditTextIsLate checks that nothing is lost if someone is done talking
// before the text is there.
func TestEditTextIsLate(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := newRig(t, &fakeServer{ended: true})
		r.start(Edit)
		r.say(noise(0, time.Second))
		r.say(noise(40, time.Second))
		r.say(noise(0, time.Second))
		r.expectNothing()
		r.commands <- Command{Command: "text", Text: "old"}
		r.expect(Event{Event: "edited", Text: "old|text 1 as-said"})
		r.expect(Event{Event: "state", State: Idle})
	})
}

// TestEditGoesOn checks that someone who goes on after a pause asks for one
// change, and not for two.
func TestEditGoesOn(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := newRig(t, &fakeServer{ended: true, release: make(chan struct{})})
		r.start(Edit)
		r.commands <- Command{Command: "text", Text: "old"}
		for range 2 {
			r.say(append(talking(time.Second), noise(0, 700*time.Millisecond)...))
		}
		close(r.server.release)
		r.expect(Event{Event: "edited", Text: "old|text 1 as-said"})
		r.expect(Event{Event: "state", State: Idle})
		if got := r.server.texts(); len(got) != 1 || got[0] < 3*time.Second || r.server.edits != 1 {
			t.Errorf("%d edits, recordings of %v", r.server.edits, got)
		}
	})
}

// TestEditEnds checks that an edit without a result ends as well, with its draft.
func TestEditEnds(t *testing.T) {
	tests := []struct {
		name   string
		server *fakeServer
		end    func(r *rig)
	}{
		{"canceled while talking", &fakeServer{}, func(r *rig) {
			r.commands <- Command{Command: "cancel"}
		}},
		{"canceled without the text", &fakeServer{ended: true}, func(r *rig) {
			r.say(noise(0, time.Second))
			r.commands <- Command{Command: "cancel"}
			r.expect(Event{Event: "state", State: Working})
		}},
		{"the server is down", &fakeServer{ended: true, err: errors.New("down")}, func(r *rig) {
			r.say(noise(0, 700*time.Millisecond))
			r.expect(Event{Event: "error", Message: "down"})
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				r := newRig(t, tt.server)
				r.start(Edit)
				r.say(noise(0, time.Second))
				r.say(noise(40, time.Second))
				tt.end(r)
				r.expect(Event{Event: "state", State: Idle})
				r.expectDraft(Event{Event: "dropped", ID: 1})
				// It can be used again right away.
				r.server.mu.Lock()
				r.server.err, r.server.ended = nil, true
				r.server.mu.Unlock()
				r.start(Edit)
				r.commands <- Command{Command: "text", Text: "old"}
				r.say(noise(0, time.Second))
				r.say(noise(40, time.Second))
				r.say(noise(0, 700*time.Millisecond))
				got := <-r.events
				if got.Event != "edited" {
					t.Errorf("then got %+v", got)
				}
			})
		})
	}
}
