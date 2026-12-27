package server

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/BenjaminBenetti/yap-man/internal/access"
	"github.com/BenjaminBenetti/yap-man/internal/dictation"
	"github.com/BenjaminBenetti/yap-man/internal/speech"
	"github.com/BenjaminBenetti/yap-man/internal/wording"
)

const wav = "RIFF\x00\x00\x00\x00WAVEdata"

// newGate returns a gate that lets the key "k" in, and shuts out who tries
// three other ones.
func newGate() *access.Gate {
	limits := access.Limits{WrongKeys: 3, Ban: time.Minute}
	return access.NewGate(access.Options{Key: "k", Limits: limits}, slog.New(slog.DiscardHandler))
}

// fakeDictator records what it was asked for.
type fakeDictator struct {
	err   error
	calls int
	style wording.Style
}

// Dictate returns fixed text, or the error that was set.
func (f *fakeDictator) Dictate(_ context.Context, _ []byte, style wording.Style) (dictation.Result, error) {
	f.calls++
	f.style = style
	return dictation.Result{Text: "Hi.", Raw: "um hi", Cleaned: style != wording.AsSaid}, f.err
}

// Draft returns fixed words, or the error that was set.
func (f *fakeDictator) Draft(context.Context, []byte) (string, error) {
	return "um hi", f.err
}

// TestDrafts checks the replies about a recording that is still going on.
func TestDrafts(t *testing.T) {
	for _, tt := range []struct {
		key        string
		err        error
		wantStatus int
		wantBody   string
	}{
		{key: "k", wantStatus: 200, wantBody: `{"text":"um hi"}`},
		{key: "x", wantStatus: 401, wantBody: "key"},
		{key: "k", err: errors.New("dial 10.1.2.3"), wantStatus: 502, wantBody: "not working"},
	} {
		handler := NewHandler(&fakeDictator{err: tt.err}, fakeJudge{}, nil, newGate(), 64, slog.New(slog.DiscardHandler))
		req := httptest.NewRequest(http.MethodPost, "/v1/drafts", strings.NewReader(wav))
		req.Header.Set("Authorization", "Bearer "+tt.key)
		reply := httptest.NewRecorder()
		handler.ServeHTTP(reply, req)
		if reply.Code != tt.wantStatus || !strings.Contains(reply.Body.String(), tt.wantBody) {
			t.Errorf("got %d %s; want %d with %s", reply.Code, reply.Body, tt.wantStatus, tt.wantBody)
		}
	}
}

// TestDictations checks the reply to good, bad and unauthorized requests.
func TestDictations(t *testing.T) {
	tests := []struct {
		name, key, query, body string
		err                    error
		wantStatus             int
		wantBody               string
		wantCalls              int
		wantStyle              wording.Style
	}{
		{name: "cleaned", key: "Bearer k", body: wav, wantStatus: 200, wantBody: `{"text":"Hi.","raw":"um hi","cleaned":true}`, wantCalls: 1, wantStyle: wording.Tidy},
		{name: "as recognized", key: "Bearer k", query: "?style=as-said", body: wav, wantStatus: 200, wantBody: `"cleaned":false`, wantCalls: 1, wantStyle: wording.AsSaid},
		{name: "only the meaning", key: "Bearer k", query: "?style=convey", body: wav, wantStatus: 200, wantBody: `"text":"Hi."`, wantCalls: 1, wantStyle: wording.Convey},
		{name: "unknown style", key: "Bearer k", query: "?style=poem", body: wav, wantStatus: 400, wantBody: "update"},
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
			handler := NewHandler(fake, fakeJudge{}, nil, newGate(), 64, slog.New(slog.DiscardHandler))
			req := httptest.NewRequest(http.MethodPost, "/v1/dictations"+tt.query, strings.NewReader(tt.body))
			if tt.key != "" {
				req.Header.Set("Authorization", tt.key)
			}
			reply := httptest.NewRecorder()
			handler.ServeHTTP(reply, req)
			if reply.Code != tt.wantStatus || !strings.Contains(reply.Body.String(), tt.wantBody) {
				t.Errorf("got %d %s; want %d with %s", reply.Code, reply.Body, tt.wantStatus, tt.wantBody)
			}
			if tt.wantStyle != "" && fake.style != tt.wantStyle {
				t.Errorf("style %q, want %q", fake.style, tt.wantStyle)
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

// fakeJudge answers with a fixed judgement or error.
type fakeJudge struct {
	ended bool
	err   error
}

// TurnEnded returns the fixed answer.
func (f fakeJudge) TurnEnded(context.Context, []byte) (bool, error) { return f.ended, f.err }

// TestTurns checks each kind of answer about a turn.
func TestTurns(t *testing.T) {
	tests := []struct {
		name, key, body string
		judge           fakeJudge
		wantStatus      int
		wantBody        string
	}{
		{"done", "Bearer k", wav, fakeJudge{ended: true}, 200, `{"ended":true}`},
		{"pausing", "Bearer k", wav, fakeJudge{}, 200, `{"ended":false}`},
		{"no model", "Bearer k", wav, fakeJudge{err: speech.ErrNoTurnModel}, 501, "no model"},
		{"service is down", "Bearer k", wav, fakeJudge{err: errors.New("x")}, 502, "not working"},
		{"no key", "", wav, fakeJudge{ended: true}, 401, "key"},
		{"not audio", "Bearer k", "hi", fakeJudge{ended: true}, 415, "not a WAV"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := NewHandler(&fakeDictator{}, tt.judge, nil, newGate(), 64, slog.New(slog.DiscardHandler))
			req := httptest.NewRequest(http.MethodPost, "/v1/turns", strings.NewReader(tt.body))
			req.Header.Set("Authorization", tt.key)
			reply := httptest.NewRecorder()
			handler.ServeHTTP(reply, req)
			if reply.Code != tt.wantStatus || !strings.Contains(reply.Body.String(), tt.wantBody) {
				t.Errorf("got %d %s; want %d with %s", reply.Code, reply.Body, tt.wantStatus, tt.wantBody)
			}
		})
	}
}

// TestStatus checks the reply to a client that tries its key, and to one that
// tries many.
func TestStatus(t *testing.T) {
	handler := NewHandler(&fakeDictator{}, fakeJudge{}, nil, newGate(), 64, slog.New(slog.DiscardHandler))
	for _, step := range []struct {
		key, wantRetry string
		wantStatus     int
	}{{"k", "", 200}, {"a", "", 401}, {"b", "", 401}, {"c", "60", 429}, {"k", "60", 429}} {
		req := httptest.NewRequest(http.MethodGet, "/v1/status", nil)
		req.Header.Set("Authorization", "Bearer "+step.key)
		reply := httptest.NewRecorder()
		handler.ServeHTTP(reply, req)
		if reply.Code != step.wantStatus || reply.Header().Get("Retry-After") != step.wantRetry {
			t.Errorf("key %q: got %d, retry after %q; want %d, %q", step.key, reply.Code, reply.Header().Get("Retry-After"), step.wantStatus, step.wantRetry)
		}
	}
}

// TestHealth checks that health needs no key.
func TestHealth(t *testing.T) {
	reply := httptest.NewRecorder()
	NewHandler(&fakeDictator{}, fakeJudge{}, nil, newGate(), 64, slog.New(slog.DiscardHandler)).
		ServeHTTP(reply, httptest.NewRequest(http.MethodGet, "/health", nil))
	if reply.Code != http.StatusOK {
		t.Errorf("status = %d", reply.Code)
	}
}

// fakeEditor puts the text and the change together.
type fakeEditor struct{ err error }

// Edit returns both, or the error that was set.
func (f fakeEditor) Edit(_ context.Context, text, change string) (string, error) {
	return text + "|" + change, f.err
}

// TestEdits checks the replies about a text that is to be changed.
func TestEdits(t *testing.T) {
	const good = `{"text":"a","change":"b"}`
	tests := []struct {
		name   string
		editor Editor
		body   string
		status int
		want   string
	}{
		{"changed", fakeEditor{}, good, http.StatusOK, `{"text":"a|b"}`},
		{"no change", fakeEditor{}, `{"text":"a"}`, http.StatusBadRequest, "there has to be"},
		{"nonsense", fakeEditor{}, "hello", http.StatusBadRequest, "there has to be"},
		{"too long", fakeEditor{}, `{"text":"` + strings.Repeat("a", maxEditBytes) + `","change":"b"}`, http.StatusRequestEntityTooLarge, "too long"},
		{"model down", fakeEditor{err: errors.New("down")}, good, http.StatusBadGateway, "could not change"},
		{"no model", nil, good, http.StatusNotImplemented, "no language model"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := NewHandler(&fakeDictator{}, fakeJudge{}, tt.editor, newGate(), 64, slog.New(slog.DiscardHandler))
			for key, status := range map[string]int{"k": tt.status, "x": http.StatusUnauthorized} {
				request := httptest.NewRequest(http.MethodPost, "/v1/edits", strings.NewReader(tt.body))
				request.Header.Set("Authorization", "Bearer "+key)
				reply := httptest.NewRecorder()
				handler.ServeHTTP(reply, request)
				if reply.Code != status || key == "k" && !strings.Contains(reply.Body.String(), tt.want) {
					t.Errorf("key %s: %d %s", key, reply.Code, reply.Body)
				}
			}
		})
	}
}
