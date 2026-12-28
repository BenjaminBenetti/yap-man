package engine

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"math/rand/v2"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/BenjaminBenetti/yap-man/internal/audio"
	"github.com/BenjaminBenetti/yap-man/internal/turn"
	"github.com/BenjaminBenetti/yap-man/internal/wording"
)

// sound is audio for the microphone. heard is closed once it was recorded, or the
// recording was over.
type sound struct {
	pcm   []byte
	heard chan struct{}
}

// fakeMic plays the sounds that the test queues, as fast as a real one.
type fakeMic struct {
	sounds chan sound
	fail   chan error
}

// Record passes on what is queued until ctx is done or the microphone fails.
func (m *fakeMic) Record(ctx context.Context, sink func(audio.Piece)) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		case err := <-m.fail:
			return err
		case next := <-m.sounds:
			for piece := range slices.Chunk(next.pcm, audio.Bytes(20*time.Millisecond)) {
				if ctx.Err() != nil {
					break
				}
				time.Sleep(audio.Duration(piece))
				sink(audio.Plain(piece))
			}
			close(next.heard)
		}
	}
}

// fakeServer numbers the recordings it gets, and judges pauses as it is told.
type fakeServer struct {
	mu      sync.Mutex
	got     []time.Duration
	err     error
	ended   bool
	turnErr error
	// says is the text of every recording; numbered ones if it is empty.
	says     string
	judgings int
	drafts   int
	// edits is how many texts were changed.
	edits int
	// prepared has the style of each recording that was announced.
	prepared []wording.Style
	release  chan struct{}
	// reading holds back drafts until something is sent. What it is, is the draft.
	reading chan string
}

// Prepare notes the style.
func (s *fakeServer) Prepare(style wording.Style) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.prepared = append(s.prepared, style)
}

// PrepareEdit notes it like a style.
func (s *fakeServer) PrepareEdit() { s.Prepare("edit") }

// Edit puts the text and the change together.
func (s *fakeServer) Edit(_ context.Context, text, change string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.edits++
	return text + "|" + change, nil
}

// Dictate returns "text 1", "text 2" and so on.
func (s *fakeServer) Dictate(ctx context.Context, pcm []byte, style wording.Style) (string, error) {
	if s.release != nil {
		select {
		case <-s.release:
		case <-ctx.Done():
			return "", ctx.Err()
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.got = append(s.got, audio.Duration(pcm))
	if s.err != nil {
		return "", s.err
	}
	if s.says != "" {
		return s.says, nil
	}
	text := "text " + string(rune('0'+len(s.got)))
	if style != "" {
		text += " " + string(style)
	}
	return text, nil
}

// Draft returns how many seconds of audio it got.
func (s *fakeServer) Draft(ctx context.Context, pcm []byte) (string, error) {
	s.mu.Lock()
	reading := s.reading
	s.mu.Unlock()
	if reading != nil {
		select {
		case text := <-reading:
			return text, nil
		case <-ctx.Done():
			return "", ctx.Err()
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.drafts++
	return audio.Duration(pcm).Round(100 * time.Millisecond).String(), s.err
}

// TurnEnded gives the judgement that was set.
func (s *fakeServer) TurnEnded(context.Context, []byte) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.judgings++
	return s.ended, s.turnErr
}

// texts returns how long the recordings were that it got.
func (s *fakeServer) texts() []time.Duration {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.got)
}

// judged returns how many pauses it was asked about.
func (s *fakeServer) judged() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.judgings
}

// rig is an engine with fakes around it. It needs the clock of synctest, which
// goes on only once everything has been done: no test depends on how busy the
// computer is.
type rig struct {
	t   *testing.T
	mic *fakeMic
	// echoless is the microphone without what the computer plays.
	echoless *fakeMic
	server   *fakeServer
	commands chan Command
	events   chan Event
	// drafts gets the events about the words so far, and events all others.
	drafts chan Event
}

// newRig starts an engine and waits until it is idle.
func newRig(t *testing.T, server *fakeServer) *rig {
	t.Helper()
	r := &rig{
		t:        t,
		mic:      &fakeMic{sounds: make(chan sound), fail: make(chan error)},
		echoless: &fakeMic{sounds: make(chan sound), fail: make(chan error)},
		server:   server,
		commands: make(chan Command),
		events:   make(chan Event, 1000),
		drafts:   make(chan Event, 1000),
	}
	in, out := io.Pipe()
	t.Cleanup(func() { _ = out.Close() })
	go New(r.mic, r.echoless, server, NewEmitter(out)).Run(t.Context(), r.commands)
	go func() {
		lines := json.NewDecoder(in)
		for {
			var event Event
			if lines.Decode(&event) != nil {
				return
			}
			switch event.Event {
			case "level":
			case "draft", "dropped":
				r.drafts <- event
			default:
				if event.Event == "text" {
					r.drafts <- event
				}
				event.ID = 0
				r.events <- event
			}
		}
	}()
	r.expect(Event{Event: "state", State: Idle})
	return r
}

// expect waits for the next event other than a level.
func (r *rig) expect(want Event) {
	r.t.Helper()
	select {
	case got := <-r.events:
		if got != want {
			r.t.Fatalf("got %+v, want %+v", got, want)
		}
	case <-time.After(5 * time.Second):
		r.t.Fatalf("no event, want %+v", want)
	}
}

// expectNothing checks that no event comes.
func (r *rig) expectNothing() {
	r.t.Helper()
	select {
	case got := <-r.events:
		r.t.Fatalf("got %+v, want nothing", got)
	case <-time.After(100 * time.Millisecond):
	}
}

// say plays audio and waits until the engine has dealt with it.
func (r *rig) say(pcm []byte) {
	r.t.Helper()
	next := sound{pcm: pcm, heard: make(chan struct{})}
	select {
	case r.mic.sounds <- next:
	case <-time.After(5 * time.Second):
		r.t.Fatal("nothing is recording")
	}
	<-next.heard
	synctest.Wait()
}

// expectDraft skips drafts until want comes.
func (r *rig) expectDraft(want Event) {
	r.t.Helper()
	var seen []Event
	for {
		select {
		case got := <-r.drafts:
			if got == want {
				return
			}
			seen = append(seen, got)
		case <-time.After(5 * time.Second):
			r.t.Fatalf("%+v never came, only %+v", want, seen)
		}
	}
}

// start begins a recording.
func (r *rig) start(mode Mode) {
	r.t.Helper()
	r.commands <- Command{Command: "start", Mode: mode}
	r.expect(Event{Event: "state", State: Listening})
}

// wordGap is the quiet in each second of talking.
const wordGap = 200 * time.Millisecond

// talking returns sound with gaps between the words, for a number of seconds.
func talking(d time.Duration) []byte {
	second := append(noise(0, wordGap), noise(40, time.Second-wordGap)...)
	return bytes.Repeat(second, int(d/time.Second))
}

// noise returns sound with some variation, like a voice or a room.
func noise(level byte, d time.Duration) []byte {
	random := rand.New(rand.NewPCG(3, 4))
	pcm := make([]byte, audio.Bytes(d))
	for i := 1; i < len(pcm); i += 2 {
		if level == 0 {
			pcm[i-1] = byte(random.IntN(16))
		} else {
			pcm[i] = byte(random.IntN(int(level)))
		}
	}
	return pcm
}

// TestHold checks a hold: everything said until the end comes back as one text.
func TestHold(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := newRig(t, &fakeServer{})
		r.start(Hold)
		r.say(noise(20, time.Second))
		r.commands <- Command{Command: "stop"}
		r.expect(Event{Event: "state", State: Working})
		r.say(noise(20, 600*time.Millisecond)) // the last word
		r.say(noise(0, time.Second))
		r.expect(Event{Event: "text", Text: "text 1"})
		r.expect(Event{Event: "state", State: Idle})
		if got := r.server.texts()[0]; got != 1860*time.Millisecond {
			t.Errorf("the server got %v", got)
		}
		if got := r.server.prepared; len(got) != 1 {
			t.Errorf("the server was told %d times to get ready", len(got))
		}
	})
}

// TestDrafts checks that the words so far are shown during a recording and until
// its text is there.
func TestDrafts(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := newRig(t, &fakeServer{release: make(chan struct{})})
		r.start(Hold)
		r.expectDraft(Event{Event: "draft", ID: 1})
		r.say(noise(20, time.Second))
		r.expectDraft(Event{Event: "draft", ID: 1, Text: "500ms"})
		r.say(noise(20, time.Second))
		r.expectDraft(Event{Event: "draft", ID: 1, Text: "1.9s"})
		r.commands <- Command{Command: "stop"}
		r.say(noise(0, time.Second))
		r.expectDraft(Event{Event: "draft", ID: 1, Text: "2.3s", Final: true})
		close(r.server.release)
		r.expectDraft(Event{Event: "text", ID: 1, Text: "text 1"})
	})
}

// TestDraftGoesOn checks that a turn that goes on keeps its draft.
func TestDraftGoesOn(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := newRig(t, &fakeServer{ended: true, release: make(chan struct{})})
		r.start(HandsFree)
		r.say(noise(0, time.Second))
		r.say(append(talking(time.Second), noise(0, 600*time.Millisecond)...))
		r.say(noise(0, 100*time.Millisecond))
		r.expectDraft(Event{Event: "draft", ID: 1, Text: "1.8s", Final: true, Submit: true})
		r.say(talking(time.Second))
		r.expectDraft(Event{Event: "draft", ID: 1, Text: "1.8s", Submit: true})
		r.say(noise(0, 600*time.Millisecond))
		r.say(noise(0, 100*time.Millisecond))
		r.expectDraft(Event{Event: "draft", ID: 1, Text: "3.5s", Final: true, Submit: true})
		close(r.server.release)
		r.expectDraft(Event{Event: "text", ID: 1, Text: "text 1", Submit: true})
	})
}

// TestDiscard checks that a recording can be dropped without touching the text
// that is on its way.
func TestDiscard(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := newRig(t, &fakeServer{release: make(chan struct{})})
		r.start(Hold)
		r.say(noise(20, time.Second))
		r.commands <- Command{Command: "stop"}
		r.say(noise(0, time.Second))
		r.expect(Event{Event: "state", State: Working})
		r.start(Hold)
		r.say(noise(20, time.Second))
		r.commands <- Command{Command: "discard"}
		r.expect(Event{Event: "state", State: Working})
		r.expectDraft(Event{Event: "dropped", ID: 2})
		close(r.server.release)
		r.expect(Event{Event: "text", Text: "text 1"})
		r.expect(Event{Event: "state", State: Idle})
		r.expectDraft(Event{Event: "text", ID: 1, Text: "text 1"})
	})
}

// TestHoldAgain checks that talking again at once gives a second text, and that
// the first is kept.
func TestHoldAgain(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := newRig(t, &fakeServer{})
		r.start(Hold)
		r.say(noise(20, time.Second))
		r.commands <- Command{Command: "stop"}
		r.expect(Event{Event: "state", State: Working})
		r.start(Hold)
		r.expect(Event{Event: "text", Text: "text 1"})
		r.say(noise(20, time.Second))
		r.commands <- Command{Command: "stop"}
		r.expect(Event{Event: "state", State: Working})
		r.say(noise(0, time.Second))
		r.expect(Event{Event: "text", Text: "text 2"})
	})
}

// TestStyle checks that each recording is written in the style it was begun with.
func TestStyle(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := newRig(t, &fakeServer{})
		for _, want := range []string{"text 1 as-said", "text 2 convey"} {
			r.commands <- Command{Command: "start", Mode: Hold, Style: wording.Style(want[len("text 1 "):])}
			r.expect(Event{Event: "state", State: Listening})
			r.say(noise(20, time.Second))
			r.commands <- Command{Command: "stop"}
			r.say(noise(0, time.Second))
			r.expect(Event{Event: "state", State: Working})
			r.expect(Event{Event: "text", Text: want})
			r.expect(Event{Event: "state", State: Idle})
		}
	})
}

// TestSilentHold checks that nothing is sent if nobody talked.
func TestSilentHold(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := newRig(t, &fakeServer{})
		r.start(Hold)
		r.say(noise(20, 40*time.Millisecond)) // the click of the key
		r.say(noise(0, 2*time.Second))
		r.commands <- Command{Command: "stop"}
		r.say(noise(0, time.Second))
		r.expect(Event{Event: "state", State: Working})
		r.expect(Event{Event: "state", State: Idle})
		r.expectNothing()
		r.expectDraft(Event{Event: "dropped", ID: 1})
	})
}

// TestSlip checks that a hold too short to say anything does nothing.
func TestSlip(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := newRig(t, &fakeServer{})
		r.start(Hold)
		r.say(noise(20, 40*time.Millisecond))
		r.commands <- Command{Command: "stop"}
		r.expect(Event{Event: "state", State: Working})
		r.expect(Event{Event: "state", State: Idle})
		if len(r.server.texts()) != 0 {
			t.Error("the slip was sent")
		}
	})
}

// TestHandsFree checks that turns end when the server says so, are submitted,
// and that listening goes on.
func TestHandsFree(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := newRig(t, &fakeServer{ended: true})
		r.start(HandsFree)
		r.say(noise(0, time.Second))
		for _, text := range []string{"text 1", "text 2"} {
			r.say(noise(40, time.Second))
			r.say(noise(0, 700*time.Millisecond))
			r.expect(Event{Event: "text", Text: text, Submit: true})
		}
		r.commands <- Command{Command: "stop"}
		r.expect(Event{Event: "state", State: Idle})
		r.expectNothing()
	})
}

// TestHandsFreeGoesOn checks that talking again before the text is there makes
// one text of it all, unless the turn before was very long.
func TestHandsFreeGoesOn(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const pause, gap = 600 * time.Millisecond, 100 * time.Millisecond
		// What a turn has from before: talking begins with a gap, and is noticed late.
		lead := turn.DefaultTiming.Preroll - turn.DefaultTiming.Onset - wordGap
		tests := []struct {
			name  string
			first time.Duration
			want  []time.Duration
		}{
			{"a sentence", time.Second, []time.Duration{lead + 2*(time.Second+pause) + gap}},
			{"a long story", joinable, []time.Duration{lead + joinable + pause, gap + time.Second + pause}},
		}
		for _, tt := range tests {
			{
				r := newRig(t, &fakeServer{ended: true, release: make(chan struct{})})
				r.start(HandsFree)
				r.say(noise(0, time.Second))
				for _, talk := range []time.Duration{tt.first, time.Second} {
					r.say(append(talking(talk), noise(0, pause)...))
					r.say(noise(0, gap)) // the server has judged the pause
				}
				close(r.server.release)
				for i := range tt.want {
					r.expect(Event{Event: "text", Text: "text " + string(rune('1'+i)), Submit: true})
				}
				r.expectNothing()
				for i, got := range r.server.texts() {
					if diff := (got - tt.want[i]).Abs(); diff > 50*time.Millisecond {
						t.Errorf("%s: text %d is of %v, want about %v", tt.name, i+1, got, tt.want[i])
					}
				}
			}
		}
	})
}

// afterTurn starts hands-free mode, says something that the server takes its time
// for, and from then on has drafts wait for the test. Then there is a sound.
func (r *rig) afterTurn(sound time.Duration) {
	r.t.Helper()
	r.start(HandsFree)
	r.say(noise(0, time.Second))
	r.say(noise(40, time.Second))
	r.say(noise(0, 1200*time.Millisecond))
	r.server.mu.Lock()
	r.server.reading = make(chan string)
	r.server.mu.Unlock()
	r.say(noise(40, sound))
}

// TestHandsFreeNoise checks that only words are added to the last turn, and that
// its text waits while nobody knows whether a sound is one.
func TestHandsFreeNoise(t *testing.T) {
	const alone, both = 2 * time.Second, 3 * time.Second
	tests := []struct {
		name string
		// drafts are what the server reads in the sound, bit by bit.
		drafts []string
		// late is whether the last turn's text is there before they are.
		late bool
		want []time.Duration
	}{
		{"a cup", []string{"", ""}, false, []time.Duration{alone}},
		{"a cup, read late", []string{"", ""}, true, []time.Duration{alone}},
		{"a word", []string{"", "and"}, false, []time.Duration{both}},
		{"a word, read late", []string{"", "and"}, true, []time.Duration{alone, both}},
	}
	for _, tt := range tests {
		synctest.Test(t, func(t *testing.T) {
			r := newRig(t, &fakeServer{ended: true, release: make(chan struct{})})
			r.afterTurn(300 * time.Millisecond)
			if tt.late {
				close(r.server.release)
				r.expectNothing()
			}
			for _, text := range tt.drafts {
				r.server.reading <- text
				r.say(noise(0, 400*time.Millisecond))
			}
			r.say(noise(0, 700*time.Millisecond)) // the server has judged the pause
			if !tt.late {
				close(r.server.release)
			}
			r.expect(Event{Event: "text", Text: "text " + string(rune('0'+len(tt.want))), Submit: true})
			r.expectNothing()
			got := r.server.texts()
			if len(got) != len(tt.want) {
				t.Fatalf("%s: got %v, want about %v", tt.name, got, tt.want)
			}
			for i := range got {
				if diff := (got[i] - tt.want[i]).Abs(); diff > 500*time.Millisecond {
					t.Errorf("%s: text %d is of %v, want about %v", tt.name, i+1, got[i], tt.want[i])
				}
			}
		})
	}
}

// TestHandsFreeDoubt checks that a text does not wait for long while something
// goes on making a sound without words.
func TestHandsFreeDoubt(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := newRig(t, &fakeServer{ended: true, release: make(chan struct{})})
		r.afterTurn(300 * time.Millisecond)
		close(r.server.release)
		r.say(noise(40, longestDoubt-200*time.Millisecond))
		r.expectNothing()
		r.say(noise(40, 200*time.Millisecond))
		r.expect(Event{Event: "text", Text: "text 1", Submit: true})
	})
}

// TestHandsFreePatience checks that a text that is not rewritten, and so is there
// at once, still leaves time to go on after a pause.
func TestHandsFreePatience(t *testing.T) {
	const second = time.Second
	tests := []struct {
		name string
		says string
		// sounds are played one after another. Then the text must be there, and
		// not before.
		sounds [][]byte
		// want is how much of the sound is in the text, about. Of a pause, some is
		// left out.
		want time.Duration
	}{
		{"done", "", [][]byte{talking(second), noise(0, patience)}, second},
		{"a pause", "", [][]byte{talking(second), noise(0, 2*second), talking(second), noise(0, patience)}, 3 * second},
		{"pauses", "", [][]byte{talking(second), noise(0, 2*second), talking(second), noise(0, 2*second), talking(second), noise(0, patience)}, 5 * second},
		{"stop", "Stop.", [][]byte{talking(second), noise(0, 700*time.Millisecond)}, second},
	}
	for _, tt := range tests {
		synctest.Test(t, func(t *testing.T) {
			r := newRig(t, &fakeServer{ended: true, says: tt.says})
			r.commands <- Command{Command: "start", Mode: HandsFree, Style: wording.AsSaid}
			r.expect(Event{Event: "state", State: Listening})
			r.say(noise(0, second))
			last := len(tt.sounds) - 1
			for _, sound := range tt.sounds[:last] {
				r.say(sound)
			}
			r.say(tt.sounds[last][:len(tt.sounds[last])-audio.Bytes(100*time.Millisecond)])
			if tt.says == "" {
				r.expectNothing()
			}
			r.say(noise(0, 200*time.Millisecond))
			select {
			case got := <-r.events:
				if got.Event != "text" || !got.Submit {
					t.Errorf("%s: got %+v", tt.name, got)
				}
			case <-time.After(100 * time.Millisecond):
				t.Fatalf("%s: no text", tt.name)
			}
			r.expectNothing()
			texts := r.server.texts()
			if got := texts[len(texts)-1]; got < tt.want || got > tt.want+1500*time.Millisecond {
				t.Errorf("%s: the text is of %v, want about %v", tt.name, got, tt.want)
			}
		})
	}
}

// TestPace checks how long it is quiet before a text is handed over, for people who
// talk quickly or take their time.
func TestPace(t *testing.T) {
	const ms = time.Millisecond
	tests := []struct {
		name  string
		style wording.Style
		// pace is what it starts with, and later what it is changed to while listening.
		pace, later float64
		// ended is whether what was said sounds finished.
		ended bool
		want  time.Duration
	}{
		{"to the agent, as usual", wording.AsSaid, 0, 0, true, 2500 * ms},
		{"to the agent, quick", wording.AsSaid, 0.4, 0, true, 1000 * ms},
		{"to the agent, relaxed", wording.AsSaid, 2, 0, true, 5000 * ms},
		{"rewritten, as usual", wording.Tidy, 1, 0, true, 1000 * ms},
		{"rewritten, quick", wording.Tidy, 0.4, 0, true, 300 * ms},
		{"rewritten, relaxed", wording.Tidy, 2, 0, true, 3500 * ms},
		{"changed while listening", wording.AsSaid, 1, 2, true, 5000 * ms},
		{"unfinished, as usual", wording.AsSaid, 1, 0, false, 6000 * ms},
		{"unfinished, quick", wording.AsSaid, 0.4, 0, false, 2400 * ms},
		{"unfinished, relaxed", wording.Tidy, 2, 0, false, 12000 * ms},
	}
	for _, tt := range tests {
		synctest.Test(t, func(t *testing.T) {
			r := newRig(t, &fakeServer{ended: tt.ended})
			r.commands <- Command{Command: "start", Mode: HandsFree, Style: tt.style, Pace: tt.pace}
			r.expect(Event{Event: "state", State: Listening})
			if tt.later > 0 {
				r.commands <- Command{Command: "pace", Pace: tt.later}
			}
			r.say(noise(0, time.Second))
			r.say(talking(time.Second))
			for quiet := time.Duration(0); ; quiet += 100 * ms {
				if len(r.events) > 0 {
					if diff := (quiet - tt.want).Abs(); diff > 100*ms {
						t.Errorf("%s: a text after %v, want %v", tt.name, quiet, tt.want)
					}
					return
				}
				if quiet > 15*time.Second {
					t.Fatalf("%s: no text", tt.name)
				}
				r.say(noise(0, 100*ms))
			}
		})
	}
}

// TestCancelEcho turns leaving out what the computer plays on and off: an edit does not
// have it, a hold keeps what it started with, and in hands-free mode what is being said
// goes on when it changes.
func TestCancelEcho(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := newRig(t, &fakeServer{ended: true})
		microphone := r.mic
		start := func(mode Mode) {
			r.commands <- Command{Command: "start", Mode: mode, CancelEcho: true}
			r.expect(Event{Event: "state", State: Listening})
		}
		for mode, heard := range map[Mode]*fakeMic{Hold: r.echoless, Edit: microphone} {
			r.mic = heard
			start(mode)
			r.say(noise(0, time.Second))
			r.commands <- Command{Command: "echo"}
			r.say(noise(0, time.Second))
			r.commands <- Command{Command: "cancel"}
			r.expect(Event{Event: "state", State: Idle})
		}

		start(HandsFree)
		r.mic = r.echoless
		r.say(noise(0, time.Second))
		r.say(talking(2 * time.Second))
		r.commands <- Command{Command: "echo", CancelEcho: true} // no change
		r.commands <- Command{Command: "echo"}
		r.mic = microphone
		r.say(talking(2 * time.Second))
		r.commands <- Command{Command: "echo", CancelEcho: true}
		r.mic = r.echoless
		r.say(talking(2 * time.Second))
		r.say(noise(0, 3*time.Second))
		if got := r.server.texts(); len(got) != 1 || got[0] < 6*time.Second || got[0] > 8*time.Second {
			t.Errorf("recordings of %v, want one with all of it", got)
		}
	})
}

// TestHandsFreePatienceNoise checks that a cup does not hurry a text that waits,
// and does not hold it up for long either.
func TestHandsFreePatienceNoise(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := newRig(t, &fakeServer{ended: true})
		r.commands <- Command{Command: "start", Mode: HandsFree, Style: wording.AsSaid}
		r.expect(Event{Event: "state", State: Listening})
		r.say(noise(0, time.Second))
		r.say(talking(time.Second))
		r.server.mu.Lock()
		r.server.reading = make(chan string)
		r.server.mu.Unlock()
		r.say(noise(0, 800*time.Millisecond))
		r.say(noise(40, 300*time.Millisecond))
		for range 2 {
			r.server.reading <- ""
			r.say(noise(0, 400*time.Millisecond))
		}
		r.expectNothing()
		r.say(noise(0, 700*time.Millisecond))
		r.expect(Event{Event: "text", Text: "text 1 as-said", Submit: true})
		r.expectNothing()
	})
}

// TestHandsFreeCancel checks that a text that waits is dropped too.
func TestHandsFreeCancel(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := newRig(t, &fakeServer{ended: true, release: make(chan struct{})})
		r.afterTurn(300 * time.Millisecond)
		close(r.server.release)
		r.expectNothing()
		r.commands <- Command{Command: "cancel"}
		r.expect(Event{Event: "state", State: Idle})
		time.Sleep(2 * longestDoubt)
		r.expectNothing()
	})
}

// TestHandsFreeThinking checks that a pause in the middle of a turn, or one the
// server cannot judge, only ends the turn when it gets long.
func TestHandsFreeThinking(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		for _, server := range []*fakeServer{{ended: false}, {turnErr: errors.New("no model")}} {
			r := newRig(t, server)
			r.start(HandsFree)
			r.say(noise(0, time.Second))
			r.say(noise(40, time.Second))
			r.say(noise(0, 1500*time.Millisecond))
			r.say(noise(40, time.Second))
			r.expectNothing()
			r.say(noise(0, turn.DefaultTiming.GiveUp+100*time.Millisecond))
			r.expect(Event{Event: "text", Text: "text 1", Submit: true})
			if judged, texts := server.judged(), len(server.texts()); judged < 2 || texts != 1 {
				t.Errorf("judged %d times, %d texts", judged, texts)
			}
		}
	})
}

// TestHandsFreeSilence checks that nothing is sent while nobody talks.
func TestHandsFreeSilence(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := newRig(t, &fakeServer{ended: true})
		r.start(HandsFree)
		r.say(noise(0, 10*time.Second))
		r.commands <- Command{Command: "stop"}
		r.expect(Event{Event: "state", State: Idle})
		if len(r.server.texts()) != 0 {
			t.Error("silence was sent")
		}
	})
}

// TestCancel checks that cancelling drops the recording and the work in progress.
func TestCancel(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := newRig(t, &fakeServer{release: make(chan struct{})})
		r.start(Hold)
		r.say(noise(20, time.Second))
		r.commands <- Command{Command: "cancel"}
		r.expect(Event{Event: "state", State: Idle})

		r.start(Hold)
		r.say(noise(20, time.Second))
		r.commands <- Command{Command: "stop"}
		r.expect(Event{Event: "state", State: Working})
		r.say(noise(0, time.Second))
		r.commands <- Command{Command: "cancel"}
		r.expect(Event{Event: "state", State: Idle})
		r.expectNothing()

		close(r.server.release)
		r.start(Hold)
		r.say(noise(20, time.Second))
		r.commands <- Command{Command: "stop"}
		r.expect(Event{Event: "state", State: Working})
		r.say(noise(0, time.Second))
		r.expect(Event{Event: "text", Text: "text 1"})
	})
}

// TestFailures checks that a broken server or microphone is reported once, and
// that what was said before the microphone broke is kept.
func TestFailures(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := newRig(t, &fakeServer{err: errors.New("speech to text is not working right now")})
		r.start(Hold)
		r.say(noise(20, time.Second))
		r.commands <- Command{Command: "stop"}
		r.expect(Event{Event: "state", State: Working})
		r.expect(Event{Event: "error", Message: "speech to text is not working right now"})
		r.expect(Event{Event: "state", State: Idle})

		r = newRig(t, &fakeServer{})
		r.start(Hold)
		r.say(noise(20, time.Second))
		r.mic.fail <- errors.New("the microphone stopped")
		r.expect(Event{Event: "error", Message: "the microphone stopped"})
		r.expect(Event{Event: "state", State: Working})
		r.expect(Event{Event: "text", Text: "text 1"})
	})
}

// TestProtocol checks the lines that the extension reads and writes.
func TestProtocol(t *testing.T) {
	var out bytes.Buffer
	NewEmitter(&out).Emit(Event{Event: "text", Text: "a <b> & c", Submit: true})
	if want := `"submit":true`; !strings.Contains(out.String(), want) || strings.Count(out.String(), "\n") != 1 {
		t.Errorf("line = %q", out.String())
	}
	commands := make(chan Command, 2)
	err := ReadCommands(strings.NewReader("{\"command\":\"start\",\"mode\":\"hands-free\"}\n{\"command\":\"stop\"}\n"), commands)
	if first := <-commands; err != nil || first.Mode != HandsFree {
		t.Errorf("got %+v, %v", first, err)
	}
	if err := ReadCommands(strings.NewReader("hello\n"), make(chan Command, 1)); err == nil {
		t.Error("nonsense is not an error")
	}
}
