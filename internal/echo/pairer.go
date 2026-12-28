package echo

import (
	"time"

	"github.com/BenjaminBenetti/yap-man/internal/audio"
)

// hop is how much audio is cleaned at a time, in bytes: 256 samples, 16 ms.
const hop = 512

const (
	// lead is how much newer what was played is than what was heard with it. It must not
	// be older, as the models look for a sound in what was played before.
	lead = 40 * time.Millisecond
	// head is how much later the microphone is dealt with: lead, and a bit more as the
	// two come in pieces of their own.
	head = 64 * time.Millisecond
	// patience is how much longer to wait for what the computer plays.
	patience = 100 * time.Millisecond
	// checkEvery is how many hops there are between checks of the clocks: 2 s.
	checkEvery = 125
)

// silence is a hop in which the computer plays nothing.
var silence = make([]byte, hop)

// pairer puts what the computer played beside what the microphone heard. Each comes
// in at its own pace, as they are two devices with their own clocks.
//
//	heard   ├──── hop ────┼──── hop ────┼──── head ────┤ now
//	         ╲             ╲             ╲
//	played    ├──── hop ────┼──── hop ────┼────────────┤ now
//	        lead
type pairer struct {
	heard, played []byte
	isHearing     bool
	// skip is how much of what is played next is left out, for the lead.
	skip int
	// left is the least of played that a hop has left over since the last check.
	left  int
	count int
}

// hear adds what the microphone heard.
func (p *pairer) hear(pcm []byte) {
	if !p.isHearing {
		// What was played before that goes with nothing.
		p.isHearing = true
		p.played = nil
		p.skip = audio.Bytes(lead)
	}
	p.heard = append(p.heard, pcm...)
}

// play adds what the computer played.
func (p *pairer) play(pcm []byte) {
	skipped := min(p.skip, len(pcm))
	p.skip -= skipped
	p.played = append(p.played, pcm[skipped:]...)
}

// next returns the next hop of both, once there is enough of them.
func (p *pairer) next() (heard, played []byte, ok bool) {
	waiting := len(p.heard) - hop - audio.Bytes(head)
	switch {
	case waiting < 0:
		return nil, nil, false
	case len(p.played) >= hop:
		played, p.played = p.played[:hop], p.played[hop:]
	case waiting < audio.Bytes(patience):
		return nil, nil, false
	default:
		played = silence
	}
	heard, p.heard = p.heard[:hop], p.heard[hop:]
	p.keepUp()
	return heard, played, true
}

// keepUp drops some of played if there is always some left over: its clock is faster,
// and it would end up older than what the microphone heard.
func (p *pairer) keepUp() {
	if p.count == 0 {
		p.left = len(p.played)
	}
	p.left = min(p.left, len(p.played))
	p.count++
	if p.count < checkEvery {
		return
	}
	if p.left >= 2*hop {
		p.played = p.played[p.left&^1:]
	}
	p.count = 0
}
