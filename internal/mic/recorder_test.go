package mic

import (
	"bytes"
	"context"
	"errors"
	"os/exec"
	"testing"
	"time"

	"github.com/BenjaminBenetti/yap-man/internal/audio"
)

// TestNewRecorder checks that the best tool that is installed is used.
func TestNewRecorder(t *testing.T) {
	only := func(name string) func(string) (string, error) {
		return func(asked string) (string, error) {
			if asked == name {
				return "/bin/" + name, nil
			}
			return "", exec.ErrNotFound
		}
	}
	for _, name := range []string{"parec", "pw-record", "arecord"} {
		recorder, err := NewRecorder(only(name))
		if err != nil || recorder.command[0] != "/bin/"+name {
			t.Errorf("with %s: %+v, %v", name, recorder, err)
		}
	}
	if _, err := NewRecorder(only("sox")); !errors.Is(err, ErrNoTool) {
		t.Errorf("without a tool: %v", err)
	}
}

// TestNewSpeakerRecorder checks that a tool is only used for the speakers if it can.
func TestNewSpeakerRecorder(t *testing.T) {
	for name, option := range map[string]string{"parec": "--device=@DEFAULT_MONITOR@", "pw-record": "-P", "arecord": ""} {
		recorder, err := NewSpeakerRecorder(func(asked string) (string, error) {
			if asked == name {
				return "/bin/" + name, nil
			}
			return "", exec.ErrNotFound
		})
		switch {
		case option == "":
			if !errors.Is(err, ErrNoSpeakerTool) {
				t.Errorf("with %s: %v", name, err)
			}
		case err != nil || recorder.command[0] != "/bin/"+name || recorder.command[1] != option:
			t.Errorf("with %s: %+v, %v", name, recorder, err)
		}
	}
}

// TestRecord checks that all audio arrives, and that only stopping on purpose
// is not an error.
func TestRecord(t *testing.T) {
	var got bytes.Buffer
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	ends := &Recorder{command: []string{"/bin/sh", "-c", "head -c 1000 /dev/zero"}}
	if err := ends.Record(ctx, func(piece audio.Piece) { got.Write(piece.Sound) }); err == nil {
		t.Error("a recorder that stopped by itself is not an error")
	}
	if got.Len() != 1000 {
		t.Errorf("got %d bytes", got.Len())
	}

	stopped, stop := context.WithCancel(ctx)
	endless := &Recorder{command: []string{"/bin/cat", "/dev/zero"}}
	if err := endless.Record(stopped, func(audio.Piece) { stop() }); err != nil {
		t.Errorf("stopped on purpose: %v", err)
	}
}
