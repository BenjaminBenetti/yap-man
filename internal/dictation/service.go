// Package dictation turns a recording into text that is ready to paste.
package dictation

import (
	"context"
	"log/slog"
	"time"
)

// Transcriber returns the text spoken in a WAV recording.
type Transcriber interface {
	Transcribe(ctx context.Context, wav []byte) (string, error)
}

// Cleaner tidies dictated text.
type Cleaner interface {
	Clean(ctx context.Context, text string) (string, error)
}

// Result is a finished dictation.
type Result struct {
	// Text is what to paste.
	Text string `json:"text"`
	// Raw is the text as it was recognized.
	Raw string `json:"raw"`
	// Cleaned reports whether Text was tidied. It is false when that was not
	// asked for, and when it failed.
	Cleaned bool `json:"cleaned"`
}

// Service runs dictations. Audio and text are never logged or stored.
type Service struct {
	transcriber Transcriber
	cleaner     Cleaner
	log         *slog.Logger
}

// NewService returns a Service. A nil cleaner means text is never tidied.
func NewService(transcriber Transcriber, cleaner Cleaner, log *slog.Logger) *Service {
	return &Service{transcriber: transcriber, cleaner: cleaner, log: log}
}

// Draft returns the text of a recording that may still be going on. There are
// several a second, so they are neither tidied nor logged.
func (s *Service) Draft(ctx context.Context, wav []byte) (string, error) {
	return s.transcriber.Transcribe(ctx, wav)
}

// Dictate transcribes a WAV recording and, if clean is set, tidies the text. If
// tidying fails the text is returned as it was recognized: the words matter more.
func (s *Service) Dictate(ctx context.Context, wav []byte, clean bool) (Result, error) {
	started := time.Now()
	raw, err := s.transcriber.Transcribe(ctx, wav)
	if err != nil {
		return Result{}, err
	}
	heard := time.Since(started)
	result := Result{Text: raw, Raw: raw}
	if clean && s.cleaner != nil && raw != "" {
		cleaned, err := s.cleaner.Clean(ctx, raw)
		if err != nil {
			s.log.Warn("using the text as recognized", "error", err)
		} else {
			result.Text, result.Cleaned = cleaned, true
		}
	}
	s.log.Info("dictation done", "speech", heard, "total", time.Since(started), "cleaned", result.Cleaned)
	return result, nil
}
