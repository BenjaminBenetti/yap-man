// Package draft works out the text of a recording while it is still going on,
// so that people see their words as they say them.
package draft

import (
	"strings"
	"time"

	"github.com/BenjaminBenetti/yap-man/internal/audio"
)

const (
	// every is how much new audio there has to be before asking again.
	every = 350 * time.Millisecond
	// least is the least audio to ask about: anything shorter gives odd words.
	least = 500 * time.Millisecond
	// longest is how much audio is read again each time. Past it, the text is
	// settled at the next pause, which keeps a long story as quick as a short one.
	longest = 12 * time.Second
	// pause is the quiet that text can be settled at without cutting a word.
	pause = 300 * time.Millisecond
	// afterFailure is how much audio to let pass when the server did not answer.
	afterFailure = 3 * time.Second
)

// Draft is the text so far of one recording. The recording is read again and
// again from the last settled place, because later words can change earlier ones.
//
//	recording:  |--- settled ---|--- read again ---|- new -|
//
// It is not safe for concurrent use.
type Draft struct {
	settled string
	from    int
	text    string
	asked   int
	open    *Request
}

// Request is a part of the recording to turn into text.
type Request struct {
	// PCM is only valid until the recording is changed.
	PCM     []byte
	end     int
	settles bool
}

// Covers reports whether the request holds the first length bytes of the recording.
func (r *Request) Covers(length int) bool {
	return r.end >= length
}

// Next returns what to ask about now, or nil if there is nothing new or the last
// request is still open. quiet is how long it has been quiet at the end.
func (d *Draft) Next(recording []byte, quiet time.Duration) *Request {
	fresh := len(recording) - d.asked
	switch {
	case d.open != nil,
		fresh < audio.Bytes(every),
		len(recording)-d.from < audio.Bytes(least),
		fresh <= audio.Bytes(quiet-pause): // nobody has talked since
		return nil
	}
	return d.request(recording, quiet >= pause && len(recording)-d.from >= audio.Bytes(longest))
}

// Last returns what to ask about once the recording is over. The answer to an
// open request no longer counts.
func (d *Draft) Last(recording []byte) *Request {
	return d.request(recording, false)
}

// request opens a request for everything that is not settled.
func (d *Draft) request(recording []byte, settles bool) *Request {
	d.asked = len(recording)
	d.open = &Request{PCM: recording[min(d.from, len(recording)):], end: len(recording), settles: settles}
	return d.open
}

// Answer takes in the text for a request, and reports whether it still counts.
func (d *Draft) Answer(to *Request, text string) bool {
	if to != d.open {
		return false
	}
	d.open = nil
	d.text = strings.TrimSpace(text)
	if to.settles {
		d.settled = join(d.settled, d.text)
		d.text = ""
		d.from = to.end
	}
	return true
}

// Fail notes that a request got no answer.
func (d *Draft) Fail(to *Request) {
	if to != d.open {
		return
	}
	d.open = nil
	d.asked += audio.Bytes(afterFailure)
}

// Text returns the text so far.
func (d *Draft) Text() string {
	return join(d.settled, d.text)
}

// join puts a space between two texts, if there are two.
func join(a, b string) string {
	return strings.TrimSpace(a + " " + b)
}
