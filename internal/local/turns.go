package local

import (
	"errors"
	"os"
	"sync"
	"time"

	"github.com/BenjaminBenetti/yap-man/internal/smartturn"
)

// turns tells whether someone is done talking. Its model is small, so it runs in
// this program; it is loaded and dropped like the others.
type turns struct {
	path string
	idle time.Duration

	mu    sync.Mutex
	model *smartturn.Model
	timer *time.Timer
}

// newTurns returns turns for the model at path.
func newTurns(path string, idle time.Duration) *turns {
	return &turns{path: path, idle: idle}
}

// Ended reports whether the speaker in pcm is done.
func (t *turns) Ended(pcm []byte) (bool, error) {
	model, err := t.load()
	if errors.Is(err, os.ErrNotExist) {
		return false, ErrNotInstalled
	}
	if err != nil {
		return false, err
	}
	return model.Ended(pcm), nil
}

// load returns the model, which stays in memory until it was not used for a while.
func (t *turns) load() (*smartturn.Model, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.model == nil {
		model, err := smartturn.Load(t.path)
		if err != nil {
			return nil, err
		}
		t.model = model
	}
	if t.timer == nil {
		t.timer = time.AfterFunc(t.idle, t.drop)
	} else {
		t.timer.Reset(t.idle)
	}
	return t.model, nil
}

// drop gives back the memory.
func (t *turns) drop() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.model = nil
}
