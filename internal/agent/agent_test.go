package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/png"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// fakePi is a Harness that the test plays.
type fakePi struct {
	sent   chan map[string]any
	events chan string
}

// Send records a command, as Pi would read it.
func (f *fakePi) Send(command any) error {
	data, err := json.Marshal(command)
	if err != nil {
		return err
	}
	var decoded map[string]any
	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}
	f.sent <- decoded
	return nil
}

// Receive returns the next event of the test.
func (f *fakePi) Receive(event any) error {
	line, ok := <-f.events
	if !ok {
		return io.EOF
	}
	return json.Unmarshal([]byte(line), event)
}

// newFakePi returns one that has not reported anything.
func newFakePi() *fakePi {
	return &fakePi{sent: make(chan map[string]any, 16), events: make(chan string)}
}

// desk is the desktop's side of an Agent, and that of the two Pis.
type desk struct {
	t *testing.T
	// pi is the one with the hands.
	pi, thinker *fakePi
	commands    chan Command
	events      *json.Decoder
	ended       chan error
}

// start runs an Agent between the test and the test.
func start(t *testing.T) *desk {
	t.Helper()
	out, in := io.Pipe()
	d := &desk{
		t:        t,
		pi:       newFakePi(),
		thinker:  newFakePi(),
		commands: make(chan Command),
		events:   json.NewDecoder(out),
		ended:    make(chan error, 1),
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	t.Cleanup(cancel)
	// So that nothing waits forever for an event that does not come.
	context.AfterFunc(ctx, func() { _ = out.Close() })
	go func() {
		d.ended <- New(d.pi, d.thinker, NewEmitter(in)).Run(ctx, d.commands)
		_ = in.Close()
	}()
	return d
}

// sends checks what the hands are sent next, by the values of some of its fields.
func (d *desk) sends(want map[string]any) map[string]any {
	d.t.Helper()
	return d.sendsTo(d.pi, want)
}

// sendsTo checks what one of them is sent next.
func (d *desk) sendsTo(pi *fakePi, want map[string]any) map[string]any {
	d.t.Helper()
	select {
	case got := <-pi.sent:
		for key, value := range want {
			if got[key] != value {
				d.t.Fatalf("sent %v, want %v", got, want)
			}
		}
		return got
	case <-time.After(5 * time.Second):
		d.t.Fatalf("nothing was sent, want %v", want)
		return nil
	}
}

// sendsNothing checks that the hands are sent nothing for now.
func (d *desk) sendsNothing() {
	d.t.Helper()
	select {
	case got := <-d.pi.sent:
		d.t.Fatalf("sent %v", got)
	case <-time.After(20 * time.Millisecond):
	}
}

// happens has the hands report an event.
func (d *desk) happens(event string) {
	d.t.Helper()
	d.happensTo(d.pi, event)
}

// happensTo has one of them report an event.
func (d *desk) happensTo(pi *fakePi, event string) {
	d.t.Helper()
	select {
	case pi.events <- event:
	case err := <-d.ended:
		d.t.Fatalf("it ended before %s: %v", event, err)
	}
}

// shows checks the next event for the desktop.
func (d *desk) shows(want string) {
	d.t.Helper()
	var got json.RawMessage
	if err := d.events.Decode(&got); err != nil {
		d.t.Fatal(err)
	}
	if string(got) != want {
		d.t.Fatalf("got  %s\nwant %s", got, want)
	}
}

const accepted = `{"type": "response", "id": "request", "success": true}`

// TestPromptChoosesFirst sets the model, the effort and the rest before the prompt,
// one after the other, and only when they change.
func TestPromptChoosesFirst(t *testing.T) {
	d := start(t)
	choices := Choices{Model: "gpt-a", Effort: "low", Speed: "ultrafast", Shell: "off"}
	d.commands <- Command{Command: "prompt", Text: "Open it.", Choices: choices}
	d.sends(map[string]any{"type": "set_model", "provider": "openai", "modelId": "gpt-a"})
	d.sendsNothing()
	d.happens(accepted)
	d.sends(map[string]any{"type": "set_thinking_level", "level": "low"})
	d.happens(accepted)
	d.sends(map[string]any{"type": "prompt", "message": "/speed ultrafast"})
	d.happens(accepted)
	d.sends(map[string]any{"type": "prompt", "message": "/shell off"})
	d.happens(accepted)
	d.sends(map[string]any{"type": "prompt", "message": "Open it.", "streamingBehavior": "steer"})
	d.happens(accepted)
	choices.Model = "gpt-b"
	d.commands <- Command{Command: "prompt", Text: "Again.", Choices: choices}
	d.sends(map[string]any{"type": "set_model", "modelId": "gpt-b"})
	d.happens(accepted)
	d.sends(map[string]any{"type": "set_thinking_level", "level": "low"})
	d.happens(accepted)
	d.sends(map[string]any{"type": "prompt", "message": "Again."})
}

// TestPromptWithScreens sends pictures of the monitors along, and does without
// them if they are not there.
func TestPromptWithScreens(t *testing.T) {
	paths := []string{filepath.Join(t.TempDir(), "1.png"), filepath.Join(t.TempDir(), "2.png")}
	for _, path := range paths {
		var file bytes.Buffer
		if err := png.Encode(&file, image.NewGray(image.Rect(0, 0, 9, 9))); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, file.Bytes(), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	d := start(t)
	command := Command{Command: "prompt", Text: "Close that.", Screens: Screens{Text: "Two monitors.", Pictures: paths}}
	d.commands <- command
	got := d.sends(map[string]any{"type": "prompt", "message": "Close that.\n\n<screens>\nTwo monitors.\n</screens>"})
	images, _ := got["images"].([]any)
	if len(images) != 2 || images[0].(map[string]any)["type"] != "image" {
		t.Errorf("got %v", images)
	}
	d.happens(accepted)
	for _, path := range paths {
		if _, err := os.Stat(path); err == nil {
			t.Errorf("%s is still there", path)
		}
	}
	d.commands <- command
	if got := d.sends(map[string]any{"type": "prompt", "message": "Close that."}); got["images"] != nil {
		t.Errorf("got %v", got)
	}
}

// TestStop drops everything at once, by the button or by voice.
func TestStop(t *testing.T) {
	for _, command := range []Command{
		{Command: "stop"}, {Command: "prompt", Text: "Stop."}, {Command: "prompt", Text: "cancel that!"},
	} {
		d := start(t)
		d.commands <- Command{Command: "prompt", Text: "Stop the music.", Choices: Choices{Model: "gpt-a"}}
		d.sends(map[string]any{"type": "set_model"})
		d.commands <- command
		for _, pi := range []*fakePi{d.pi, d.thinker} {
			d.sendsTo(pi, map[string]any{"type": "clear_queue"})
			d.sendsTo(pi, map[string]any{"type": "abort"})
		}
		d.happens(accepted)
		d.sendsNothing()
	}
}

// TestStopForgetsChoices chooses again after a stop came before Pi knew of it all.
func TestStopForgetsChoices(t *testing.T) {
	d := start(t)
	prompt := Command{Command: "prompt", Text: "Hello.", Choices: Choices{Model: "gpt-a", Speed: "fast"}}
	d.commands <- prompt
	d.sends(map[string]any{"type": "set_model"})
	d.commands <- Command{Command: "stop"}
	d.sends(map[string]any{"type": "clear_queue"})
	d.sends(map[string]any{"type": "abort"})
	d.happens(accepted)
	d.commands <- prompt
	for _, want := range []map[string]any{{"type": "set_model"}, {"message": "/speed fast"}, {"message": "Hello."}} {
		d.sends(want)
		d.happens(accepted)
	}
}

// renewed is Pi's response once there is a new conversation.
const renewed = `{"type": "response", "id": "request", "command": "new_session", "success": true}`

// TestNewConversation drops the work in progress, and chooses everything again in
// the new conversation.
func TestNewConversation(t *testing.T) {
	d := start(t)
	choices := Choices{Model: "gpt-a", Shell: "on"}
	d.commands <- Command{Command: "prompt", Text: "Play a song.", Choices: choices}
	for _, want := range []map[string]any{{"type": "set_model"}, {"message": "/shell on"}, {"message": "Play a song."}} {
		d.sends(want)
		d.happens(accepted)
	}
	d.commands <- Command{Command: "new"}
	for _, pi := range []*fakePi{d.pi, d.thinker} {
		d.sendsTo(pi, map[string]any{"type": "clear_queue"})
		d.sendsTo(pi, map[string]any{"type": "abort"})
		d.sendsTo(pi, map[string]any{"type": "new_session"})
	}
	d.commands <- Command{Command: "prompt", Text: "Hello.", Choices: choices}
	d.sendsNothing()
	go func() { d.pi.events <- renewed }()
	d.shows(`{"event":"say","text":"New conversation"}`)
	for _, want := range []map[string]any{{"type": "set_model"}, {"message": "/shell on"}, {"message": "Hello."}} {
		d.sends(want)
		d.happens(accepted)
	}
	d.sendsNothing()
}

// TestNewConversationByTool waits until the model is done, and then says the rest
// of what the user asked for in the new conversation.
func TestNewConversationByTool(t *testing.T) {
	const asks = `{"type": "extension_ui_request", "id": "u1", "method": "input", "title": "yap-man:new-conversation", "placeholder": "{%s}"}`
	tests := []struct {
		name, request string
		isStopped     bool
		want          []map[string]any
	}{
		{"nothing else", ``, false, []map[string]any{{"type": "new_session"}}},
		{
			"and more", `\"request\": \"Open the mail.\"`, false,
			[]map[string]any{{"type": "new_session"}, {"type": "prompt", "message": "Open the mail."}},
		},
		{"stopped", ``, true, nil},
	}
	for _, tt := range tests {
		d := start(t)
		go func() {
			// The desktop shows it, but this is not about that.
			var event json.RawMessage
			for d.events.Decode(&event) == nil {
			}
		}()
		d.happens(strings.Replace(asks, "%s", tt.request, 1))
		if got := d.sends(map[string]any{"type": "extension_ui_response", "id": "u1"}); got["cancelled"] != nil {
			t.Errorf("%s: got %v", tt.name, got)
		}
		d.sendsNothing()
		if tt.isStopped {
			d.commands <- Command{Command: "stop"}
			d.sends(map[string]any{"type": "clear_queue"})
			d.sends(map[string]any{"type": "abort"})
		}
		d.happens(`{"type": "agent_settled"}`)
		for _, want := range tt.want {
			d.sends(want)
			d.happens(renewed)
		}
		d.sendsNothing()
	}
}

// TestStates turns what Pi does into what the desktop shows.
func TestStates(t *testing.T) {
	d := start(t)
	go func() {
		for _, event := range []string{
			`{"type": "agent_start"}`,
			`{"type": "turn_start"}`,
			`{"type": "message_update", "assistantMessageEvent": {"type": "thinking_start"}}`,
			`{"type": "tool_execution_start", "toolName": "bash", "args": {"command": "ls\n  -l"}}`,
			`{"type": "tool_execution_end", "toolName": "bash"}`,
			`{"type": "message_update", "assistantMessageEvent": {"type": "text_start"}}`,
			`{"type": "message_update", "assistantMessageEvent": {"type": "text_delta", "delta": "All "}}`,
			`{"type": "message_update", "assistantMessageEvent": {"type": "text_delta", "delta": "done."}}`,
			`{"type": "message_end", "message": {"role": "assistant", "stopReason": "stop"}}`,
			`{"type": "agent_settled"}`,
		} {
			d.pi.events <- event
		}
	}()
	d.shows(`{"event":"state","state":"thinking"}`)
	d.shows(`{"event":"state","state":"using","tool":"shell","label":"Running ls -l"}`)
	d.shows(`{"event":"state","state":"thinking"}`)
	d.shows(`{"event":"state","state":"answering"}`)
	d.shows(`{"event":"say","text":"All "}`)
	d.shows(`{"event":"say","text":"All done."}`)
	d.shows(`{"event":"state","state":"idle"}`)
}

// TestErrors shows only the errors that Pi did not get over, without their JSON.
func TestErrors(t *testing.T) {
	d := start(t)
	const failed = `{"type": "message_end", "message": {"role": "assistant", "stopReason": "error",
		"errorMessage": "OpenAI API error (429): {\"message\": \"You are out of requests.\"}"}}`
	go func() {
		for _, event := range []string{
			failed, `{"type": "auto_retry_start"}`, `{"type": "message_end", "message": {"role": "assistant"}}`, `{"type": "agent_settled"}`,
			failed, `{"type": "agent_settled"}`,
			`{"type": "response", "id": "request", "error": "Unknown model"}`,
		} {
			d.pi.events <- event
		}
	}()
	d.shows(`{"event":"state","state":"thinking"}`)
	d.shows(`{"event":"state","state":"idle"}`)
	d.shows(`{"event":"error","message":"You are out of requests."}`)
	d.shows(`{"event":"error","message":"Unknown model"}`)
}

// TestComputer passes a request of the computer tool on, and its result back.
func TestComputer(t *testing.T) {
	path := filepath.Join(t.TempDir(), "screen.png")
	// Noise is larger as PNG, and a plain picture is larger as JPEG.
	noisy := image.NewGray(image.Rect(0, 0, 200, 200))
	random := rand.New(rand.NewPCG(1, 2))
	for i := range noisy.Pix {
		noisy.Pix[i] = uint8(random.Uint32())
	}
	plain := image.NewGray(noisy.Rect)
	for want, screen := range map[string]image.Image{"image/jpeg": noisy, "image/png": plain} {
		var file bytes.Buffer
		if err := png.Encode(&file, screen); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, file.Bytes(), 0o600); err != nil {
			t.Fatal(err)
		}
		d := start(t)
		go func() {
			d.happens(`{"type": "extension_ui_request", "id": "7", "method": "input", "title": "yap-man:computer", "placeholder": "{\"actions\":[]}"}`)
		}()
		d.shows(`{"event":"act","id":"7","request":{"actions":[]}}`)
		d.commands <- Command{Command: "done", ID: "7", Result: Result{Text: "Monitor 1", Screenshot: path}}
		reply := d.sends(map[string]any{"type": "extension_ui_response", "id": "7"})
		var value struct {
			Text  string  `json:"text"`
			Image picture `json:"image"`
		}
		if err := json.Unmarshal([]byte(reply["value"].(string)), &value); err != nil {
			t.Fatal(err)
		}
		if value.Text != "Monitor 1" || value.Image.MimeType != want || len(value.Image.Data) == 0 {
			t.Errorf("got %q, %s, %d bytes, want %s", value.Text, value.Image.MimeType, len(value.Image.Data), want)
		}
		if _, err := os.Stat(path); err == nil {
			t.Error("the screenshot is still there")
		}
	}
}

// TestPresent passes a page or notes on, and what came of showing them back.
func TestPresent(t *testing.T) {
	for _, event := range []string{"present", "annotate"} {
		d := start(t)
		go func() {
			d.pi.events <- `{"type": "extension_ui_request", "id": "7", "method": "input", "title": "yap-man:` + event + `", "placeholder": "{\"html\":\"<p>Hi\"}"}`
		}()
		d.shows(`{"event":"` + event + `","id":"7","request":{"html":"\u003cp\u003eHi"}}`)
		d.commands <- Command{Command: "done", ID: "7", Result: Result{Text: "It shows."}}
		d.sends(map[string]any{"type": "extension_ui_response", "id": "7", "value": `{"text":"It shows."}`})
	}
}

// TestOtherRequests turns down what nobody can answer, or Pi would wait forever.
func TestOtherRequests(t *testing.T) {
	d := start(t)
	d.happens(`{"type": "extension_ui_request", "id": "8", "method": "notify", "message": "Hello"}`)
	d.happens(`{"type": "extension_ui_request", "id": "9", "method": "confirm", "title": "Sure?"}`)
	d.sends(map[string]any{"type": "extension_ui_response", "id": "9", "cancelled": true})
}

// TestEnds ends without an error with the desktop, and with one when Pi is gone.
func TestEnds(t *testing.T) {
	d := start(t)
	close(d.commands)
	if err := <-d.ended; err != nil {
		t.Error(err)
	}
	for _, first := range []func(*desk) *fakePi{
		func(d *desk) *fakePi { return d.pi },
		func(d *desk) *fakePi { return d.thinker },
	} {
		d = start(t)
		close(first(d).events)
		if err := <-d.ended; err == nil || !strings.Contains(err.Error(), "Pi ended") {
			t.Errorf("got %v", err)
		}
	}
}

// TestDescribe says in a few words what a tool does.
func TestDescribe(t *testing.T) {
	for _, test := range []struct {
		name, args string
		tool       Tool
		label      string
	}{
		{"computer", `{}`, Look, "Looking at the screen"},
		{"computer", `{"actions": [{"type": "wait"}, {"type": "open", "name": "Firefox"}]}`, App, "Opening Firefox"},
		{"computer", `{"actions": [{"type": "double_click"}]}`, Mouse, "Clicking"},
		{"computer", `{"actions": [{"type": "keys", "keys": "ctrl+l"}]}`, Keys, "Pressing ctrl+l"},
		{"computer", `{"actions": [{"type": "wait"}]}`, Wait, "Waiting"},
		{"read", `{"path": "/home/ben/notes.txt"}`, Read, "Reading notes.txt"},
		{"read", `{"path": "/home/ben/yap/skills/pdf/SKILL.md"}`, Read, "Using the skill pdf"},
		{"message", `{"text": "Hi"}`, Talk, "Passing on a message"},
		{"web_search", `{"query": "` + strings.Repeat("ä", 100) + `"}`, Web, "Searching the web: " + strings.Repeat("ä", 50) + "…"},
		{"present", `{"panels": [{"name": "a", "html": "<h1>Hi</h1>"}]}`, Present, "Preparing a page"},
		{"close_panels", `{}`, Present, "Closing panels"},
		{"annotate", `{"notes": [{"html": "Hi", "x": 1, "y": 2}]}`, Notes, "Adding notes"},
		{"annotate", `{"notes": []}`, Notes, "Removing the notes"},
		{"new_tool", `[1]`, Unknown, "Using new tool"},
	} {
		tool, label := describe(test.name, json.RawMessage(test.args))
		if tool != test.tool || label != test.label {
			t.Errorf("%s %s: got %s, %q", test.name, test.args, tool, label)
		}
	}
}

// TestReadCommands takes lines of any length, and refuses what is no command.
func TestReadCommands(t *testing.T) {
	commands := make(chan Command, 2)
	long := strings.Repeat("a", 200000)
	err := ReadCommands(strings.NewReader(`{"command": "prompt", "text": "`+long+`", "model": "gpt-a"}`+"\n"), commands)
	if got := <-commands; err != nil || got.Text != long || got.Model != "gpt-a" {
		t.Errorf("got %d letters, %q, %v", len(got.Text), got.Model, err)
	}
	if err := ReadCommands(strings.NewReader("nonsense\n"), make(chan Command, 1)); err == nil {
		t.Error("no error")
	}
}
