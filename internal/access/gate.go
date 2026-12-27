// Package access decides which requests the server answers: those with the API
// key, from addresses that are not guessing it.
package access

import (
	"crypto/sha256"
	"crypto/subtle"
	"fmt"
	"log/slog"
	"math"
	"net/http"
	"strings"
	"sync"
	"time"
)

// Refusal is why a request is not answered.
type Refusal struct {
	// Status is the HTTP status for it.
	Status int
	// Message is worded for the person dictating.
	Message string
	// RetryAfter is when to try again; 0 if waiting does not help.
	RetryAfter time.Duration
}

// Options say who gets in.
type Options struct {
	// Key is the API key. Without one nobody gets in.
	Key string
	// Proxies are the reverse proxies in front of the server.
	Proxies Proxies
	// Limits are how much guessing is put up with.
	Limits Limits
}

// Gate checks requests. It is safe for concurrent use.
type Gate struct {
	options Options
	guard   *Guard
	log     *slog.Logger
	warn    sync.Once
}

// NewGate returns a Gate.
func NewGate(options Options, log *slog.Logger) *Gate {
	return &Gate{options: options, guard: NewGuard(options.Limits, time.Now), log: log}
}

// Check returns nil for a request that may go on. An address that is shut out
// is not told whether its key is right, or it could go on guessing.
func (g *Gate) Check(r *http.Request) *Refusal {
	if g.options.Proxies.ignores(r) {
		g.warn.Do(func() {
			g.log.Warn("ignoring X-Forwarded-For from an address that is not in YAP_TRUSTED_PROXIES", "address", r.RemoteAddr)
		})
	}
	from := g.options.Proxies.Client(r)
	if left := g.guard.Banned(from); left > 0 {
		return shutOut(left)
	}
	key, isBearer := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if isBearer && g.isRight(key) {
		g.guard.RightKey(from)
		return nil
	}
	if g.guard.WrongKey(from, key) {
		g.log.Warn("shutting out an address that tried too many API keys", "address", from, "for", g.options.Limits.Ban)
		return shutOut(g.options.Limits.Ban)
	}
	return &Refusal{Status: http.StatusUnauthorized, Message: "the API key is missing or wrong"}
}

// isRight compares keys in a time that says nothing about them.
func (g *Gate) isRight(key string) bool {
	got, want := sha256.Sum256([]byte(key)), sha256.Sum256([]byte(g.options.Key))
	return subtle.ConstantTimeCompare(got[:], want[:]) == 1 && g.options.Key != ""
}

// shutOut is the refusal for an address that tried too many keys.
func shutOut(left time.Duration) *Refusal {
	return &Refusal{
		Status:     http.StatusTooManyRequests,
		Message:    fmt.Sprintf("too many wrong API keys came from your address; try again in %.0f min", math.Ceil(left.Minutes())),
		RetryAfter: left,
	}
}
