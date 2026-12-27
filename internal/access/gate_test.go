package access

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strconv"
	"testing"
	"time"
)

// TestGate follows a guesser and an honest client behind the same proxy.
func TestGate(t *testing.T) {
	gate := NewGate(Options{
		Key:     "right",
		Proxies: Proxies{netip.MustParsePrefix("10.42.0.0/16")},
		Limits:  Limits{WrongKeys: 3, Ban: time.Hour},
	}, slog.New(slog.DiscardHandler))
	ask := func(peer, said, key string) int {
		r := httptest.NewRequest(http.MethodPost, "/", nil)
		r.RemoteAddr = peer + ":5000"
		r.Header.Set("X-Forwarded-For", said)
		r.Header.Set("Authorization", key)
		if refusal := gate.Check(r); refusal != nil {
			return refusal.Status
		}
		return http.StatusOK
	}
	for n, step := range []struct {
		peer, said, key string
		want            int
	}{
		{"10.42.0.3", "203.0.113.7", "Bearer a", 401},
		{"10.42.0.3", "203.0.113.7", "Bearer b", 401},
		{"10.42.0.3", "203.0.113.7", "Bearer c", 429},
		{"10.42.0.3", "203.0.113.7", "Bearer right", 429},
		{"10.42.0.3", "198.51.100.1, 203.0.113.7", "Bearer right", 429}, // pretends to be someone else
		{"10.42.0.3", "203.0.113.8", "Bearer right", 200},
		{"10.42.0.3", "203.0.113.8", "right", 401},
		{"10.42.0.3", "203.0.113.8", "", 401},
	} {
		if got := ask(step.peer, step.said, step.key); got != step.want {
			t.Errorf("step %d: got %d, want %d", n, got, step.want)
		}
	}
	// Without a proxy, a new made-up address each time does not help.
	last := 0
	for n := range 3 {
		last = ask("203.0.113.9", "198.51.100."+strconv.Itoa(n), "Bearer guess "+strconv.Itoa(n))
	}
	if last != http.StatusTooManyRequests {
		t.Errorf("a guesser that makes up addresses got %d", last)
	}
}

// TestNoKey checks that a server without a key lets nobody in.
func TestNoKey(t *testing.T) {
	gate := NewGate(Options{Limits: Limits{WrongKeys: 3, Ban: time.Hour}}, slog.New(slog.DiscardHandler))
	r := httptest.NewRequest(http.MethodPost, "/", nil)
	r.Header.Set("Authorization", "Bearer ")
	if gate.Check(r) == nil {
		t.Error("an empty key was let in")
	}
}
