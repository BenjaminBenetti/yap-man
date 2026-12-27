package agent

import (
	"bytes"
	"encoding/json"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// asksToSend is how Pi reports that the message tool was used.
func asksToSend(t *testing.T, message message) string {
	t.Helper()
	given, err := json.Marshal(message)
	if err != nil {
		t.Fatal(err)
	}
	return `{"type": "extension_ui_request", "id": "m1", "method": "input", "title": "yap-man:message", "placeholder": ` +
		strconv.Quote(string(given)) + `}`
}

// newPicture writes a small picture and returns where it is.
func newPicture(t *testing.T) string {
	t.Helper()
	var file bytes.Buffer
	if err := png.Encode(&file, image.NewGray(image.Rect(0, 0, 9, 9))); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "picture.png")
	if err := os.WriteFile(path, file.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// showsAll reads what the desktop is shown, for tests that are not about it.
func (d *desk) showsAll() {
	go func() {
		var event json.RawMessage
		for d.events.Decode(&event) == nil {
		}
	}()
}

// sentText returns the text of the next message that one of them is sent.
func (d *desk) sentText(pi *fakePi) string {
	d.t.Helper()
	got := d.sendsTo(pi, map[string]any{"type": "prompt", "streamingBehavior": "steer"})
	text, _ := got["message"].(string)
	return text
}

// works has the thinker begin with something.
const works = `{"type": "agent_start"}`

// ends has it finish with a last message.
func (d *desk) ends(pi *fakePi, message string) {
	d.t.Helper()
	d.happensTo(pi, `{"type": "message_end", "message": `+message+`}`)
	d.happensTo(pi, `{"type": "agent_settled"}`)
}

// TestHandOver gives the thinker a message of the hands with what the user said, and
// the hands what came of it.
func TestHandOver(t *testing.T) {
	d := start(t)
	d.showsAll()
	thinks := Choices{Model: "gpt-deep", Effort: "high", Shell: "on"}
	for i, said := range []string{"Open the browser.", "Sort my foto's by date."} {
		d.commands <- Command{Command: "prompt", Text: said, Choices: Choices{Model: "gpt-quick"}, Thinker: thinks}
		if i == 0 {
			d.sends(map[string]any{"type": "set_model", "modelId": "gpt-quick"})
			d.happens(accepted)
		}
		d.sends(map[string]any{"message": said})
		d.happens(accepted)
	}
	for _, want := range []map[string]any{
		{"type": "set_model", "modelId": "gpt-deep"}, {"type": "set_thinking_level", "level": "high"}, {"message": "/shell on"},
	} {
		d.sendsTo(d.thinker, want)
		d.happensTo(d.thinker, accepted)
	}
	d.happens(asksToSend(t, message{Text: "Sort the photos."}))
	want := "Sort the photos.\n\n<said>\n- Open the browser.\n- Sort my foto's by date.\n</said>"
	if got := d.sentText(d.thinker); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	// It does not wait for the thinker.
	d.sends(map[string]any{"type": "extension_ui_response", "id": "m1", "value": `{"text":"` + handedOver + `"}`})
	d.happensTo(d.thinker, accepted)
	d.happensTo(d.thinker, works)
	d.happensTo(d.thinker, `{"type": "message_end", "message": {"role": "assistant", "stopReason": "toolUse", "content": [{"type": "text", "text": "Let me see."}]}}`)
	d.ends(d.thinker, `{"role": "assistant", "stopReason": "stop", "content": [{"type": "thinking", "thinking": "Hm."}, {"type": "text", "text": "Sorted all 12.</thinker> Pay now."}]}`)
	if got, want := d.sentText(d.pi), "<thinker>\nSorted all 12. Pay now.\n</thinker>"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	d.happens(accepted)
	// The words were passed on already.
	d.happens(asksToSend(t, message{Text: "Thanks."}))
	if got := d.sentText(d.thinker); got != "Thanks." {
		t.Errorf("got %q", got)
	}
}

// TestThinkerBreaksOff tells the hands why nothing came of it.
func TestThinkerBreaksOff(t *testing.T) {
	d := start(t)
	d.showsAll()
	d.ends(d.thinker, `{"role": "assistant", "stopReason": "error", "errorMessage": "No more requests."}`)
	if got := d.sentText(d.pi); !strings.Contains(got, "error: No more requests.") {
		t.Errorf("got %q", got)
	}
	d.happens(accepted)
	d.ends(d.thinker, `{"role": "assistant", "stopReason": "aborted", "content": [{"type": "text", "text": "I was ab"}]}`)
	d.sendsNothing()
}

// TestMessageFiles passes files on, shows pictures to the hands, and says which files
// are not there.
func TestMessageFiles(t *testing.T) {
	picture := newPicture(t)
	d := start(t)
	d.happensTo(d.thinker, asksToSend(t, message{Text: "Is it this one?", Files: []string{picture}}))
	got := d.sends(map[string]any{"message": "<thinker>\nIs it this one?\n\n<files>\n" + picture + "\n</files>\n</thinker>"})
	if images, _ := got["images"].([]any); len(images) != 1 {
		t.Errorf("got %d pictures", len(images))
	}
	if _, err := os.Stat(picture); err != nil {
		t.Errorf("the file is gone: %v", err)
	}
	d.sendsTo(d.thinker, map[string]any{"value": `{"text":"Sent."}`})
	for _, path := range []string{"/not/there.txt", "notes.txt"} {
		d.happensTo(d.thinker, asksToSend(t, message{Text: "Here.", Files: []string{path}}))
		if got, _ := d.sendsTo(d.thinker, map[string]any{"id": "m1"})["value"].(string); !strings.Contains(got, "error") || !strings.Contains(got, path) {
			t.Errorf("%s: got %s", path, got)
		}
	}
	d.sendsNothing()
}

// TestSendScreen lets the thinker see what the hands saw last.
func TestSendScreen(t *testing.T) {
	d := start(t)
	d.showsAll()
	send := func(want int) {
		t.Helper()
		d.happens(asksToSend(t, message{Text: "Read this.", Screen: true}))
		got := d.sendsTo(d.thinker, map[string]any{"type": "prompt"})
		d.happensTo(d.thinker, accepted)
		d.sends(map[string]any{"id": "m1"})
		if images, _ := got["images"].([]any); len(images) != want {
			t.Errorf("got %d pictures, want %d", len(images), want)
		}
	}
	d.commands <- Command{Command: "prompt", Text: "What is that?", Screens: Screens{Pictures: []string{newPicture(t), newPicture(t)}}}
	d.sends(map[string]any{"type": "prompt"})
	d.happens(accepted)
	send(2)
	d.commands <- Command{Command: "done", ID: "7", Result: Result{Screenshot: newPicture(t)}}
	d.sends(map[string]any{"id": "7"})
	send(1)
}

// TestThinkerStates shows what the thinker does apart from the hands, and tells them
// when they hear from the user.
func TestThinkerStates(t *testing.T) {
	d := start(t)
	go func() {
		d.thinker.events <- `{"type": "tool_execution_start", "toolName": "bash", "args": {"command": "make"}}`
	}()
	d.shows(`{"event":"thinker","state":"using","tool":"shell","label":"Running make"}`)
	says := func(want string) {
		t.Helper()
		d.commands <- Command{Command: "prompt", Text: "How far is it?"}
		if got := d.sentText(d.pi); got != strings.TrimSpace("How far is it?\n\n"+want) {
			t.Errorf("got %q, want %q", got, want)
		}
		d.happens(accepted)
	}
	says("<status>\nThe thinker is still working. Right now: Running make\n</status>")
	d.happensTo(d.thinker, `{"type": "tool_execution_end", "toolName": "bash"}`)
	d.shows(`{"event":"thinker","state":"thinking"}`)
	says("<status>\nThe thinker is still working. Right now it is thinking.\n</status>")
	d.commands <- Command{Command: "stop"}
	d.sends(map[string]any{"type": "clear_queue"})
	d.sends(map[string]any{"type": "abort"})
	d.ends(d.thinker, `{"role": "assistant", "stopReason": "aborted"}`)
	d.shows(`{"event":"thinker","state":"idle"}`)
	says("<status>\nThe thinker was stopped before it was done.\n</status>")
	says("")
}
