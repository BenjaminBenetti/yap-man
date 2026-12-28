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

	"github.com/BenjaminBenetti/yap-man/internal/wording"
)

// longestLine is how long a command can be. It may have a text in it.
const longestLine = 1 << 20

// Mode is how a recording ends.
type Mode string

const (
	// Hold records until the stop command: the key is let go.
	Hold Mode = "hold"
	// HandsFree listens until the stop command, and turns each thing that is
	// said into a text of its own.
	HandsFree Mode = "hands-free"
	// Edit listens for one thing that is said, which is how to change the text that
	// comes with a text command.
	Edit Mode = "edit"
)

// hasTurns reports whether a recording in this mode listens for when someone is
// done talking.
func (m Mode) hasTurns() bool {
	return m != Hold
}

// Command is one line from the desktop.
type Command struct {
	// Command is "start", "text", "pace", "echo", "stop", "discard" or "cancel". stop
	// keeps what was said, discard drops it, and cancel drops the texts that are on
	// their way too. text has the text to change; the recording is started before it is
	// there, so that the first word is not missed. pace and echo change Pace and
	// CancelEcho of the recording in progress.
	Command string `json:"command"`
	// Mode is for start. A hold interrupts hands-free mode, which goes on after it. With
	// stop, only a recording in this mode stops.
	Mode Mode `json:"mode,omitempty"`
	// Style is how close the text stays to the words: tidy if left out. For start.
	Style wording.Style `json:"style,omitempty"`
	// Pace is how long to wait for more after a pause, in hands-free mode: 1 is as long
	// as usual, which is also what leaving it out means. For start and pace.
	Pace float64 `json:"pace,omitempty"`
	// CancelEcho takes what the computer plays out of what the microphone hears, unless
	// the mode is Edit. For start and echo; echo is only about hands-free mode, as a hold
	// is over soon.
	CancelEcho bool `json:"cancelEcho,omitempty"`
	// Text is for text.
	Text string `json:"text,omitempty"`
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
	// Event is "state", "level", "draft", "text", "edited", "dropped" or "error".
	Event string `json:"event"`
	// ID tells the things that are said apart. Each has any number of drafts,
	// and then either a text, an edited or a dropped event.
	ID    int   `json:"id,omitempty"`
	State State `json:"state,omitempty"`
	// Talking is whether someone is speaking right now; with a level.
	Talking bool `json:"talking,omitempty"`
	// Level is how loud the microphone is, from 0 to 1.
	Level float64 `json:"level,omitempty"`
	// Text is what to put in the focused app; with a draft, the words so far; with
	// edited, what to put in place of the text that was to be changed.
	Text string `json:"text,omitempty"`
	// Final is set on a draft when nothing more is said, and the text is next.
	Final bool `json:"final,omitempty"`
	// Submit is set if it was said in hands-free mode, which asks for Enter to be pressed
	// after the text; with a text or a draft.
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
	lines.Buffer(nil, longestLine)
	for lines.Scan() {
		var command Command
		if err := json.Unmarshal(lines.Bytes(), &command); err != nil {
			return fmt.Errorf("reading a command: %w", err)
		}
		commands <- command
	}
	return lines.Err()
}
