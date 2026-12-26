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
	if err := Save(path, Config{Server: "x"}); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); !errors.Is(err, ErrNotSetUp) {
		t.Errorf("without a key: %v", err)
	}
}
