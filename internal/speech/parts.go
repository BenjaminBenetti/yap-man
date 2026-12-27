package speech

import (
	"context"
	"strings"
	"time"

	"github.com/BenjaminBenetti/yap-man/internal/audio"
)

// recognizer returns the text spoken in a WAV recording.
type recognizer interface {
	Transcribe(ctx context.Context, wav []byte) (string, error)
}

// Parts recognizes long recordings with a model that takes only short ones.
type Parts struct {
	next    recognizer
	longest time.Duration
}

// InParts returns a transcriber that gives next no more than longest at a time.
func InParts(next recognizer, longest time.Duration) *Parts {
	return &Parts{next: next, longest: longest}
}

// Transcribe returns the text spoken in a WAV recording, which is cut at quiet
// moments if it is too long.
func (p *Parts) Transcribe(ctx context.Context, wav []byte) (string, error) {
	pcm, err := audio.FromWAV(wav)
	if err != nil {
		return "", err
	}
	var texts []string
	for _, part := range audio.Split(pcm, p.longest) {
		text, err := p.next.Transcribe(ctx, audio.WAV(part))
		if err != nil {
			return "", err
		}
		if text != "" {
			texts = append(texts, text)
		}
	}
	return strings.Join(texts, " "), nil
}
