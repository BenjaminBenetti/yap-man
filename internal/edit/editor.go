// Package edit changes a text the way someone says it should be changed.
package edit

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/BenjaminBenetti/yap-man/internal/chat"
)

// spareTokens is how much longer than the text the reply can be: about 700 words
// more. A letter is at most about one token.
const spareTokens = 1024

// ErrUnusable is a reply that cannot be the changed text.
var ErrUnusable = errors.New("the model's reply is not a changed version of the text")

// Model answers a chat.
type Model interface {
	Ask(ctx context.Context, messages []chat.Message, limits chat.Limits) (string, error)
}

// Editor changes texts with a language model.
type Editor struct {
	model Model
}

// NewEditor returns an Editor that asks model.
func NewEditor(model Model) *Editor {
	return &Editor{model: model}
}

// Edit returns text with the change made, which is in the words that someone
// said. The space around the text stays as it is.
func (e *Editor) Edit(ctx context.Context, text, change string) (string, error) {
	inner := strings.TrimSpace(text)
	if inner == "" {
		return "", fmt.Errorf("edit: %w", ErrUnusable)
	}
	reply, err := e.model.Ask(ctx, messages(inner, change), chat.Limits{Tokens: spareTokens + len(inner), Stop: resultEnd})
	if err != nil {
		return "", fmt.Errorf("edit: %w", err)
	}
	edited := result(reply)
	if edited == "" {
		return "", fmt.Errorf("edit: %w", ErrUnusable)
	}
	before, after, _ := strings.Cut(text, inner)
	return before + edited + after, nil
}

// messages returns the chat that shows the model how it is done and ends with
// this text and change.
func messages(text, change string) []chat.Message {
	all := []chat.Message{chat.System(instructions)}
	for _, shown := range examples {
		all = append(all, chat.User(request(shown.text, shown.change)), chat.Assistant(resultStart+"\n"+shown.wanted+"\n"+resultEnd))
	}
	return append(all, chat.User(request(text, change)))
}

// request asks for a change to a text. It repeats how to reply, which small models
// forget when there is a lot to rewrite.
func request(text, change string) string {
	return "<text>\n" + text + "\n</text>\n\nChange to make, as dictated:\n<change>\n" + change + "\n</change>\n\n" +
		"Reply with " + resultStart + ", the whole new text and " + resultEnd + "."
}

// result returns the new text in a reply, which ends where that does. Models think
// aloud when they are in doubt. Only what comes after the mark is meant for the
// text box; without the mark, nothing is.
func result(reply string) string {
	at := strings.LastIndex(reply, resultStart)
	if at < 0 {
		return ""
	}
	return strings.TrimSpace(reply[at+len(resultStart):])
}
