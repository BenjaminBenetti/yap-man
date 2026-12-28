package echo

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"syscall"
	"time"

	"github.com/BenjaminBenetti/yap-man/internal/audio"
)

// The models of LocalVQE that yap-echo runs.
const (
	// strictModel lets nothing but a voice through, and damages that.
	strictModel = "localvqe-v1.3-4.8M-f32.gguf"
	// gentleModel leaves the voice as it is, and lets a bit more through.
	gentleModel = "localvqe-v1.4-aec-200K-f32.gguf"
)

// longestAnswer is how long yap-echo may take for one hop. The first one includes
// loading the models.
const longestAnswer = 5 * time.Second

// Folder is where yap-echo and its models are.
type Folder string

// DefaultFolder returns the folder that is installed with yap-man: see `make extension`.
func DefaultFolder() (Folder, error) {
	program, err := os.Executable()
	if err != nil {
		return "", err
	}
	return Folder(filepath.Join(filepath.Dir(program), "..", "echo")), nil
}

// Open starts yap-echo.
func (f Folder) Open() (Canceller, error) {
	path := func(name string) string { return filepath.Join(string(f), name) }
	return start(exec.Command(path("yap-echo-linux-"+runtime.GOARCH), path(strictModel), path(gentleModel))) //nolint:gosec // it is a part of yap-man
}

// program is a yap-echo that runs.
type program struct {
	command *exec.Cmd
	in      io.WriteCloser
	out     io.Reader
	answer  [2 * hop]byte
}

// start runs yap-echo with this command.
func start(command *exec.Cmd) (Canceller, error) {
	// It ends when its input does, but that may also be stuck.
	command.SysProcAttr = &syscall.SysProcAttr{Pdeathsig: syscall.SIGTERM}
	in, err := command.StdinPipe()
	if err != nil {
		return nil, err
	}
	out, err := command.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := command.Start(); err != nil {
		return nil, err
	}
	return &program{command: command, in: in, out: out}, nil
}

// Cancel has yap-echo clean one hop.
func (p *program) Cancel(heard, played []byte) (audio.Piece, error) {
	stuck := time.AfterFunc(longestAnswer, func() { _ = p.command.Process.Kill() })
	defer stuck.Stop()
	_, writeErr := p.in.Write(append(append(make([]byte, 0, 2*hop), heard...), played...))
	if _, err := io.ReadFull(p.out, p.answer[:]); err != nil {
		return audio.Piece{}, fmt.Errorf("yap-echo stopped: %w", errors.Join(writeErr, err))
	}
	return audio.Piece{Voice: p.answer[:hop], Sound: p.answer[hop:], IsCleaned: true}, nil
}

// Close stops yap-echo.
func (p *program) Close() {
	_ = p.in.Close()
	_ = p.command.Process.Kill()
	_ = p.command.Wait()
}
