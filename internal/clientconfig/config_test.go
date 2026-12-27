package clientconfig

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// TestSaveAndLoad checks the round trip and that the key stays private.
func TestSaveAndLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "yap-man", "config.json")
	if _, err := Load(path); !errors.Is(err, ErrNotSetUp) {
		t.Errorf("without a file: %v", err)
	}
	want := Config{Server: "http://localhost:8091", Key: "k"}
	if err := UseServer(path, want.Server, want.Key); err != nil {
		t.Fatal(err)
	}
	if got, err := Load(path); got != want || err != nil {
		t.Errorf("got %+v, %v", got, err)
	}
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("mode = %v, %v", info.Mode(), err)
	}
	for problem, config := range map[error]Config{
		ErrAddress: {Server: "localhost:8091", Key: "k"},
		ErrNoKey:   {Server: "https://yap.example.com"},
	} {
		if err := UseServer(path, config.Server, config.Key); !errors.Is(err, problem) {
			t.Errorf("saving %+v: %v", config, err)
		}
	}
	if got, err := Load(path); got != want || err != nil {
		t.Errorf("after a mistake: %+v, %v", got, err)
	}
	if err := os.WriteFile(path, []byte(`{"server":"http://x"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); !errors.Is(err, ErrNotSetUp) {
		t.Errorf("without a key: %v", err)
	}
}

// TestChange needs no server, and keeps what it is not about.
func TestChange(t *testing.T) {
	path := filepath.Join(t.TempDir(), "yap-man", "config.json")
	turn := func(on bool) {
		t.Helper()
		if err := Change(path, func(config *Config) { config.Local = on }); err != nil {
			t.Fatal(err)
		}
	}
	if err := Change(path, func(config *Config) { config.Local, config.Small = true, true }); err != nil {
		t.Fatal(err)
	}
	if got, err := Load(path); err != nil || got != (Config{Local: true, Small: true}) {
		t.Errorf("got %+v, %v", got, err)
	}
	turn(false)
	if _, err := Load(path); !errors.Is(err, ErrNotSetUp) {
		t.Errorf("without either: %v", err)
	}
	turn(true)
	want := Config{Small: true, Server: "http://localhost:8091", Key: "k"}
	if err := UseServer(path, want.Server, want.Key); err != nil {
		t.Fatal(err)
	}
	for _, want.Local = range []bool{false, true, false} {
		turn(want.Local)
		if got, err := Load(path); err != nil || got != want {
			t.Errorf("got %+v, %v, want %+v", got, err, want)
		}
	}
}
