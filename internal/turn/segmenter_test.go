package turn

import (
	"encoding/binary"
	"math"
	"math/rand/v2"
	"slices"
	"testing"
	"time"

	"github.com/BenjaminBenetti/yap-man/internal/audio"
)

const frame = 20 * time.Millisecond

// sound returns noise of a given RMS level.
func sound(level float64, d time.Duration) []byte {
	random := rand.New(rand.NewPCG(1, 2))
	pcm := make([]byte, 0, audio.Bytes(d))
	for range audio.Bytes(d) / 2 {
		sample := max(min(random.NormFloat64()*level, 1), -1) * math.MaxInt16
		pcm = binary.LittleEndian.AppendUint16(pcm, uint16(int16(sample)))
	}
	return pcm
}

// feed passes pcm on in frames and returns the events other than Nothing.
func feed(s *Segmenter, pcm []byte) []Event {
	var events []Event
	for piece := range slices.Chunk(pcm, audio.Bytes(frame)) {
		if event := s.Feed(audio.Plain(piece)); event != Nothing {
			events = append(events, event)
		}
	}
	return events
}

// expect fails the test if the events differ.
func expect(t *testing.T, step string, got []Event, want ...Event) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("%s: events %v, want %v", step, got, want)
	}
}

// TestTurn follows one turn with a pause for thought in it, in a quiet and in a
// noisy room.
func TestTurn(t *testing.T) {
	for _, room := range []float64{0.0005, 0.01} {
		s := NewSegmenter(DefaultTiming)
		expect(t, "background", feed(s, sound(room, 3*time.Second)))
		expect(t, "talking", feed(s, sound(0.15, time.Second)), Started)
		expect(t, "a breath", feed(s, sound(room, 300*time.Millisecond)))
		expect(t, "talking on", feed(s, sound(0.15, time.Second)))
		expect(t, "thinking", feed(s, sound(room, 1300*time.Millisecond)), Paused, Paused)
		expect(t, "talking again", feed(s, sound(0.15, time.Second)))
		expect(t, "pausing", feed(s, sound(room, 700*time.Millisecond)), Paused)

		got := audio.Duration(s.Finish())
		if want := 5300*time.Millisecond + DefaultTiming.Preroll; got < want-200*time.Millisecond || got > want+200*time.Millisecond {
			t.Errorf("in a room at %v the turn lasts %v, want about %v", room, got, want)
		}
		expect(t, "after the turn", feed(s, sound(room, time.Second)))
	}
}

// TestEndsWithoutHelp checks that long quiet ends a turn even if nobody asks.
func TestEndsWithoutHelp(t *testing.T) {
	s := NewSegmenter(DefaultTiming)
	feed(s, append(sound(0.0005, time.Second), sound(0.1, time.Second)...))
	events := feed(s, sound(0.0005, DefaultTiming.GiveUp))
	want := append(slices.Repeat([]Event{Paused}, int(DefaultTiming.GiveUp/DefaultTiming.Pause)-1), Ended)
	expect(t, "long quiet", events, want...)
}

// TestPaced checks that a slower pace moves the end of a turn, and a faster one
// also has it wonder earlier.
func TestPaced(t *testing.T) {
	const ms = time.Millisecond
	tests := []struct {
		pace          float64
		pause, giveUp time.Duration
	}{
		{1, DefaultTiming.Pause, DefaultTiming.GiveUp},
		{2, 600 * ms, 12 * time.Second},
		{0.75, 450 * ms, 4500 * ms},
		{0.4, shortestPause, 2400 * ms},
	}
	for _, tt := range tests {
		got := DefaultTiming.Paced(tt.pace)
		want := DefaultTiming
		want.Pause, want.GiveUp = tt.pause, tt.giveUp
		if got != want {
			t.Errorf("Paced(%v) = %+v, want %+v", tt.pace, got, want)
		}
	}
}

// TestLongestTurn checks that a turn cannot grow without bound.
func TestLongestTurn(t *testing.T) {
	timing := DefaultTiming
	timing.Longest = 2 * time.Second
	s := NewSegmenter(timing)
	if events := feed(s, append(sound(0.0005, time.Second), sound(0.1, 2*time.Second)...)); events[len(events)-1] != Ended {
		t.Errorf("events = %v", events)
	}
}

// TestClicksAreNotSpeech checks that short knocks do not start a turn.
func TestClicksAreNotSpeech(t *testing.T) {
	s := NewSegmenter(DefaultTiming)
	for range 20 {
		expect(t, "click", feed(s, append(sound(0.3, 40*time.Millisecond), sound(0.0005, 200*time.Millisecond)...)))
	}
}

// TestNoiseThatStarts checks that a fan that comes on is soon taken for
// background, and that talking over it still works.
func TestNoiseThatStarts(t *testing.T) {
	s := NewSegmenter(DefaultTiming)
	feed(s, sound(0.0005, 3*time.Second))
	events := feed(s, sound(0.02, DefaultTiming.GiveUp+4*time.Second))
	if len(events) == 0 || events[len(events)-1] != Ended {
		t.Fatalf("fan: events = %v", events)
	}
	s.Finish()
	expect(t, "fan goes on", feed(s, sound(0.02, 5*time.Second)))
	expect(t, "talking over it", feed(s, sound(0.2, time.Second)), Started)
}

// TestSilentStart checks that the digital silence some microphones begin with
// is not taken for a very quiet room.
func TestSilentStart(t *testing.T) {
	s := NewSegmenter(DefaultTiming)
	expect(t, "start", feed(s, append(make([]byte, audio.Bytes(time.Second)), sound(0.01, 4*time.Second)...)))
}

// TestThinkingPause checks that five seconds of thinking do not split a turn,
// and that a turn does end when nothing follows.
func TestThinkingPause(t *testing.T) {
	segmenter := NewSegmenter(DefaultTiming)
	feed := func(pcm []byte) (ended bool) {
		step := audio.Bytes(20 * time.Millisecond)
		for at := 0; at < len(pcm); at += step {
			if segmenter.Feed(audio.Plain(pcm[at:at+step])) == Ended {
				return true
			}
		}
		return false
	}
	feed(sound(0.002, time.Second))
	for _, part := range [][]byte{sound(0.1, 2*time.Second), sound(0.002, 5*time.Second), sound(0.1, 2*time.Second), sound(0.002, 5*time.Second)} {
		if feed(part) {
			t.Fatal("the turn ended during a pause to think")
		}
	}
	if !feed(sound(0.002, 2*time.Second)) {
		t.Error("the turn never ended")
	}
}

// TestCleaned checks a microphone that a video was taken out of: the voice alone tells
// whether someone talks, and what is kept is the sound.
func TestCleaned(t *testing.T) {
	s := NewSegmenter(DefaultTiming)
	clean := func(voice, rest float64, d time.Duration) []Event {
		var events []Event
		voices := slices.Collect(slices.Chunk(sound(voice, d), audio.Bytes(frame)))
		for i, piece := range slices.Collect(slices.Chunk(sound(rest, d), audio.Bytes(frame))) {
			if event := s.Feed(audio.Piece{Sound: piece, Voice: voices[i], IsCleaned: true}); event != Nothing {
				events = append(events, event)
			}
		}
		return events
	}
	const room = 0.01
	expect(t, "the room", feed(s, sound(room, 3*time.Second)))
	expect(t, "a video", clean(0.0005, 0.1, 5*time.Second))
	expect(t, "the room after it", feed(s, sound(room, 3*time.Second)))
	expect(t, "a video again", clean(0.0005, 0.1, 3*time.Second))
	expect(t, "talking", clean(0.1, 0.15, time.Second), Started)
	expect(t, "pausing", clean(0.0005, 0.1, 700*time.Millisecond), Paused)
	turn := s.Finish()
	if got, want := audio.Duration(turn), 1700*time.Millisecond+2*DefaultTiming.Preroll-DefaultTiming.Onset; (got - want).Abs() > 100*time.Millisecond {
		t.Errorf("the turn is %v, want %v", got, want)
	}
	if level := audio.Loudness(turn[:audio.Bytes(frame)]); level < 0.05 {
		t.Errorf("the turn has the voice at %v, and not the sound", level)
	}
}
