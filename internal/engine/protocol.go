// Package engine runs dictations for the desktop: it records, decides when
// someone is done, has the server turn speech into text and hands that back.
//
// The GNOME extension starts it and talks to it in JSON lines: commands on its
// input, events on its output.
package engine

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"sync"
)

// Mode is how a recording ends.
type Mode string

const (
	// Hold records until the stop command: the key is let go.
	Hold Mode = "hold"
	// HandsFree listens until the stop command, and turns each thing that is
	// said into a text of its own.
	HandsFree Mode = "hands-free"
)

// Command is one line from the desktop.
type Command struct {
	// Command is "start", "stop" or "cancel". stop keeps what was said, and
	// cancel drops it.
	Command string `json:"command"`
	// Mode is for start.
	Mode Mode `json:"mode,omitempty"`
	// Raw asks for the text as recognized, without tidying. For start.
	Raw bool `json:"raw,omitempty"`
}

// State is what the engine is doing, for the desktop to show.
type State string

// The states. In hands-free mode the engine listens on while it works on what
// was said before; Listening then wins.
const (
	Idle      State = "idle"
	Listening State = "listening"
	Working   State = "working"
)

// Event is one line to the desktop. Exactly one of the pointer fields and State
// is set, as named by Event.
type Event struct {
	// Event is "state", "level", "text" or "error".
	Event string `json:"event"`
	State State  `json:"state,omitempty"`
	// Talking is whether someone is speaking right now; with a level.
	Talking bool `json:"talking,omitempty"`
	// Level is how loud the microphone is, from 0 to 1.
	Level float64 `json:"level,omitempty"`
	// Text is what to put in the focused app.
	Text string `json:"text,omitempty"`
	// Submit asks for Enter to be pressed after the text.
	Submit bool `json:"submit,omitempty"`
	// Message says what went wrong, worded for the person dictating.
	Message string `json:"message,omitempty"`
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
	lines := bufio.NewScanner(in)
	for lines.Scan() {
		var command Command
		if err := json.Unmarshal(lines.Bytes(), &command); err != nil {
			return fmt.Errorf("reading a command: %w", err)
		}
		commands <- command
	}
	return lines.Err()
}
