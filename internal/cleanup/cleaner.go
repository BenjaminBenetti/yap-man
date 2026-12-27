// Package cleanup rewrites dictated text with a language model.
package cleanup

import (
	"context"
	"errors"
	"fmt"

	"github.com/BenjaminBenetti/yap-man/internal/chat"
	"github.com/BenjaminBenetti/yap-man/internal/wording"
)

// A cleaned text is shorter than what was said, give or take punctuation. One
// past these bounds means the model answered the text instead of cleaning it.
const (
	maxGrowth      = 1.3
	growthLeeway   = 40
	replyTokenBase = 256
)

// ErrUnusable is a reply that cannot be a cleaned version of the text.
var ErrUnusable = errors.New("the model's reply is not a cleaned version of the text")

// Model answers a chat.
type Model interface {
	Ask(ctx context.Context, messages []chat.Message, limits chat.Limits) (string, error)
}

// Cleaner rewrites text with a language model.
type Cleaner struct {
	model Model
}

// NewCleaner returns a Cleaner that asks model.
func NewCleaner(model Model) *Cleaner {
	return &Cleaner{model: model}
}

// messages returns the chat that shows the model how it is done and ends with
// text, for the model to go on with.
func messages(system, text string, style wording.Style) []chat.Message {
	all := []chat.Message{chat.System(system)}
	for _, shown := range examples[style] {
		all = append(all, chat.User(marked(shown.said)), chat.Assistant(shown.wanted))
	}
	return append(all, chat.User(marked(text)))
}

// Clean returns text in the given style, which has to be one with instructions.
func (c *Cleaner) Clean(ctx context.Context, text string, style wording.Style) (string, error) {
	system, ok := instructions[style]
	if !ok {
		return "", fmt.Errorf("cleanup: there are no instructions for style %q", style)
	}
	cleaned, err := c.model.Ask(ctx, messages(system, text, style), chat.Limits{Tokens: replyTokenBase + len(text)})
	if errors.Is(err, chat.ErrCutOff) {
		err = ErrUnusable
	}
	if err != nil {
		return "", fmt.Errorf("cleanup: %w", err)
	}
	if cleaned == "" || float64(len(cleaned)) > float64(len(text))*maxGrowth+growthLeeway {
		return "", fmt.Errorf("cleanup: %w", ErrUnusable)
	}
	return cleaned, nil
}
