package engine

import (
	"context"
	"sync"
)

// original is the text that someone wants to change. They may be done saying how
// before the desktop has it.
type original struct {
	once  sync.Once
	ready chan struct{}
	text  string
}

// newOriginal returns one whose text is still to come.
func newOriginal() *original {
	return &original{ready: make(chan struct{})}
}

// set notes the text. Only the first one counts.
func (o *original) set(text string) {
	o.once.Do(func() {
		o.text = text
		close(o.ready)
	})
}

// wait returns the text once it is there.
func (o *original) wait(ctx context.Context) (string, error) {
	select {
	case <-o.ready:
		return o.text, nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}
