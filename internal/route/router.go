// Package route sends each recording to where the settings say: a yap-man
// server, or the models on this computer.
package route

import (
	"context"
	"sync"
	"time"

	"github.com/BenjaminBenetti/yap-man/internal/wording"
)

// lookEvery is how often to look whether the settings still name a place that
// takes up memory.
const lookEvery = 2 * time.Second

// Dictator turns speech into text and judges whether a speaker is done.
type Dictator interface {
	Dictate(ctx context.Context, pcm []byte, style wording.Style) (string, error)
	TurnEnded(ctx context.Context, pcm []byte) (bool, error)
	Draft(ctx context.Context, pcm []byte) (string, error)
	Edit(ctx context.Context, text, change string) (string, error)
}

// Local is a Dictator that takes a while to get ready, and memory while it is.
type Local interface {
	Dictator
	Prepare(style wording.Style)
	PrepareEdit()
	// IsLoaded reports whether it takes up memory.
	IsLoaded() bool
	// Rest gives back the memory that is not in use.
	Rest()
}

// Router is an engine.Server that passes everything on.
//
//	request ─► pick ─► the server
//	                └► the models here ─► not picked any more ─► Rest
type Router struct {
	pick func() Dictator

	mu       sync.Mutex
	followed map[Local]bool
}

// New returns a Router that asks pick before each request where it goes, so that
// a new setting counts from then on.
func New(pick func() Dictator) *Router {
	return &Router{pick: pick, followed: map[Local]bool{}}
}

// Prepare says that someone starts to talk.
func (r *Router) Prepare(style wording.Style) {
	r.prepare(func(here Local) { here.Prepare(style) })
}

// PrepareEdit says that someone starts to talk about how to change a text.
func (r *Router) PrepareEdit() {
	r.prepare(Local.PrepareEdit)
}

// prepare calls get with the place that is used now, if that has to get ready.
func (r *Router) prepare(get func(here Local)) {
	place := r.pick()
	if here, ok := place.(Local); ok {
		get(here)
	}
	r.follow(place)
}

// Dictate returns the text spoken in pcm, in the given style.
func (r *Router) Dictate(ctx context.Context, pcm []byte, style wording.Style) (string, error) {
	place := r.pick()
	defer r.follow(place)
	return place.Dictate(ctx, pcm, style)
}

// TurnEnded reports whether the speaker in pcm is done talking.
func (r *Router) TurnEnded(ctx context.Context, pcm []byte) (bool, error) {
	return r.pick().TurnEnded(ctx, pcm)
}

// Draft quickly returns the text spoken in pcm as recognized.
func (r *Router) Draft(ctx context.Context, pcm []byte) (string, error) {
	place := r.pick()
	defer r.follow(place)
	return place.Draft(ctx, pcm)
}

// Edit returns text with a change made that someone said.
func (r *Router) Edit(ctx context.Context, text, change string) (string, error) {
	place := r.pick()
	defer r.follow(place)
	return place.Edit(ctx, text, change)
}

// follow has a place give back its memory once the settings name another one:
// someone who switches may want it for something else right away.
func (r *Router) follow(place Dictator) {
	here, ok := place.(Local)
	if !ok {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.followed[here] || !here.IsLoaded() {
		return
	}
	r.followed[here] = true
	go func() {
		for r.isLoaded(here) {
			time.Sleep(lookEvery)
			if r.pick() != place {
				here.Rest()
			}
		}
	}()
}

// isLoaded reports whether a place takes up memory. If not, it is no longer followed.
func (r *Router) isLoaded(here Local) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if here.IsLoaded() {
		return true
	}
	delete(r.followed, here)
	return false
}
