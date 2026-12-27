// Package route sends each recording to where the settings say: a yap-man
// server, or the models on this computer.
package route

import (
	"context"

	"github.com/BenjaminBenetti/yap-man/internal/wording"
)

// Dictator turns speech into text and judges whether a speaker is done.
type Dictator interface {
	Dictate(ctx context.Context, pcm []byte, style wording.Style) (string, error)
	TurnEnded(ctx context.Context, pcm []byte) (bool, error)
	Draft(ctx context.Context, pcm []byte) (string, error)
}

// Local is a Dictator that takes a while to get ready.
type Local interface {
	Dictator
	Prepare(style wording.Style)
}

// Router is an engine.Server that passes everything on.
type Router struct {
	isLocal func() bool
	here    Local
	there   Dictator
}

// New returns a Router that asks isLocal before each request, so that a new
// setting counts from then on.
func New(isLocal func() bool, here Local, there Dictator) *Router {
	return &Router{isLocal: isLocal, here: here, there: there}
}

// Prepare says that someone starts to talk.
func (r *Router) Prepare(style wording.Style) {
	if r.isLocal() {
		r.here.Prepare(style)
	}
}

// Dictate returns the text spoken in pcm, in the given style.
func (r *Router) Dictate(ctx context.Context, pcm []byte, style wording.Style) (string, error) {
	return r.pick().Dictate(ctx, pcm, style)
}

// TurnEnded reports whether the speaker in pcm is done talking.
func (r *Router) TurnEnded(ctx context.Context, pcm []byte) (bool, error) {
	return r.pick().TurnEnded(ctx, pcm)
}

// Draft quickly returns the text spoken in pcm as recognized.
func (r *Router) Draft(ctx context.Context, pcm []byte) (string, error) {
	return r.pick().Draft(ctx, pcm)
}

// pick returns where to send something now.
func (r *Router) pick() Dictator {
	if r.isLocal() {
		return r.here
	}
	return r.there
}
