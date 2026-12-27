package turn

import (
	"testing"
	"time"

	"github.com/BenjaminBenetti/yap-man/internal/audio"
)

// TestEnding checks how much is recorded after the key is let go.
func TestEnding(t *testing.T) {
	const ms = time.Millisecond
	join := func(parts ...[]byte) []byte {
		var all []byte
		for _, part := range parts {
			all = append(all, part...)
		}
		return all
	}
	tests := []struct {
		name          string
		before, after []byte
		want          time.Duration
	}{
		{"done talking", join(sound(0.1, time.Second), sound(0.001, 500*ms)), sound(0.001, 3*time.Second), 250 * ms},
		{"in the last word", sound(0.1, time.Second), join(sound(0.1, 400*ms), sound(0.001, 3*time.Second)), 650 * ms},
		{"sound arrives late", join(sound(0.1, time.Second), sound(0.001, 100*ms)), join(sound(0.1, 600*ms), sound(0.001, 3*time.Second)), 850 * ms},
		{"noisy room", join(sound(0.02, time.Second), sound(0.2, time.Second)), join(sound(0.2, 200*ms), sound(0.02, 3*time.Second)), 450 * ms},
		{"someone else goes on", sound(0.1, time.Second), sound(0.1, 5*time.Second), LongestEnding},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var ending Ending
			step := audio.Bytes(20 * ms)
			for at := 0; at < len(tt.before); at += step {
				if ending.Feed(tt.before[at : at+step]) {
					t.Fatal("done while the key is down")
				}
			}
			ending.KeyUp()
			for at := 0; at < len(tt.after); at += step {
				if ending.Feed(tt.after[at : at+step]) {
					if got := audio.Duration(tt.after[:at+step]); got < tt.want || got > tt.want+20*ms {
						t.Errorf("done after %v, want %v", got, tt.want)
					}
					return
				}
			}
			t.Error("never done")
		})
	}
}

func TestHeardVoice(t *testing.T) {
	const ms = time.Millisecond
	tests := []struct {
		name  string
		level float64
		loud  time.Duration
		want  bool
	}{
		{"a short word", 0.05, 160 * ms, true},
		{"a soft word", 0.01, 160 * ms, true},
		{"the click of the key", 0.3, 40 * ms, false},
		{"a quiet room", 0.003, 2 * time.Second, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var ending Ending
			step := audio.Bytes(20 * ms)
			for _, part := range [][]byte{sound(0.001, 300*ms), sound(tt.level, tt.loud), sound(0.001, 300*ms)} {
				for at := 0; at < len(part); at += step {
					ending.Feed(part[at : at+step])
				}
			}
			if got := ending.HeardVoice(); got != tt.want {
				t.Errorf("HeardVoice() = %v, want %v", got, tt.want)
			}
		})
	}
}
