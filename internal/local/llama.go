package local

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/BenjaminBenetti/yap-man/internal/openai"
)

const (
	// startTimeout is how long a model may take to load, from a slow disk too.
	startTimeout = 3 * time.Minute
	// startCheck is how often to look whether it has.
	startCheck = 30 * time.Millisecond
	// stopTimeout is how long the program may take to end by itself.
	stopTimeout = 5 * time.Second
)

// Each program that runs has a folder with a socket.
const (
	socketDir  = "yap-man-llama-"
	socketName = "llama.sock"
)

// always is how llama.cpp's server is run with any model: one request at a time,
// on one graphics card, without its web page and without the internet. It says
// only what goes wrong, and never what was dictated.
var always = []string{"--parallel", "1", "--split-mode", "none", "--no-ui", "--offline", "--log-verbosity", "1"}

// mostThreads is where more of them stop helping: the memory is the limit then.
const mostThreads = 8

// sharing keeps the two programs out of each other's way on the processor. They
// start at the same time, and if each took every core, and held on to it while it
// waits, both would take several times as long.
func sharing(cpus int) []string {
	return []string{"--threads", strconv.Itoa(min(mostThreads, (cpus+1)/2)), "--poll", "0"}
}

// onProcessor keeps everything off the graphics card.
var onProcessor = []string{"--device", "none", "--no-mmproj-offload"}

// llama is llama.cpp's server, running with one model. It is asked through a
// socket in a folder that only the user can open, not over the network.
type llama struct {
	*http.Transport
	command *exec.Cmd
	ended   chan struct{}
	said    *complaint
}

// startLlama runs the program with a model, and returns once warm has gone well.
// It uses the graphics card if there is one that can do it, and the processor if
// not, such as when a game has taken all of the card's memory.
func startLlama(path string, args []string, warm func(ctx context.Context, api *openai.Client) error) (program, error) {
	ready, err := tryLlama(path, args, warm)
	if err != nil && !errors.Is(err, ErrNotInstalled) {
		ready, err = tryLlama(path, slices.Concat(args, onProcessor), warm)
	}
	if err != nil {
		return nil, err
	}
	return ready, nil
}

// tryLlama is startLlama for one way to run the program.
func tryLlama(path string, args []string, warm func(ctx context.Context, api *openai.Client) error) (*llama, error) {
	started, err := runLlama(path, args)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), startTimeout)
	defer cancel()
	err = started.waitUntilUp(ctx)
	if err == nil {
		err = warm(ctx, openai.NewClient(address, "", &http.Client{Transport: started}))
	}
	if err != nil {
		started.Stop()
		if line := started.said.String(); line != "" {
			err = errors.New(line)
		}
		return nil, fmt.Errorf("Local AI cannot start: %w", err) //nolint:staticcheck // it is shown to people as it is
	}
	return started, nil
}

// runLlama starts the program. It ends when yap-man does.
func runLlama(path string, args []string) (*llama, error) {
	parent := os.Getenv("XDG_RUNTIME_DIR")
	sweep(parent)
	dir, err := os.MkdirTemp(parent, socketDir)
	if err != nil {
		return nil, err
	}
	socket := filepath.Join(dir, socketName)
	command := exec.Command(path, slices.Concat(always, sharing(runtime.NumCPU()), []string{"--host", socket}, args)...) //nolint:gosec // it is the program from Install
	started := &llama{
		Transport: &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, "unix", socket)
		}},
		command: command,
		ended:   make(chan struct{}),
		said:    &complaint{},
	}
	command.Stderr = started.said
	command.Env = withoutLlama(os.Environ())
	command.SysProcAttr = &syscall.SysProcAttr{Pdeathsig: syscall.SIGTERM}
	if err := command.Start(); err != nil {
		_ = os.RemoveAll(dir)
		if errors.Is(err, os.ErrNotExist) {
			return nil, ErrNotInstalled
		}
		return nil, err
	}
	go func() {
		_ = command.Wait()
		_ = os.RemoveAll(dir)
		close(started.ended)
	}()
	return started, nil
}

// sweep deletes the sockets that nobody listens to: when yap-man is killed, it
// cannot clean up behind itself.
func sweep(parent string) {
	if parent == "" {
		return
	}
	sockets, _ := filepath.Glob(filepath.Join(parent, socketDir+"*", socketName))
	for _, socket := range sockets {
		connection, err := net.Dial("unix", socket) //nolint:noctx // it is on this computer, and answers at once
		if err == nil {
			_ = connection.Close()
		} else if errors.Is(err, syscall.ECONNREFUSED) {
			_ = os.RemoveAll(filepath.Dir(socket))
		}
	}
}

// withoutLlama leaves out the variables that llama.cpp takes settings from: they
// are for another one that the user may have.
func withoutLlama(environment []string) []string {
	var kept []string
	for _, variable := range environment {
		if !strings.HasPrefix(variable, "LLAMA_") {
			kept = append(kept, variable)
		}
	}
	return kept
}

// waitUntilUp returns once the model is loaded, or why it will not be.
func (l *llama) waitUntilUp(ctx context.Context) error {
	client := &http.Client{Transport: l}
	for {
		request, err := http.NewRequestWithContext(ctx, http.MethodGet, address+"/health", nil)
		if err != nil {
			return err
		}
		if reply, err := client.Do(request); err == nil {
			_ = reply.Body.Close()
			if reply.StatusCode == http.StatusOK {
				return nil
			}
		}
		select {
		case <-l.ended:
			return errors.New("llama.cpp ended without a word")
		case <-ctx.Done():
			return errors.New("the model took too long to load")
		case <-time.After(startCheck):
		}
	}
}

// Ended is closed once the program is no longer running.
func (l *llama) Ended() <-chan struct{} {
	return l.ended
}

// Stop ends the program and waits until it is gone.
func (l *llama) Stop() {
	l.CloseIdleConnections()
	_ = l.command.Process.Signal(syscall.SIGTERM)
	select {
	case <-l.ended:
	case <-time.After(stopTimeout):
		_ = l.command.Process.Kill()
		<-l.ended
	}
}

// complaint keeps the first complaint in what a program prints. What follows it is
// mostly about giving up.
type complaint struct {
	mu   sync.Mutex
	text []byte
}

// Write takes in what is printed.
func (c *complaint) Write(data []byte) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.text) < 4096 {
		c.text = append(c.text, data...)
	}
	return len(data), nil
}

// String returns the first line, without the time and the level before it.
func (c *complaint) String() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	line, _, _ := bytes.Cut(bytes.TrimSpace(c.text), []byte("\n"))
	if _, message, ok := bytes.Cut(line, []byte(" E ")); ok {
		line = message
	}
	return string(bytes.TrimSpace(line))
}
