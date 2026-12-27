package agent

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"strings"

	"github.com/BenjaminBenetti/yap-man/internal/spoken"
)

// desktopRequests are the titles of the requests that our tools make for the
// desktop, and the events that they become. See internal/pi/extension.
var desktopRequests = map[string]string{
	"yap-man:computer": "act",
	"yap-man:present":  "present",
	"yap-man:annotate": "annotate",
}

// newConversation is the title of the request that the tool for a new conversation
// makes. It is for the Agent itself.
const newConversation = "yap-man:new-conversation"

// provider is what Pi calls OpenAI.
const provider = "openai"

// Harness is a running Pi.
type Harness interface {
	// Send sends it a command.
	Send(command any) error
	// Receive waits for its next event. It returns io.EOF when it has ended.
	Receive(event any) error
}

// Agent connects the desktop to a Harness. All its state belongs to the
// goroutine in Run.
type Agent struct {
	harness Harness
	emitter *Emitter

	// chosen is what Pi has been told to use.
	chosen Choices
	// requests wait for the one that Pi is working on, as it can take a later
	// one first otherwise.
	requests []request
	isAsking bool
	state    Event
	said     string
	// failure is why the last answer broke off; empty if it did not.
	failure string
	// opening is set once the model has asked for a new conversation, which starts
	// when it is done with this one. It is the first thing to say there, if any.
	opening *string
}

// request is a command to Pi that it answers with a response.
type request map[string]any

// New returns an Agent.
func New(harness Harness, emitter *Emitter) *Agent {
	return &Agent{harness: harness, emitter: emitter, state: Event{Event: "state", State: Idle}}
}

// Run passes commands and events on until commands is closed or ctx is done. It
// returns an error if Pi ends before that.
func (a *Agent) Run(ctx context.Context, commands <-chan Command) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	events := make(chan event)
	failed := make(chan error, 1)
	go func() { failed <- a.receive(ctx, events) }()
	for {
		var err error
		select {
		case <-ctx.Done():
			return nil
		case command, ok := <-commands:
			if !ok {
				return nil
			}
			err = a.carryOut(command)
		case event := <-events:
			err = a.handle(event)
		case err = <-failed:
			if errors.Is(err, io.EOF) {
				err = errors.New("Pi ended by itself") //nolint:staticcheck // it is a name
			}
		}
		if err != nil {
			return err
		}
	}
}

// receive passes on Pi's events until it ends.
func (a *Agent) receive(ctx context.Context, events chan<- event) error {
	for {
		var next event
		if err := a.harness.Receive(&next); err != nil {
			return err
		}
		select {
		case events <- next:
		case <-ctx.Done():
			return nil
		}
	}
}

// ===========================================
// From the desktop to Pi
// ===========================================

// carryOut runs one command of the desktop.
func (a *Agent) carryOut(command Command) error {
	switch command.Command {
	case "prompt":
		if spoken.IsStop(command.Text) {
			dropPictures(command.Screens.Pictures)
			return a.stop()
		}
		return a.prompt(command)
	case "stop":
		return a.stop()
	case "new":
		return errors.Join(a.stop(), a.startOver(""))
	case "done":
		return a.done(command.ID, command.Result)
	}
	return nil
}

// prompt passes on what the user said, after what they chose since the last time.
func (a *Agent) prompt(command Command) error {
	a.choose(command.Choices)
	// While Pi works, this reaches it after the tool that it is using now.
	next := request{"type": "prompt", "message": command.Text, "streamingBehavior": "steer"}
	// Without the pictures it can still look for itself.
	if pictures, err := takePictures(command.Screens.Pictures); err == nil && len(pictures) > 0 {
		next["message"] = command.Text + "\n\n<screens>\n" + command.Screens.Text + "\n</screens>"
		next["images"] = pictures
	}
	a.requests = append(a.requests, next)
	return a.sendNext()
}

// choose tells Pi what the user chose, as far as it does not know yet.
func (a *Agent) choose(choices Choices) {
	if model := choices.Model; model != "" && model != a.chosen.Model {
		a.requests = append(a.requests, request{"type": "set_model", "provider": provider, "modelId": model})
		// Another model can start with another effort.
		a.chosen.Effort = ""
	}
	if effort := choices.Effort; effort != "" && effort != a.chosen.Effort {
		a.requests = append(a.requests, request{"type": "set_thinking_level", "level": effort})
	}
	if speed := choices.Speed; speed != "" && speed != a.chosen.Speed {
		a.requests = append(a.requests, request{"type": "prompt", "message": "/speed " + speed})
	}
	if shell := choices.Shell; shell != "" && shell != a.chosen.Shell {
		a.requests = append(a.requests, request{"type": "prompt", "message": "/shell " + shell})
	}
	a.chosen = choices
}

// startOver has Pi begin a new conversation. What waits is said in that one, after
// opening if there is one.
func (a *Agent) startOver(opening string) error {
	a.opening = nil
	waiting, choices := a.requests, a.chosen
	// Pi does not take these along.
	a.chosen = Choices{}
	a.requests = []request{{"type": "new_session"}}
	a.choose(choices)
	if opening != "" {
		a.requests = append(a.requests, request{"type": "prompt", "message": opening, "streamingBehavior": "steer"})
	}
	a.requests = append(a.requests, waiting...)
	return a.sendNext()
}

// sendNext sends the first request that waits, unless Pi is working on one.
func (a *Agent) sendNext() error {
	if a.isAsking || len(a.requests) == 0 {
		return nil
	}
	next := a.requests[0]
	a.requests = a.requests[1:]
	a.isAsking = true
	next["id"] = "request"
	return a.harness.Send(next)
}

// stop has Pi drop everything, also what was said but not yet looked at.
func (a *Agent) stop() error {
	a.requests, a.opening = nil, nil
	return errors.Join(
		a.harness.Send(request{"type": "clear_queue"}),
		a.harness.Send(request{"type": "abort"}))
}

// reply is what a tool gets back for its request.
type reply struct {
	Text  string   `json:"text,omitempty"`
	Error string   `json:"error,omitempty"`
	Image *picture `json:"image,omitempty"`
}

// done tells a tool what came of its request.
func (a *Agent) done(id string, result Result) error {
	reply := reply{Text: result.Text, Error: result.Error}
	if result.Screenshot != "" {
		image, err := takePicture(result.Screenshot)
		if err != nil {
			reply.Error = "the screenshot could not be read: " + err.Error()
		}
		reply.Image = image
	}
	return a.reply(id, reply)
}

// reply answers a request of a tool.
func (a *Agent) reply(id string, reply reply) error {
	value, err := json.Marshal(reply)
	if err != nil {
		return err
	}
	return a.harness.Send(request{"type": "extension_ui_response", "id": id, "value": string(value)})
}

// ===========================================
// From Pi to the desktop
// ===========================================

// event is the part of Pi's events that matters here. All of them are in
// docs/json.md, which comes with Pi.
type event struct {
	Type string `json:"type"`
	ID   string `json:"id"`
	// With a response.
	Command string `json:"command"`
	Success bool   `json:"success"`
	Error   string `json:"error"`
	// With message_update.
	Update struct {
		Type  string `json:"type"`
		Delta string `json:"delta"`
	} `json:"assistantMessageEvent"`
	// With message_end it is an answer, and a text with some other events.
	Message json.RawMessage `json:"message"`
	// With tool_execution_start.
	ToolName string          `json:"toolName"`
	Args     json.RawMessage `json:"args"`
	// With extension_ui_request.
	Method      string `json:"method"`
	Title       string `json:"title"`
	Placeholder string `json:"placeholder"`
}

// answer is the part of a message that matters here.
type answer struct {
	Role         string `json:"role"`
	StopReason   string `json:"stopReason"`
	ErrorMessage string `json:"errorMessage"`
}

// handle acts on one event of Pi.
func (a *Agent) handle(event event) error {
	switch event.Type {
	case "response":
		return a.answered(event)
	case "agent_start", "tool_execution_end", "compaction_start", "auto_retry_start":
		a.show(Event{State: Thinking})
	case "message_update":
		a.update(event.Update.Type, event.Update.Delta)
	case "message_end":
		var message answer
		if err := json.Unmarshal(event.Message, &message); err != nil {
			return err
		}
		if message.Role == "assistant" {
			a.failure = ""
			if message.StopReason == "error" {
				a.failure = message.ErrorMessage
			}
		}
	case "tool_execution_start":
		tool, label := describe(event.ToolName, event.Args)
		a.show(Event{State: Using, Tool: tool, Label: label})
	case "agent_settled":
		if a.failure != "" {
			a.emitter.Emit(Event{Event: "error", Message: reason(a.failure)})
			a.failure = ""
		}
		a.show(Event{State: Idle})
		if a.opening != nil {
			return a.startOver(*a.opening)
		}
	case "extension_ui_request":
		return a.requested(event)
	}
	return nil
}

// answered goes on after a response to a request.
func (a *Agent) answered(event event) error {
	if event.ID != "request" {
		return nil
	}
	a.isAsking = false
	if !event.Success {
		a.emitter.Emit(Event{Event: "error", Message: reason(event.Error)})
		// So that it is tried again.
		a.chosen = Choices{}
	} else if event.Command == "new_session" {
		a.show(Event{State: Idle})
		a.emitter.Emit(Event{Event: "say", Text: "New conversation"})
	}
	return a.sendNext()
}

// update shows a piece of what the model is thinking or saying.
func (a *Agent) update(kind, delta string) {
	switch kind {
	case "thinking_start", "toolcall_start":
		a.show(Event{State: Thinking})
	case "text_start":
		a.said = ""
	case "text_delta":
		a.said += delta
		a.show(Event{State: Answering})
		a.emitter.Emit(Event{Event: "say", Text: a.said})
	}
}

// requested passes on a request of one of our tools. Pi waits for an answer to
// each request to the user, so all others are turned down.
func (a *Agent) requested(event event) error {
	if name, ok := desktopRequests[event.Title]; ok && event.Method == "input" {
		a.emitter.Emit(Event{Event: name, ID: event.ID, Request: json.RawMessage(event.Placeholder)})
		return nil
	}
	if event.Title == newConversation && event.Method == "input" {
		return a.prepareToStartOver(event)
	}
	switch event.Method {
	case "select", "confirm", "input", "editor":
		return a.harness.Send(request{"type": "extension_ui_response", "id": event.ID, "cancelled": true})
	}
	return nil
}

// prepareToStartOver notes that the model wants a new conversation, as the user
// asked. Pi has to be done with this one first.
func (a *Agent) prepareToStartOver(event event) error {
	var given struct {
		Request string `json:"request"`
	}
	if err := json.Unmarshal([]byte(event.Placeholder), &given); err != nil {
		return err
	}
	a.opening = &given.Request
	return a.reply(event.ID, reply{Text: "The new conversation starts now."})
}

// reason returns what an error of Pi says to people. OpenAI's come with the JSON
// that they were sent in.
func reason(failure string) string {
	start := strings.Index(failure, "{")
	if start < 0 {
		return failure
	}
	var details struct {
		Message string `json:"message"`
	}
	if json.Unmarshal([]byte(failure[start:]), &details) != nil || details.Message == "" {
		return failure
	}
	return details.Message
}

// show reports the state if it changed.
func (a *Agent) show(state Event) {
	state.Event = "state"
	if state.State == a.state.State && state.Tool == a.state.Tool && state.Label == a.state.Label {
		return
	}
	a.state = state
	a.emitter.Emit(state)
}
