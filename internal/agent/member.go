package agent

import (
	"encoding/json"
	"errors"
	"strings"
)

// provider is what Pi calls OpenAI.
const provider = "openai"

// Harness is a running Pi.
type Harness interface {
	// Send sends it a command.
	Send(command any) error
	// Receive waits for its next event. It returns io.EOF when it has ended.
	Receive(event any) error
}

// listener is told what a member does.
type listener struct {
	// onState hears what it does now, when that changed.
	onState func(Event)
	// onSay hears all of what it is saying, so far.
	onSay func(text string)
	// onRefuse hears why Pi did not do what it was told.
	onRefuse func(reason string)
	// onSettle hears that it is done: with its last words, or why it broke off.
	// Both are empty if it was stopped.
	onSettle func(answer, failure string) error
}

// member is one of the two agents: a Pi, what it was told to use, and what it is
// doing. All its state belongs to the goroutine in Agent.Run.
type member struct {
	harness  Harness
	listener listener

	// chosen is what Pi has been told to use.
	chosen Choices
	// requests wait for the one that Pi is working on, as it can take a later
	// one first otherwise.
	requests []request
	isAsking bool
	state    Event
	said     string
	// answer is its last message, and failure why that broke off. One of them is empty.
	answer, failure string
}

// request is a command to Pi that it answers with a response.
type request map[string]any

// newMember returns the member that harness runs.
func newMember(harness Harness, listener listener) *member {
	return &member{harness: harness, listener: listener, state: Event{State: Idle}}
}

// ===========================================
// To Pi
// ===========================================

// choose tells Pi what the user chose, as far as it does not know yet.
func (m *member) choose(choices Choices) error {
	if model := choices.Model; model != "" && model != m.chosen.Model {
		m.requests = append(m.requests, request{"type": "set_model", "provider": provider, "modelId": model})
		// Another model can start with another effort.
		m.chosen.Effort = ""
	}
	if effort := choices.Effort; effort != "" && effort != m.chosen.Effort {
		m.requests = append(m.requests, request{"type": "set_thinking_level", "level": effort})
	}
	if speed := choices.Speed; speed != "" && speed != m.chosen.Speed {
		m.requests = append(m.requests, request{"type": "prompt", "message": "/speed " + speed})
	}
	if shell := choices.Shell; shell != "" && shell != m.chosen.Shell {
		m.requests = append(m.requests, request{"type": "prompt", "message": "/shell " + shell})
	}
	m.chosen = choices
	return m.sendNext()
}

// prompt tells it something. While it works, that reaches it after the tool that
// it is using now.
func (m *member) prompt(text string, pictures []*picture) error {
	next := request{"type": "prompt", "message": text, "streamingBehavior": "steer"}
	if len(pictures) > 0 {
		next["images"] = pictures
	}
	m.requests = append(m.requests, next)
	return m.sendNext()
}

// startOver has Pi begin a new conversation. What waits is said in that one, after
// opening if there is one.
func (m *member) startOver(opening string) error {
	waiting, choices := m.requests, m.chosen
	// Pi does not take these along.
	m.chosen = Choices{}
	m.requests = []request{{"type": "new_session"}}
	if err := m.choose(choices); err != nil {
		return err
	}
	if opening != "" {
		if err := m.prompt(opening, nil); err != nil {
			return err
		}
	}
	m.requests = append(m.requests, waiting...)
	return m.sendNext()
}

// stop has Pi drop everything, also what it was told but did not look at yet.
func (m *member) stop() error {
	if len(m.requests) > 0 {
		// Some of them may be choices, which it does not know about then.
		m.chosen = Choices{}
	}
	m.requests, m.answer, m.failure = nil, "", ""
	return errors.Join(
		m.harness.Send(request{"type": "clear_queue"}),
		m.harness.Send(request{"type": "abort"}))
}

// sendNext sends the first request that waits, unless Pi is working on one.
func (m *member) sendNext() error {
	if m.isAsking || len(m.requests) == 0 {
		return nil
	}
	next := m.requests[0]
	m.requests = m.requests[1:]
	m.isAsking = true
	next["id"] = "request"
	return m.harness.Send(next)
}

// reply answers a request of one of its tools.
func (m *member) reply(id string, reply reply) error {
	value, err := json.Marshal(reply)
	if err != nil {
		return err
	}
	return m.harness.Send(request{"type": "extension_ui_response", "id": id, "value": string(value)})
}

// decline turns down a request that nobody can answer. Pi would wait forever.
func (m *member) decline(id string) error {
	return m.harness.Send(request{"type": "extension_ui_response", "id": id, "cancelled": true})
}

// ===========================================
// From Pi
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
	// Content is a list for the messages of a model, and can be a text for others.
	Content json.RawMessage `json:"content"`
}

// words returns what the message says, without its thoughts and calls.
func (a answer) words() string {
	var parts []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	}
	if json.Unmarshal(a.Content, &parts) != nil {
		return ""
	}
	var words []string
	for _, part := range parts {
		if part.Type == "text" {
			words = append(words, part.Text)
		}
	}
	return strings.TrimSpace(strings.Join(words, "\n"))
}

// isBusy reports whether it is working on something.
func (m *member) isBusy() bool {
	return m.state.State != Idle
}

// follow keeps up with what Pi reports, apart from the requests of its tools.
func (m *member) follow(event event) error {
	switch event.Type {
	case "response":
		return m.answered(event)
	case "agent_start", "tool_execution_end", "compaction_start", "auto_retry_start":
		m.show(Event{State: Thinking})
	case "message_update":
		m.update(event.Update.Type, event.Update.Delta)
	case "message_end":
		return m.finish(event.Message)
	case "tool_execution_start":
		tool, label := describe(event.ToolName, event.Args)
		m.show(Event{State: Using, Tool: tool, Label: label})
	case "agent_settled":
		answer, failure := m.answer, m.failure
		m.answer, m.failure = "", ""
		err := m.listener.onSettle(answer, failure)
		m.show(Event{State: Idle})
		return err
	}
	return nil
}

// answered goes on after a response to a request.
func (m *member) answered(event event) error {
	if event.ID != "request" {
		return nil
	}
	m.isAsking = false
	if !event.Success {
		m.listener.onRefuse(reason(event.Error))
		// So that it is tried again.
		m.chosen = Choices{}
	} else if event.Command == "new_session" {
		m.show(Event{State: Idle})
	}
	return m.sendNext()
}

// update shows a piece of what the model is thinking or saying.
func (m *member) update(kind, delta string) {
	switch kind {
	case "thinking_start", "toolcall_start":
		m.show(Event{State: Thinking})
	case "text_start":
		m.said = ""
	case "text_delta":
		m.said += delta
		m.show(Event{State: Answering})
		m.listener.onSay(m.said)
	}
}

// finish notes how a message ended.
func (m *member) finish(message json.RawMessage) error {
	var ended answer
	if err := json.Unmarshal(message, &ended); err != nil {
		return err
	}
	if ended.Role != "assistant" {
		return nil
	}
	m.answer, m.failure = "", ""
	switch ended.StopReason {
	case "error":
		m.failure = reason(ended.ErrorMessage)
	case "stop", "length":
		m.answer = ended.words()
	}
	return nil
}

// show reports the state if it changed.
func (m *member) show(state Event) {
	if state.State == m.state.State && state.Tool == m.state.Tool && state.Label == m.state.Label {
		return
	}
	m.state = state
	m.listener.onState(state)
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
