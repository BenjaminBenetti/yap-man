// Package agent lets the desktop talk to two agents, and those to each other. Each
// is a Pi with a model and tools of its own. The hands are quick: they talk to the
// user and use the desktop. The thinker does what takes longer: it works with files,
// commands, skills and MCP servers.
//
//	GNOME extension            yap-man                   two times Pi
//	  prompt, stop,
//	  new           ─────────►  Agent  ── commands ──►  hands
//	  state, say    ◄─────────    │    ◄── events ────
//	  act, present,               │
//	  annotate      ◄─────────    │    ◄── request ───  a tool of theirs
//	  done          ─────────►    │    ── result ────►
//	                              │                     hands
//	                              │     messages, files  ▲ │
//	                              │                      │ ▼
//	  thinker       ◄─────────    └─── ◄── events ────  thinker
//
// The desktop does what the tools of the hands ask for, because only GNOME itself can
// take pictures of the screen, move the mouse and put something on top of the apps.
//
// Neither waits for the other: a message comes in like something that the user says.
// The last words of the thinker are one too.
package agent

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sync"
)

// Choices are what the user chose in the settings. An empty one leaves it to Pi.
type Choices struct {
	Model  string `json:"model,omitempty"`
	Effort string `json:"effort,omitempty"`
	Speed  string `json:"speed,omitempty"`
	// Shell is whether it can run commands: "on" or "off". The hands never can.
	Shell string `json:"shell,omitempty"`
}

// Command is one line from the desktop.
type Command struct {
	// Command is "prompt", "stop", "done", or "new" for a new conversation.
	Command string `json:"command"`
	// Text is what the user said; with a prompt.
	Text string `json:"text,omitempty"`
	// Choices are those for the hands, and Thinker has those for the thinker.
	Choices
	Thinker Choices `json:"thinker"`
	// Screens are what the user saw when they said it.
	Screens Screens `json:"screens"`
	// ID is that of the act, present or annotate event that is done.
	ID string `json:"id,omitempty"`
	// Result is how that went.
	Result Result `json:"result"`
}

// Screens are pictures of the monitors.
type Screens struct {
	// Text says what they are of, for the model.
	Text string `json:"text,omitempty"`
	// Pictures are the paths of PNG files, which are deleted once they are read.
	Pictures []string `json:"pictures,omitempty"`
}

// Result is what came of an act, present or annotate event.
type Result struct {
	// Text says what is on the screen now, for the model.
	Text string `json:"text,omitempty"`
	// Error is what did not work.
	Error string `json:"error,omitempty"`
	// Screenshot is the path of a PNG file, which is deleted once it is read.
	Screenshot string `json:"screenshot,omitempty"`
}

// State is what an agent is doing, for the desktop to show.
type State string

// The states.
const (
	Idle      State = "idle"
	Thinking  State = "thinking"
	Using     State = "using"
	Answering State = "answering"
)

// Event is one line to the desktop.
type Event struct {
	// Event is "state" or "thinker" for what the hands or the thinker do now, or
	// "say", "act", "present", "annotate" or "error".
	Event string `json:"event"`
	State State  `json:"state,omitempty"`
	// Tool is what kind of tool is in use, and Label says what for.
	Tool  Tool   `json:"tool,omitempty"`
	Label string `json:"label,omitempty"`
	// Text is all of what the hands are saying, so far.
	Text string `json:"text,omitempty"`
	// ID is for the done command, and Request is what the tool was given.
	ID      string          `json:"id,omitempty"`
	Request json.RawMessage `json:"request,omitempty"`
	// Message says what went wrong, worded for the user.
	Message string `json:"message,omitempty"`
	// SetUp is set on an error that only the settings can fix.
	SetUp bool `json:"setUp,omitempty"`
}

// Emitter writes events as JSON lines. It is safe for concurrent use.
type Emitter struct {
	mu  sync.Mutex
	out *json.Encoder
}

// NewEmitter returns an Emitter that writes to out.
func NewEmitter(out io.Writer) *Emitter {
	return &Emitter{out: json.NewEncoder(out)}
}

// Emit writes one event.
func (e *Emitter) Emit(event Event) {
	e.mu.Lock()
	defer e.mu.Unlock()
	_ = e.out.Encode(event)
}

// ReadCommands passes each command in in to commands, and closes it when in
// ends. A line that is not a command is an error.
func ReadCommands(in io.Reader, commands chan<- Command) error {
	defer close(commands)
	for lines := bufio.NewReader(in); ; {
		line, err := lines.ReadBytes('\n')
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		var command Command
		if err := json.Unmarshal(line, &command); err != nil {
			return fmt.Errorf("reading a command: %w", err)
		}
		commands <- command
	}
}
