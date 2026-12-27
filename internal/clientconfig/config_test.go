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
	if err := Save(path, want); err != nil {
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
		if err := Save(path, config); !errors.Is(err, problem) {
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

// TestSetLocal needs no server, and keeps the one there is.
func TestSetLocal(t *testing.T) {
	path := filepath.Join(t.TempDir(), "yap-man", "config.json")
	if err := SetLocal(path, true); err != nil {
		t.Fatal(err)
	}
	if got, err := Load(path); err != nil || got != (Config{Local: true}) {
		t.Errorf("got %+v, %v", got, err)
	}
	if err := SetLocal(path, false); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); !errors.Is(err, ErrNotSetUp) {
		t.Errorf("without either: %v", err)
	}
	want := Config{Server: "http://localhost:8091", Key: "k"}
	if err := Save(path, want); err != nil {
		t.Fatal(err)
	}
	for _, want.Local = range []bool{true, false} {
		if err := SetLocal(path, want.Local); err != nil {
			t.Fatal(err)
		}
		if got, err := Load(path); err != nil || got != want {
			t.Errorf("got %+v, %v, want %+v", got, err, want)
		}
	}
}
