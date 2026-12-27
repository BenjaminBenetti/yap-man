// Package server is the HTTP API that the desktop app talks to.
package server

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"math"
	"net/http"
	"strconv"
	"time"

	"github.com/BenjaminBenetti/yap-man/internal/access"
	"github.com/BenjaminBenetti/yap-man/internal/dictation"
	"github.com/BenjaminBenetti/yap-man/internal/speech"
	"github.com/BenjaminBenetti/yap-man/internal/wording"
)

// Dictator turns a WAV recording into text.
type Dictator interface {
	Dictate(ctx context.Context, wav []byte, style wording.Style) (dictation.Result, error)
	Draft(ctx context.Context, wav []byte) (string, error)
}

// TurnJudge tells whether the speaker in a WAV recording is done talking. It
// returns speech.ErrNoTurnModel if it has no way to tell.
type TurnJudge interface {
	TurnEnded(ctx context.Context, wav []byte) (bool, error)
}

// Editor changes a text the way someone says.
type Editor interface {
	Edit(ctx context.Context, text, change string) (string, error)
}

// maxEditBytes is how long a text to change can be, with the change.
const maxEditBytes = 128 << 10

// Gate decides whether a request is answered: nil if it is.
type Gate interface {
	Check(r *http.Request) *access.Refusal
}

// NewHandler returns the API. gate checks everything but /health, and a
// recording can have up to maxAudioBytes:
//
//	GET  /health         200 while the server runs; needs no key
//	GET  /v1/status      200 for who has the right key
//	POST /v1/dictations  a WAV file in, a dictation.Result out;
//	                     ?style= is a wording.Style, or tidy if left out
//	POST /v1/drafts      a WAV file in, {"text": string} out: the words so far
//	                     of someone who is still talking
//	POST /v1/turns       a WAV file in, {"ended": bool} out: whether the
//	                     speaker is done; 501 if there is no model for it
//	POST /v1/edits       {"text": string, "change": string} in, {"text": string}
//	                     out: the text with the change made, which is as it was
//	                     said; 501 if editor is nil
func NewHandler(dictator Dictator, judge TurnJudge, editor Editor, gate Gate, maxAudioBytes int64, log *slog.Logger) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", ok)
	mux.Handle("GET /v1/status", guard(gate, ok))
	mux.Handle("POST /v1/dictations", guard(gate, dictate(dictator, maxAudioBytes, log)))
	mux.Handle("POST /v1/drafts", guard(gate, draft(dictator, maxAudioBytes, log)))
	mux.Handle("POST /v1/turns", guard(gate, judgeTurn(judge, maxAudioBytes, log)))
	mux.Handle("POST /v1/edits", guard(gate, change(editor, log)))
	return mux
}

// ok answers that all is well.
func ok(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// guard lets a request through only if gate does.
func guard(gate Gate, next http.HandlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		refusal := gate.Check(r)
		if refusal == nil {
			next(w, r)
			return
		}
		if refusal.RetryAfter > 0 {
			w.Header().Set("Retry-After", strconv.Itoa(int(math.Ceil(refusal.RetryAfter.Seconds()))))
		}
		writeError(w, refusal.Status, refusal.Message)
	})
}

// dictate handles one recording.
func dictate(dictator Dictator, maxBytes int64, log *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		style, err := wording.Parse(r.URL.Query().Get("style"))
		if err != nil {
			writeError(w, http.StatusBadRequest, "the server does not know this way of cleaning up; it may need an update")
			return
		}
		wav, ok := readWAV(w, r, maxBytes)
		if !ok {
			return
		}
		result, err := dictator.Dictate(r.Context(), wav, style)
		if err != nil {
			log.Error("dictation failed", "error", err)
			writeError(w, http.StatusBadGateway, "speech to text is not working right now")
			return
		}
		writeJSON(w, http.StatusOK, result)
	}
}

// draft answers with the words in a recording that is still going on.
func draft(dictator Dictator, maxBytes int64, log *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		wav, ok := readWAV(w, r, maxBytes)
		if !ok {
			return
		}
		text, err := dictator.Draft(r.Context(), wav)
		switch {
		case r.Context().Err() != nil: // out of date by now
		case err != nil:
			log.Error("draft failed", "error", err)
			writeError(w, http.StatusBadGateway, "speech to text is not working right now")
		default:
			writeJSON(w, http.StatusOK, map[string]string{"text": text})
		}
	}
}

// judgeTurn answers whether one speaker is done talking.
func judgeTurn(judge TurnJudge, maxBytes int64, log *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		wav, ok := readWAV(w, r, maxBytes)
		if !ok {
			return
		}
		ended, err := judge.TurnEnded(r.Context(), wav)
		switch {
		case errors.Is(err, speech.ErrNoTurnModel):
			writeError(w, http.StatusNotImplemented, "there is no model that can tell")
		case err != nil:
			log.Error("judging a turn failed", "error", err)
			writeError(w, http.StatusBadGateway, "the speech service is not working right now")
		default:
			writeJSON(w, http.StatusOK, map[string]bool{"ended": ended})
		}
	}
}

// change answers with a text that was changed the way someone said.
func change(editor Editor, log *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if editor == nil {
			writeError(w, http.StatusNotImplemented, "the server has no language model that could change a text")
			return
		}
		var asked struct {
			Text   string `json:"text"`
			Change string `json:"change"`
		}
		err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxEditBytes)).Decode(&asked)
		var tooLarge *http.MaxBytesError
		switch {
		case errors.As(err, &tooLarge):
			writeError(w, http.StatusRequestEntityTooLarge, "the text is too long")
			return
		case err != nil || asked.Text == "" || asked.Change == "":
			writeError(w, http.StatusBadRequest, "there has to be a text and a change")
			return
		}
		started := time.Now()
		text, err := editor.Edit(r.Context(), asked.Text, asked.Change)
		if err != nil {
			log.Error("editing failed", "error", err)
			writeError(w, http.StatusBadGateway, "the language model could not change the text")
			return
		}
		log.Info("edit done", "total", time.Since(started), "length", len(asked.Text))
		writeJSON(w, http.StatusOK, map[string]string{"text": text})
	}
}

// readWAV returns the recording in a request. If there is none it replies with
// what is wrong and returns false.
func readWAV(w http.ResponseWriter, r *http.Request, maxBytes int64) ([]byte, bool) {
	wav, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBytes))
	var tooLarge *http.MaxBytesError
	switch {
	case errors.As(err, &tooLarge):
		writeError(w, http.StatusRequestEntityTooLarge, "the recording is too long")
	case err != nil:
		writeError(w, http.StatusBadRequest, "the recording did not arrive completely")
	case !isWAV(wav):
		writeError(w, http.StatusUnsupportedMediaType, "the recording is not a WAV file")
	default:
		return wav, true
	}
	return nil, false
}

// isWAV reports whether data starts like a WAV file.
func isWAV(data []byte) bool {
	return len(data) >= 12 && string(data[:4]) == "RIFF" && string(data[8:12]) == "WAVE"
}

// writeError replies with a message the desktop app can show.
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

// writeJSON replies with value as JSON.
func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
