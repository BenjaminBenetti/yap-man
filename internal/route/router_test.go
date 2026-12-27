package route

import (
	"context"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/BenjaminBenetti/yap-man/internal/wording"
)

// server answers with its own name.
type server struct{ name string }

// Dictate returns the name.
func (s *server) Dictate(context.Context, []byte, wording.Style) (string, error) { return s.name, nil }

// Draft returns the name.
func (s *server) Draft(context.Context, []byte) (string, error) { return s.name, nil }

// TurnEnded is only true for the server.
func (s *server) TurnEnded(context.Context, []byte) (bool, error) { return s.name == "server", nil }

// Edit returns the name.
func (s *server) Edit(context.Context, string, string) (string, error) { return s.name, nil }

// models are a server that has to be loaded.
type models struct {
	server
	prepared []wording.Style
	isLoaded atomic.Bool
}

// Prepare notes the style and loads them.
func (m *models) Prepare(style wording.Style) {
	m.prepared = append(m.prepared, style)
	m.isLoaded.Store(true)
}

// PrepareEdit loads them.
func (m *models) PrepareEdit() { m.isLoaded.Store(true) }

// IsLoaded reports whether they are loaded.
func (m *models) IsLoaded() bool { return m.isLoaded.Load() }

// Rest unloads them.
func (m *models) Rest() { m.isLoaded.Store(false) }

// setting is what someone picked, which can change at any time.
type setting struct{ picked atomic.Pointer[Dictator] }

// set picks a place.
func (s *setting) set(place Dictator) { s.picked.Store(&place) }

// get returns the place.
func (s *setting) get() Dictator { return *s.picked.Load() }

// TestRouter goes by the setting as it is at each request.
func TestRouter(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		there, normal, small := &server{"server"}, &models{server: server{"normal"}}, &models{server: server{"small"}}
		var picked setting
		router := New(picked.get)
		for _, want := range []struct {
			place Dictator
			name  string
		}{{there, "server"}, {normal, "normal"}, {small, "small"}, {there, "server"}} {
			picked.set(want.place)
			router.Prepare(wording.Convey)
			text, _ := router.Dictate(t.Context(), nil, wording.Tidy)
			draft, _ := router.Draft(t.Context(), nil)
			ended, _ := router.TurnEnded(t.Context(), nil)
			edited, _ := router.Edit(t.Context(), "", "")
			if text != want.name || draft != want.name || edited != want.name || ended != (want.name == "server") {
				t.Errorf("%s: dictated %s, drafted %s, edited %s, ended %v", want.name, text, draft, edited, ended)
			}
		}
		for _, here := range []*models{normal, small} {
			if len(here.prepared) != 1 || here.prepared[0] != wording.Convey {
				t.Errorf("%s was told to prepare %v", here.name, here.prepared)
			}
		}
		time.Sleep(lookEvery)
		synctest.Wait()
	})
}

// TestRouterFrees has models leave the memory soon after another place was picked,
// and only then, each time.
func TestRouterFrees(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		here := &models{}
		there := &server{}
		var picked setting
		router := New(picked.get)
		for range 2 {
			picked.set(here)
			router.Prepare(wording.Tidy)
			time.Sleep(10 * time.Minute)
			synctest.Wait()
			if !here.isLoaded.Load() {
				t.Error("they were unloaded while they were picked")
			}
			picked.set(there)
			time.Sleep(lookEvery + time.Millisecond)
			synctest.Wait()
			if here.isLoaded.Load() || len(router.followed) != 0 {
				t.Errorf("after switching: loaded %v, still followed %d", here.isLoaded.Load(), len(router.followed))
			}
		}
	})
}
