package pi

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BenjaminBenetti/yap-man/internal/openaimodels"
)

// fakePi returns a Home whose Pi is a shell script.
func fakePi(t *testing.T, script string) Home {
	t.Helper()
	home := NewHome(t.TempDir())
	if err := os.MkdirAll(filepath.Dir(home.program()), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(home.program(), []byte("#!/bin/sh\n"+script), 0o700); err != nil {
		t.Fatal(err)
	}
	return home
}

// TestSignIn gives Pi the terminal that it asks for, and passes on why it failed.
func TestSignIn(t *testing.T) {
	const needsTerminal = `[ -t 0 ] && [ -t 1 ] || exit 3; [ "$3 $4 $5" = "auth login openai" ] || exit 4; `
	if err := fakePi(t, needsTerminal+`echo Open this URL; echo Logged in`).SignIn(context.Background()); err != nil {
		t.Error(err)
	}
	err := fakePi(t, needsTerminal+`echo Open this URL; printf '\033[1G\033[0JFailed to log in: no\n'; exit 1`).SignIn(context.Background())
	if err == nil || err.Error() != "Failed to log in: no" {
		t.Errorf("got %v", err)
	}
	if err := NewHome(t.TempDir()).SignIn(context.Background()); !errors.Is(err, ErrNotSetUp) {
		t.Errorf("without Pi: %v", err)
	}
}

// TestToken returns the token, or says that someone has to sign in.
func TestToken(t *testing.T) {
	token, err := fakePi(t, `echo secret`).Token(context.Background())
	if token != "secret" || err != nil {
		t.Errorf("got %q, %v", token, err)
	}
	for _, home := range []Home{fakePi(t, `echo not_ready; exit 1`), NewHome(t.TempDir())} {
		if _, err := home.Token(context.Background()); !errors.Is(err, ErrNotSetUp) {
			t.Errorf("got %v", err)
		}
	}
}

// TestProcess passes lines both ways, also long ones, and notices the end.
func TestProcess(t *testing.T) {
	home := fakePi(t, `read line; echo "$line"; printf '{"type": "%0200000d"}\n' 7`)
	process, err := home.Start(context.Background(), Hands(nil, nil), t.TempDir(), io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	if err := process.Send(map[string]string{"type": "hello"}); err != nil {
		t.Fatal(err)
	}
	var event struct {
		Type string `json:"type"`
	}
	if err := process.Receive(&event); err != nil || event.Type != "hello" {
		t.Errorf("got %q, %v", event.Type, err)
	}
	if err := process.Receive(&event); err != nil || len(event.Type) != 200000 {
		t.Errorf("got %d letters, %v", len(event.Type), err)
	}
	if err := process.Receive(&event); !errors.Is(err, io.EOF) {
		t.Errorf("got %v at the end", err)
	}
	if err := process.Close(); err != nil {
		t.Error(err)
	}
	for _, name := range []string{"hands.js", "hands.md", "thinker.js", "thinker.md", "page.md"} {
		if _, err := os.Stat(filepath.Join(home.extensionDir(), name)); err != nil {
			t.Error(err)
		}
	}
}

// TestLearn tells Pi only about the models that it does not know.
func TestLearn(t *testing.T) {
	home := fakePi(t, `read line; echo '{"type": "other"}'
echo '{"command": "get_available_models", "data": {"models": [{"id": "old", "provider": "openai"}, {"id": "new", "provider": "else"}]}}'`)
	path := filepath.Join(home.agentDir(), "models.json")
	old := openaimodels.Model{Choice: openaimodels.Choice{ID: "old", Name: "Old"}}
	added := openaimodels.Model{
		Choice:  openaimodels.Choice{ID: "new", Name: "New"},
		Efforts: []openaimodels.Choice{{ID: "off", Name: "None"}, {ID: "low", Name: "Low"}},
	}
	if err := home.Learn(context.Background(), []openaimodels.Model{old, added}, ""); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"id": "new"`, `"off": "none"`, `"low": "low"`, `"high": null`} {
		if !strings.Contains(string(data), want) {
			t.Errorf("no %s in %s", want, data)
		}
	}
	if strings.Contains(string(data), `"old"`) || strings.Contains(string(data), "baseUrl") {
		t.Errorf("too much in %s", data)
	}
	if err := home.Learn(context.Background(), []openaimodels.Model{old}, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the file is still there: %v", err)
	}
}
