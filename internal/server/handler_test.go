package server

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/BenjaminBenetti/yap-man/internal/dictation"
)

const wav = "RIFF\x00\x00\x00\x00WAVEdata"

// fakeDictator records what it was asked for.
type fakeDictator struct {
	err   error
	calls int
	clean bool
}

// Dictate returns fixed text, or the error that was set.
func (f *fakeDictator) Dictate(_ context.Context, _ []byte, clean bool) (dictation.Result, error) {
	f.calls++
	f.clean = clean
	return dictation.Result{Text: "Hi.", Raw: "um hi", Cleaned: clean}, f.err
}

// TestDictations checks the reply to good, bad and unauthorized requests.
func TestDictations(t *testing.T) {
	tests := []struct {
		name, key, query, body string
		err                    error
		wantStatus             int
		wantBody               string
		wantCalls              int
	}{
		{name: "cleaned", key: "Bearer k", body: wav, wantStatus: 200, wantBody: `{"text":"Hi.","raw":"um hi","cleaned":true}`, wantCalls: 1},
		{name: "as recognized", key: "Bearer k", query: "?clean=false", body: wav, wantStatus: 200, wantBody: `"cleaned":false`, wantCalls: 1},
		{name: "no key", body: wav, wantStatus: 401, wantBody: "key"},
		{name: "wrong key", key: "Bearer x", body: wav, wantStatus: 401, wantBody: "key"},
		{name: "key without scheme", key: "k", body: wav, wantStatus: 401, wantBody: "key"},
		{name: "not audio", key: "Bearer k", body: "hello, is this on?", wantStatus: 415, wantBody: "not a WAV"},
		{name: "too long", key: "Bearer k", body: wav + strings.Repeat("x", 100), wantStatus: 413, wantBody: "too long"},
		{name: "speech is down", key: "Bearer k", body: wav, err: errors.New("dial 10.1.2.3"), wantStatus: 502, wantBody: "not working", wantCalls: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := &fakeDictator{err: tt.err}
			handler := NewHandler(fake, Options{Key: "k", MaxAudioBytes: 64}, slog.New(slog.DiscardHandler))
			req := httptest.NewRequest(http.MethodPost, "/v1/dictations"+tt.query, strings.NewReader(tt.body))
			if tt.key != "" {
				req.Header.Set("Authorization", tt.key)
			}
			reply := httptest.NewRecorder()
			handler.ServeHTTP(reply, req)
			if reply.Code != tt.wantStatus || !strings.Contains(reply.Body.String(), tt.wantBody) {
				t.Errorf("got %d %s; want %d with %s", reply.Code, reply.Body, tt.wantStatus, tt.wantBody)
			}
			if fake.calls != tt.wantCalls {
				t.Errorf("dictated %d times, want %d", fake.calls, tt.wantCalls)
			}
			if strings.Contains(reply.Body.String(), "10.1.2.3") {
				t.Error("the reply gives away an internal address")
			}
		})
	}
}

// TestHealth checks that health needs no key.
func TestHealth(t *testing.T) {
	reply := httptest.NewRecorder()
	NewHandler(&fakeDictator{}, Options{Key: "k"}, slog.New(slog.DiscardHandler)).
		ServeHTTP(reply, httptest.NewRequest(http.MethodGet, "/health", nil))
	if reply.Code != http.StatusOK {
		t.Errorf("status = %d", reply.Code)
	}
}
