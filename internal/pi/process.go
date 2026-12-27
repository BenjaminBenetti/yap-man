package pi

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os/exec"
	"path/filepath"
	"sync"
)

// tools are those of Pi that are not on by themselves. The ones of the
// extension, and read, bash, edit and write, are.
const tools = "+grep,+find,+ls,+codemode"

// Process is a running Pi, which is sent commands and reports events. Both are
// in docs/rpc.md and docs/json.md, which come with Pi.
type Process struct {
	command *exec.Cmd
	events  *bufio.Reader

	mu    sync.Mutex
	input io.WriteCloser
}

// Start runs Pi in the folder dir, and goes on with the last conversation. What
// goes wrong in it is written to log.
func (h Home) Start(ctx context.Context, dir string, log io.Writer) (*Process, error) {
	conversation, err := h.conversation()
	if err != nil {
		return nil, err
	}
	return h.start(ctx, dir, log, conversation...)
}

// start runs Pi with args, which say what to do with the conversation.
func (h Home) start(ctx context.Context, dir string, log io.Writer, args ...string) (*Process, error) {
	if err := h.writeExtension(); err != nil {
		return nil, err
	}
	command := h.command(ctx, append(args, "--mode", "rpc",
		// Only what yap-man brings, not what happens to be in the folder.
		"--no-context-files", "--no-skills", "--no-prompt-templates", "--no-approve", "--no-mcp",
		"--extension", filepath.Join(h.extensionDir(), "index.js"),
		"--system-prompt", filepath.Join(h.extensionDir(), "instructions.md"),
		"--tools", tools)...)
	command.Dir = dir
	command.Stderr = log
	input, err := command.StdinPipe()
	if err != nil {
		return nil, err
	}
	output, err := command.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := command.Start(); err != nil {
		return nil, setUpError(err)
	}
	return &Process{command: command, events: bufio.NewReaderSize(output, 1<<16), input: input}, nil
}

// Send sends a command, as JSON on one line.
func (p *Process) Send(command any) error {
	line, err := json.Marshal(command)
	if err != nil {
		return err
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	_, err = p.input.Write(append(line, '\n'))
	return err
}

// Receive waits for the next event and decodes it into event. It returns io.EOF
// when Pi has ended. Events can be long, as they hold pictures.
func (p *Process) Receive(event any) error {
	line, err := p.events.ReadBytes('\n')
	if err != nil {
		return err
	}
	return json.Unmarshal(line, event)
}

// Close has Pi stop and waits until it has.
func (p *Process) Close() error {
	p.mu.Lock()
	err := p.input.Close()
	p.mu.Unlock()
	var exit *exec.ExitError
	if wait := p.command.Wait(); wait != nil && !errors.As(wait, &exit) {
		err = errors.Join(err, wait)
	}
	return err
}
