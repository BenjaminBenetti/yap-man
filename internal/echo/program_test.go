package echo

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
)

// TestProgram talks to stand-ins for yap-echo.
func TestProgram(t *testing.T) {
	folder := Folder(t.TempDir())
	install := func(script string) {
		path := filepath.Join(string(folder), "yap-echo-linux-"+runtime.GOARCH)
		if err := os.WriteFile(path, []byte("#!/bin/sh\n"+script), 0o700); err != nil { //nolint:gosec // it is a program
			t.Fatal(err)
		}
	}
	if _, err := folder.Open(); err == nil {
		t.Error("opened a yap-echo that is not there")
	}

	install(`exec cat`)
	canceller, err := folder.Open()
	if err != nil {
		t.Fatal(err)
	}
	for _, heard := range []byte{1, 2} {
		piece, err := canceller.Cancel(bytes.Repeat([]byte{heard}, hop), loud)
		if err != nil || !piece.IsCleaned || piece.Voice[hop-1] != heard || !bytes.Equal(piece.Sound, loud) {
			t.Errorf("got %+v, %v", piece, err)
		}
	}
	canceller.Close()

	install(`exit 1`)
	if canceller, err = folder.Open(); err != nil {
		t.Fatal(err)
	}
	defer canceller.Close()
	if _, err := canceller.Cancel(loud, loud); err == nil {
		t.Error("no error from a yap-echo that stopped")
	}
}

// TestRealProgram has the real yap-echo clean silence, if it was built: see `make echo`.
func TestRealProgram(t *testing.T) {
	built := filepath.Join("..", "..", "dist", "echo")
	name := filepath.Join(built, "yap-echo-linux-"+runtime.GOARCH)
	if _, err := os.Stat(name); err != nil {
		t.Skip("yap-echo is not built")
	}
	canceller, err := start(exec.CommandContext(t.Context(), name, filepath.Join(built, strictModel), filepath.Join(built, gentleModel)))
	if err != nil {
		t.Fatal(err)
	}
	defer canceller.Close()
	for range 5 {
		piece, err := canceller.Cancel(silence, silence)
		if err != nil || !bytes.Equal(piece.Voice, silence) || !bytes.Equal(piece.Sound, silence) {
			t.Fatalf("silence is not silent: %v", err)
		}
	}
}
