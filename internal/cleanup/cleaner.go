// Package cleanup rewrites dictated text with a language model.
package cleanup

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/BenjaminBenetti/yap-man/internal/openai"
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

// Cleaner rewrites text with an OpenAI-compatible chat API.
type Cleaner struct {
	api       *openai.Client
	model     string
	reasoning string
	// hasExamples is whether the model is shown how it is done.
	hasExamples bool
}

// NewCleaner returns a Cleaner that asks api for model. reasoning is sent as
// reasoning_effort, or left out of the request if empty.
func NewCleaner(api *openai.Client, model, reasoning string) *Cleaner {
	return &Cleaner{api: api, model: model, reasoning: reasoning}
}

// WithExamples returns a Cleaner that also shows the model how it is done, which
// small ones need.
func (c *Cleaner) WithExamples() *Cleaner {
	other := *c
	other.hasExamples = true
	return &other
}

// message is one turn of a chat request.
type message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// chatRequest is the body of a chat completion request.
type chatRequest struct {
	Model       string    `json:"model"`
	Messages    []message `json:"messages"`
	Temperature float64   `json:"temperature"`
	MaxTokens   int       `json:"max_tokens"`
	Reasoning   string    `json:"reasoning_effort,omitempty"`
}

// chatReply is the part of a chat completion that is used.
type chatReply struct {
	Choices []struct {
		Message      message `json:"message"`
		FinishReason string  `json:"finish_reason"`
	} `json:"choices"`
}

// messages returns the chat that ends with text, for the model to go on with.
func (c *Cleaner) messages(system, text string, style wording.Style) []message {
	chat := []message{{Role: "system", Content: system}}
	if !c.hasExamples {
		return append(chat, message{Role: "user", Content: text})
	}
	for _, shown := range examples[style] {
		chat = append(chat, message{Role: "user", Content: marked(shown.said)}, message{Role: "assistant", Content: shown.wanted})
	}
	return append(chat, message{Role: "user", Content: marked(text)})
}

// Clean returns text in the given style, which has to be one with instructions.
func (c *Cleaner) Clean(ctx context.Context, text string, style wording.Style) (string, error) {
	system, ok := instructions[style]
	if !ok {
		return "", fmt.Errorf("cleanup: there are no instructions for style %q", style)
	}
	body, err := json.Marshal(chatRequest{
		Model:     c.model,
		Messages:  c.messages(system, text, style),
		MaxTokens: replyTokenBase + len(text),
		Reasoning: c.reasoning,
	})
	if err != nil {
		return "", err
	}
	var reply chatReply
	if err := c.api.Post(ctx, "/chat/completions", "application/json", bytes.NewReader(body), &reply); err != nil {
		return "", fmt.Errorf("cleanup: %w", err)
	}
	if len(reply.Choices) == 0 || reply.Choices[0].FinishReason == "length" {
		return "", fmt.Errorf("cleanup: %w", ErrUnusable)
	}
	cleaned := strings.TrimSpace(reply.Choices[0].Message.Content)
	if cleaned == "" || float64(len(cleaned)) > float64(len(text))*maxGrowth+growthLeeway {
		return "", fmt.Errorf("cleanup: %w", ErrUnusable)
	}
	return cleaned, nil
}
