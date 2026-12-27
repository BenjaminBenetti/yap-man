// Package server is the HTTP API that the desktop app talks to.
package server

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"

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

// Options are the limits and the key the API enforces.
type Options struct {
	Key           string
	MaxAudioBytes int64
}

// NewHandler returns the API:
//
//	GET  /health         200 while the server runs; needs no key
//	POST /v1/dictations  a WAV file in, a dictation.Result out;
//	                     ?style= is a wording.Style, or tidy if left out
//	POST /v1/drafts      a WAV file in, {"text": string} out: the words so far
//	                     of someone who is still talking
//	POST /v1/turns       a WAV file in, {"ended": bool} out: whether the
//	                     speaker is done; 501 if there is no model for it
func NewHandler(dictator Dictator, judge TurnJudge, options Options, log *slog.Logger) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.Handle("POST /v1/dictations", requireKey(options.Key, dictate(dictator, options.MaxAudioBytes, log)))
	mux.Handle("POST /v1/drafts", requireKey(options.Key, draft(dictator, options.MaxAudioBytes, log)))
	mux.Handle("POST /v1/turns", requireKey(options.Key, judgeTurn(judge, options.MaxAudioBytes, log)))
	return mux
}

// requireKey lets a request through only if it carries key as a bearer token.
func requireKey(key string, next http.Handler) http.Handler {
	want := sha256.Sum256([]byte(key))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		given, isBearer := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		got := sha256.Sum256([]byte(given))
		if key == "" || !isBearer || subtle.ConstantTimeCompare(got[:], want[:]) != 1 {
			writeError(w, http.StatusUnauthorized, "missing or wrong key")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// dictate handles one recording.
func dictate(dictator Dictator, maxBytes int64, log *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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
	})
}

// draft answers with the words in a recording that is still going on.
func draft(dictator Dictator, maxBytes int64, log *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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
	})
}

// judgeTurn answers whether one speaker is done talking.
func judgeTurn(judge TurnJudge, maxBytes int64, log *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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
	})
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
