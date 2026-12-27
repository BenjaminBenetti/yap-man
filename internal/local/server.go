package local

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"sync/atomic"
	"time"

	"github.com/BenjaminBenetti/yap-man/internal/audio"
	"github.com/BenjaminBenetti/yap-man/internal/chat"
	"github.com/BenjaminBenetti/yap-man/internal/cleanup"
	"github.com/BenjaminBenetti/yap-man/internal/dictation"
	"github.com/BenjaminBenetti/yap-man/internal/edit"
	"github.com/BenjaminBenetti/yap-man/internal/openai"
	"github.com/BenjaminBenetti/yap-man/internal/speech"
	"github.com/BenjaminBenetti/yap-man/internal/wording"
)

const (
	// DefaultIdle is how long the models stay in memory after they were used.
	DefaultIdle = 15 * time.Minute
	// longestPart is the longest recording that the speech model gets at once. It
	// takes 35 seconds.
	longestPart = 30 * time.Second
	// address stands for whichever program the request goes to, and anyModel for
	// the only one that it has.
	address  = "http://local/v1"
	anyModel = "local"
)

// Server does on this computer what a yap-server does elsewhere.
type Server struct {
	speech    *onDemand
	cleanup   *onDemand
	turns     *turns
	dictation *dictation.Service
	editor    *edit.Editor
	// style is the last one that was asked for, to get the cleanup ready for it.
	style atomic.Value
}

// NewServer returns a Server that uses the downloads in home, and runs them on a
// device. They leave the memory after idle without use.
func NewServer(home Home, device string, idle time.Duration, log *slog.Logger) *Server {
	s := &Server{turns: newTurns(home.path(turnModel), idle)}
	s.style.Store(wording.Tidy)
	start := func(args []string, warm func(context.Context, *openai.Client) error) (program, error) {
		return startLlama(home.llama(), args, home.waysToRun(context.Background(), device), warm)
	}
	s.speech = newOnDemand(func() (program, error) {
		return start(speechArgs(home), warmSpeech)
	}, idle)
	s.cleanup = newOnDemand(func() (program, error) {
		// It puts as much of itself on the graphics card as there is room for. To see
		// that, the other one has to be there.
		s.speech.settle()
		return start(cleanupArgs(home), s.warmCleanup)
	}, idle)
	s.dictation = dictation.NewService(transcriber(clientFor(s.speech)), cleaner(clientFor(s.cleanup)), log)
	s.editor = edit.NewEditor(writer(clientFor(s.cleanup)))
	return s
}

// speechArgs is how llama.cpp is run to recognize speech.
func speechArgs(home Home) []string {
	return []string{
		"--model", home.path(home.lineup.speech), "--mmproj", home.path(home.lineup.ears),
		"--temp", "0", "--cache-ram", "0",
	}
}

// cleanupArgs is how llama.cpp is run to clean up text. Most of the words come
// out as they went in, so it is made to guess that they do, several at a time,
// which takes less than half of the time.
func cleanupArgs(home Home) []string {
	return []string{
		"--model", home.path(home.lineup.cleanup), "--ctx-size", strconv.Itoa(home.lineup.context),
		"--reasoning", "off", "--cache-ram", "0",
		"--spec-type", "ngram-simple", "--spec-ngram-simple-size-n", "3", "--spec-ngram-simple-size-m", "12",
	}
}

// clientFor returns a client for a program that is started when it is needed.
func clientFor(from *onDemand) *openai.Client {
	return openai.NewClient(address, "", &http.Client{Transport: from})
}

// transcriber returns what recognizes speech.
func transcriber(api *openai.Client) dictation.Transcriber {
	return speech.InParts(speech.NewTranscriber(api, anyModel, ""), longestPart)
}

// writer returns the language model.
func writer(api *openai.Client) *chat.Model {
	return chat.NewModel(api, anyModel, "")
}

// cleaner returns what cleans up text.
func cleaner(api *openai.Client) *cleanup.Cleaner {
	return cleanup.NewCleaner(writer(api))
}

// warmSpeech has the model hear a second of silence, because the first time
// takes longer.
func warmSpeech(ctx context.Context, api *openai.Client) error {
	_, err := transcriber(api).Transcribe(ctx, audio.WAV(make([]byte, audio.BytesPerSecond)))
	return err
}

// warmCleanup has the model read its instructions, which it then remembers.
func (s *Server) warmCleanup(ctx context.Context, api *openai.Client) error {
	_, err := cleaner(api).Clean(ctx, "Okay.", s.style.Load().(wording.Style))
	if errors.Is(err, cleanup.ErrUnusable) {
		return nil
	}
	return err
}

// Prepare gets the models ready that a recording in this style needs, while the
// user is still talking.
func (s *Server) Prepare(style wording.Style) {
	s.speech.Wake()
	if style, err := wording.Parse(string(style)); err == nil && style != wording.AsSaid {
		s.style.Store(style)
		s.cleanup.Wake()
	}
}

// PrepareEdit gets the models ready to change a text, while the user is still
// saying how.
func (s *Server) PrepareEdit() {
	s.speech.Wake()
	s.cleanup.Wake()
}

// Edit returns text with a change made that someone said.
func (s *Server) Edit(ctx context.Context, text, change string) (string, error) {
	edited, err := s.editor.Edit(ctx, text, change)
	return edited, plain(err)
}

// Dictate returns the text spoken in pcm, in the given style.
func (s *Server) Dictate(ctx context.Context, pcm []byte, style wording.Style) (string, error) {
	style, err := wording.Parse(string(style))
	if err != nil {
		return "", err
	}
	result, err := s.dictation.Dictate(ctx, audio.WAV(pcm), style)
	return result.Text, plain(err)
}

// Draft returns the text spoken in pcm as recognized.
func (s *Server) Draft(ctx context.Context, pcm []byte) (string, error) {
	text, err := s.dictation.Draft(ctx, audio.WAV(pcm))
	return text, plain(err)
}

// TurnEnded reports whether the speaker in pcm is done talking.
func (s *Server) TurnEnded(_ context.Context, pcm []byte) (bool, error) {
	return s.turns.Ended(pcm)
}

// Check starts everything and returns nil if it works.
func (s *Server) Check(ctx context.Context) error {
	quiet := audio.WAV(make([]byte, audio.BytesPerSecond))
	if _, err := transcriber(clientFor(s.speech)).Transcribe(ctx, quiet); err != nil {
		return plain(err)
	}
	if _, err := cleaner(clientFor(s.cleanup)).Clean(ctx, "Okay.", wording.Tidy); err != nil && !errors.Is(err, cleanup.ErrUnusable) {
		return plain(err)
	}
	_, err := s.TurnEnded(ctx, quiet)
	return err
}

// Rest gives back the memory now, except for what is being used.
func (s *Server) Rest() {
	s.speech.Rest()
	s.cleanup.Rest()
}

// IsLoaded reports whether any of the models takes up memory.
func (s *Server) IsLoaded() bool {
	return s.speech.IsRunning() || s.cleanup.IsRunning()
}

// Close stops the models.
func (s *Server) Close() {
	s.speech.Close()
	s.cleanup.Close()
}

// plain leaves out of an error which request it was about: the address in there
// means nothing to anyone.
func plain(err error) error {
	var failed *url.Error
	if errors.As(err, &failed) {
		return failed.Err
	}
	return err
}
