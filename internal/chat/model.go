// Package chat asks a language model something with an OpenAI-compatible API.
package chat

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/BenjaminBenetti/yap-man/internal/openai"
)

// ErrCutOff is a reply that ends before it is complete, or was never begun.
var ErrCutOff = errors.New("the model's reply is not complete")

// Message is one turn of a chat.
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// System returns the message with the instructions.
func System(text string) Message {
	return Message{Role: "system", Content: text}
}

// User returns a message to the model.
func User(text string) Message {
	return Message{Role: "user", Content: text}
}

// Assistant returns a message from the model.
func Assistant(text string) Message {
	return Message{Role: "assistant", Content: text}
}

// Model is one language model.
type Model struct {
	api       *openai.Client
	name      string
	reasoning string
}

// NewModel returns the model that api knows by this name. reasoning is sent as
// reasoning_effort, or left out of the request if empty.
func NewModel(api *openai.Client, name, reasoning string) *Model {
	return &Model{api: api, name: name, reasoning: reasoning}
}

// Limits is where a reply ends at the latest.
type Limits struct {
	// Tokens is how long it can be. One that would be longer is an error.
	Tokens int
	// Stop is what the model writes when it is done, if that is agreed on. It is not
	// a part of the reply.
	Stop string
}

// request is the body of a chat completion request.
type request struct {
	Model       string    `json:"model"`
	Messages    []Message `json:"messages"`
	Temperature float64   `json:"temperature"`
	MaxTokens   int       `json:"max_tokens"`
	Stop        []string  `json:"stop,omitempty"`
	Reasoning   string    `json:"reasoning_effort,omitempty"`
}

// reply is the part of a chat completion that is used.
type reply struct {
	Choices []struct {
		Message      Message `json:"message"`
		FinishReason string  `json:"finish_reason"`
	} `json:"choices"`
}

// Ask returns what the model says next in a chat, without the space around it.
func (m *Model) Ask(ctx context.Context, chat []Message, limits Limits) (string, error) {
	asked := request{Model: m.name, Messages: chat, MaxTokens: limits.Tokens, Reasoning: m.reasoning}
	if limits.Stop != "" {
		asked.Stop = []string{limits.Stop}
	}
	body, err := json.Marshal(asked)
	if err != nil {
		return "", err
	}
	var answer reply
	if err := m.api.Post(ctx, "/chat/completions", "application/json", bytes.NewReader(body), &answer); err != nil {
		return "", err
	}
	if len(answer.Choices) == 0 || answer.Choices[0].FinishReason == "length" {
		return "", ErrCutOff
	}
	text := answer.Choices[0].Message.Content
	if limits.Stop != "" {
		// Not every server knows how to stop there.
		text, _, _ = strings.Cut(text, limits.Stop)
	}
	return strings.TrimSpace(text), nil
}
