package route

import (
	"context"
	"testing"

	"github.com/BenjaminBenetti/yap-man/internal/wording"
)

// place answers with its own name, and notes what it was told to prepare.
type place struct {
	name     string
	prepared []wording.Style
}

// Prepare notes the style.
func (p *place) Prepare(style wording.Style) { p.prepared = append(p.prepared, style) }

// Dictate returns the name.
func (p *place) Dictate(context.Context, []byte, wording.Style) (string, error) { return p.name, nil }

// Draft returns the name.
func (p *place) Draft(context.Context, []byte) (string, error) { return p.name, nil }

// TurnEnded is true here only.
func (p *place) TurnEnded(context.Context, []byte) (bool, error) { return p.name == "here", nil }

// TestRouter goes by the setting as it is at each request.
func TestRouter(t *testing.T) {
	isLocal := false
	here, there := &place{name: "here"}, &place{name: "there"}
	router := New(func() bool { return isLocal }, here, there)
	for _, want := range []string{"there", "here", "there"} {
		isLocal = want == "here"
		router.Prepare(wording.Convey)
		text, _ := router.Dictate(t.Context(), nil, wording.Tidy)
		draft, _ := router.Draft(t.Context(), nil)
		ended, _ := router.TurnEnded(t.Context(), nil)
		if text != want || draft != want || ended != isLocal {
			t.Errorf("%s: dictated %s, drafted %s, ended %v", want, text, draft, ended)
		}
	}
	if len(here.prepared) != 1 || here.prepared[0] != wording.Convey || len(there.prepared) != 0 {
		t.Errorf("prepared %v here and %v there", here.prepared, there.prepared)
	}
}
