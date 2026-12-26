// Package mic records the microphone.
//
// yap-man is built without cgo, so it uses whichever recording tool the
// desktop has and reads the audio from its output.
package mic

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strconv"

	"github.com/BenjaminBenetti/yap-man/internal/audio"
)

// ErrNoTool means that no supported recording tool is installed.
var ErrNoTool = errors.New("no recording tool found: install pulseaudio-utils, pipewire-utils or alsa-utils")

// rate is the sample rate as a command line argument.
var rate = strconv.Itoa(audio.SampleRate)

// tools are the supported commands, best first. Each one writes raw audio in
// the format of package audio to its output.
var tools = [][]string{
	{"parec", "--raw", "--format=s16le", "--rate=" + rate, "--channels=1", "--latency-msec=20", "--client-name=yap-man"},
	{"pw-record", "--raw", "--format=s16", "--rate=" + rate, "--channels=1", "--latency=20ms", "-"},
	{"arecord", "-q", "-t", "raw", "-f", "S16_LE", "-r", rate, "-c", "1", "-"},
}

// Recorder records the default microphone.
type Recorder struct {
	command []string
}

// NewRecorder finds a recording tool with lookPath, which is exec.LookPath
// outside of tests.
func NewRecorder(lookPath func(string) (string, error)) (*Recorder, error) {
	for _, tool := range tools {
		if path, err := lookPath(tool[0]); err == nil {
			return &Recorder{command: append([]string{path}, tool[1:]...)}, nil
		}
	}
	return nil, ErrNoTool
}

// Record passes audio to sink as it comes in, until ctx is done. The slice is
// only valid during the call. Stopping through ctx is not an error.
func (r *Recorder) Record(ctx context.Context, sink func(pcm []byte)) error {
	cmd := exec.CommandContext(ctx, r.command[0], r.command[1:]...)
	out, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("starting the microphone: %w", err)
	}
	readErr := deliver(out, sink)
	waitErr := cmd.Wait()
	if ctx.Err() != nil {
		return nil
	}
	return fmt.Errorf("the microphone stopped: %w", errors.Join(readErr, waitErr, io.ErrUnexpectedEOF))
}

// deliver passes whole samples from in to sink until in ends.
func deliver(in io.Reader, sink func([]byte)) error {
	buffer := make([]byte, audio.BytesPerSecond/50) // 20 ms
	for {
		n, err := io.ReadFull(in, buffer)
		if whole := n &^ 1; whole > 0 {
			sink(buffer[:whole])
		}
		if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
			return nil
		}
		if err != nil {
			return err
		}
	}
}
