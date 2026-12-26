// Package openai sends requests to any server with an OpenAI-compatible API.
package openai

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// maxReplyBytes bounds how much of a reply is read into memory.
const maxReplyBytes = 8 << 20

// Client talks to one API server.
type Client struct {
	baseURL string
	key     string
	http    *http.Client
}

// NewClient returns a client for the API at baseURL, such as
// http://ai-machine:8080/v1. An empty key sends no Authorization header.
func NewClient(baseURL, key string, httpClient *http.Client) *Client {
	return &Client{baseURL: strings.TrimRight(baseURL, "/"), key: key, http: httpClient}
}

// StatusError is a reply with a status other than 200.
type StatusError struct {
	Status int
}

// Error names the status. The reply body is left out, because it can repeat
// the text that was sent.
func (e *StatusError) Error() string {
	return fmt.Sprintf("the server answered %d %s", e.Status, http.StatusText(e.Status))
}

// Post sends body to path and decodes the JSON reply into out.
func (c *Client) Post(ctx context.Context, path, contentType string, body io.Reader, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, body)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", contentType)
	if c.key != "" {
		req.Header.Set("Authorization", "Bearer "+c.key)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return &StatusError{Status: resp.StatusCode}
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxReplyBytes)).Decode(out); err != nil {
		return fmt.Errorf("reading the reply: %w", err)
	}
	return nil
}
