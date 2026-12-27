package draft

import (
	"testing"
	"time"

	"github.com/BenjaminBenetti/yap-man/internal/audio"
)

// sound returns silence of a length: a draft does not listen to it.
func sound(d time.Duration) []byte { return make([]byte, audio.Bytes(d)) }

// TestDraft follows a short recording.
func TestDraft(t *testing.T) {
	var d Draft
	if d.Next(sound(400*time.Millisecond), 0) != nil {
		t.Error("asked about too little audio")
	}
	first := d.Next(sound(600*time.Millisecond), 0)
	if first == nil || audio.Duration(first.PCM) != 600*time.Millisecond {
		t.Fatalf("first request: %v", first)
	}
	if d.Next(sound(2*time.Second), 0) != nil {
		t.Error("asked twice at the same time")
	}
	d.Answer(first, " So I ")
	if d.Text() != "So I" {
		t.Errorf("text = %q", d.Text())
	}
	if d.Next(sound(800*time.Millisecond), 0) != nil {
		t.Error("asked again too soon")
	}
	second := d.Next(sound(time.Second), 0)
	last := d.Last(sound(1200 * time.Millisecond))
	if d.Answer(second, "So I think") {
		t.Error("an answer counted after the last request")
	}
	if !d.Answer(last, "So I think so.") || d.Text() != "So I think so." {
		t.Errorf("text = %q", d.Text())
	}
}

// TestQuiet checks that nothing is asked while nobody talks.
func TestQuiet(t *testing.T) {
	var d Draft
	d.Answer(d.Next(sound(2*time.Second), 100*time.Millisecond), "one")
	if d.Next(sound(2500*time.Millisecond), 600*time.Millisecond) == nil {
		t.Error("did not ask about the end of the last word")
	}
	d.Answer(d.open, "one two")
	if d.Next(sound(4*time.Second), 2100*time.Millisecond) != nil {
		t.Error("asked about silence")
	}
}

// TestLongRecording checks that the start of a long recording is settled at a
// pause, and not asked about again.
func TestLongRecording(t *testing.T) {
	var d Draft
	d.Answer(d.Next(sound(15*time.Second), 0), "a long story")
	if d.from != 0 {
		t.Error("settled in the middle of a word")
	}
	d.Answer(d.Next(sound(16*time.Second), 400*time.Millisecond), "A long story.")
	next := d.Next(sound(18*time.Second), 0)
	if got := audio.Duration(next.PCM); got != 2*time.Second {
		t.Errorf("asked about %v", got)
	}
	d.Answer(next, "And more")
	if d.Text() != "A long story. And more" {
		t.Errorf("text = %q", d.Text())
	}
}

// TestFail checks that a server that does not answer is left alone for a while.
func TestFail(t *testing.T) {
	var d Draft
	d.Fail(d.Next(sound(time.Second), 0))
	if d.Next(sound(3*time.Second), 0) != nil {
		t.Error("asked again too soon")
	}
	if d.Next(sound(5*time.Second), 0) == nil {
		t.Error("never asked again")
	}
}
