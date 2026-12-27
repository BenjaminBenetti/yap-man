package speech

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/BenjaminBenetti/yap-man/internal/audio"
)

// counter says how many recordings it got so far, and fails at one of them.
type counter struct {
	count, failsAt int
	longest        time.Duration
}

// Transcribe returns the number of the recording, and nothing for the second.
func (c *counter) Transcribe(_ context.Context, wav []byte) (string, error) {
	pcm, err := audio.FromWAV(wav)
	c.count++
	c.longest = max(c.longest, audio.Duration(pcm))
	switch c.count {
	case c.failsAt:
		return "", errors.New("broken")
	case 2:
		return "", err
	}
	return fmt.Sprintf("part %d", c.count), err
}

// TestParts puts a long recording together from short ones.
func TestParts(t *testing.T) {
	long := audio.WAV(make([]byte, 80*audio.BytesPerSecond))
	model := &counter{}
	text, err := InParts(model, 30*time.Second).Transcribe(t.Context(), long)
	if err != nil || text != "part 1 part 3 part 4" || model.longest > 30*time.Second {
		t.Errorf("got %q, %v, with up to %v at once", text, err, model.longest)
	}
	if _, err := InParts(&counter{failsAt: 3}, 30*time.Second).Transcribe(t.Context(), long); err == nil {
		t.Error("no error when a part fails")
	}
	if _, err := InParts(model, 30*time.Second).Transcribe(t.Context(), []byte("RIFF")); err == nil {
		t.Error("no error for something that is no recording")
	}
}
