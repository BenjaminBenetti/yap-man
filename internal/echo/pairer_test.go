package echo

import (
	"encoding/binary"
	"testing"
	"time"

	"github.com/BenjaminBenetti/yap-man/internal/audio"
)

// clock is a device whose samples say when they were made, in ms.
type clock struct {
	// speed is 1 for a perfect clock.
	speed float64
	// starts and ends are when it has sound, in ms; it never ends if that is 0.
	starts, ends int
	made         float64
}

// tick returns what the device has recorded in this ms.
func (c *clock) tick(now int) []byte {
	if now < c.starts || c.ends > 0 && now >= c.ends {
		return nil
	}
	c.made += c.speed * audio.SampleRate / 1000
	count := int(c.made)
	c.made -= float64(count)
	var pcm []byte
	for range count {
		pcm = binary.LittleEndian.AppendUint16(pcm, uint16(now%30000+1)) //nolint:gosec // it fits
	}
	return pcm
}

// when returns when the first sample of a piece was made; 0 for silence.
func when(pcm []byte) int {
	return int(binary.LittleEndian.Uint16(pcm))
}

// TestPairer checks that what was played is never older than what was heard with it, and
// not much newer, whatever the clocks do. Anything older cannot be found in it.
func TestPairer(t *testing.T) {
	for name, tt := range map[string]struct {
		heard, played clock
		// settles is when to start checking, in ms.
		settles int
	}{
		"the same clock":         {clock{speed: 1}, clock{speed: 1}, 100},
		"a fast speaker":         {clock{speed: 1}, clock{speed: 1.001}, 100},
		"a fast microphone":      {clock{speed: 1.001}, clock{speed: 1}, 100},
		"the microphone is late": {clock{speed: 1, starts: 900}, clock{speed: 1}, 1000},
		"the speaker is late":    {clock{speed: 1}, clock{speed: 1, starts: 900}, 1100},
	} {
		t.Run(name, func(t *testing.T) {
			pairs := pairer{}
			var heardWaiting, playedWaiting []byte
			hops := 0
			for now := range 290_000 {
				heardWaiting = append(heardWaiting, tt.heard.tick(now)...)
				playedWaiting = append(playedWaiting, tt.played.tick(now)...)
				// They come in at different moments.
				if now%20 == 3 && len(heardWaiting) > 0 {
					pairs.hear(heardWaiting)
					heardWaiting = nil
				}
				if now%20 == 14 {
					pairs.play(playedWaiting)
					playedWaiting = nil
				}
				for {
					heard, played, ok := pairs.next()
					if !ok {
						break
					}
					hops++
					if now < tt.settles || when(played) == 0 {
						continue
					}
					ahead := (when(played) - when(heard) + 30000) % 30000
					if ahead < 5 || ahead > 220 {
						t.Fatalf("after %d ms, a hop of %d is with one of %d", now, when(heard), when(played))
					}
					if late := (now + 1 - when(heard) + 30000) % 30000; late > 230 {
						t.Fatalf("after %d ms, the microphone is %d ms late", now, late)
					}
				}
			}
			if got := time.Duration(hops) * 16 * time.Millisecond; got < 288*time.Second {
				t.Errorf("only %v came out", got)
			}
		})
	}
}

// TestPairerAlone checks that the microphone goes on while no speakers are there.
func TestPairerAlone(t *testing.T) {
	pairs := pairer{}
	pairs.hear(make([]byte, audio.Bytes(time.Second)))
	hops := 0
	for {
		_, played, ok := pairs.next()
		if !ok {
			break
		}
		if audio.Loudness(played) != 0 {
			t.Fatal("something was played")
		}
		hops++
	}
	if hops < 50 {
		t.Errorf("only %d hops of a second", hops)
	}
}
