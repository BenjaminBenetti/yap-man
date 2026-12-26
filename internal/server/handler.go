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
)

// Dictator turns a WAV recording into text.
type Dictator interface {
	Dictate(ctx context.Context, wav []byte, clean bool) (dictation.Result, error)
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
//	                     ?clean=false returns the text as recognized
func NewHandler(dictator Dictator, options Options, log *slog.Logger) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.Handle("POST /v1/dictations", requireKey(options.Key, dictate(dictator, options.MaxAudioBytes, log)))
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
		wav, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBytes))
		var tooLarge *http.MaxBytesError
		switch {
		case errors.As(err, &tooLarge):
			writeError(w, http.StatusRequestEntityTooLarge, "the recording is too long")
			return
		case err != nil:
			writeError(w, http.StatusBadRequest, "the recording did not arrive completely")
			return
		case !isWAV(wav):
			writeError(w, http.StatusUnsupportedMediaType, "the recording is not a WAV file")
			return
		}
		result, err := dictator.Dictate(r.Context(), wav, r.URL.Query().Get("clean") != "false")
		if err != nil {
			log.Error("dictation failed", "error", err)
			writeError(w, http.StatusBadGateway, "speech to text is not working right now")
			return
		}
		writeJSON(w, http.StatusOK, result)
	})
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
