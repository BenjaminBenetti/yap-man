// Package serverclient talks to yap-server from the desktop.
package serverclient

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/BenjaminBenetti/yap-man/internal/audio"
	"github.com/BenjaminBenetti/yap-man/internal/wording"
)

// maxReplyBytes bounds how much of a reply is read into memory.
const maxReplyBytes = 8 << 20

// Client sends recordings to one yap-server.
type Client struct {
	url  string
	key  string
	http *http.Client
}

// New returns a client for the server at url, such as http://localhost:8091.
func New(url, key string, httpClient *http.Client) *Client {
	return &Client{url: strings.TrimRight(url, "/"), key: key, http: httpClient}
}

// Dictate returns the text spoken in pcm, in the given style.
func (c *Client) Dictate(ctx context.Context, pcm []byte, style wording.Style) (string, error) {
	var reply struct {
		Text string `json:"text"`
	}
	err := c.post(ctx, "/v1/dictations?style="+url.QueryEscape(string(style)), pcm, &reply)
	return reply.Text, err
}

// Draft quickly returns the text spoken in pcm as recognized.
func (c *Client) Draft(ctx context.Context, pcm []byte) (string, error) {
	var reply struct {
		Text string `json:"text"`
	}
	err := c.post(ctx, "/v1/drafts", pcm, &reply)
	return reply.Text, err
}

// TurnEnded reports whether the speaker in pcm is done talking.
func (c *Client) TurnEnded(ctx context.Context, pcm []byte) (bool, error) {
	var reply struct {
		Ended bool `json:"ended"`
	}
	err := c.post(ctx, "/v1/turns", pcm, &reply)
	return reply.Ended, err
}

// post sends pcm as a WAV file and decodes the reply into out. Its errors are
// worded for the person dictating.
func (c *Client) post(ctx context.Context, path string, pcm []byte, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.url+path, bytes.NewReader(audio.WAV(pcm)))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "audio/wav")
	req.Header.Set("Authorization", "Bearer "+c.key)
	resp, err := c.http.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fmt.Errorf("the yap-man server cannot be reached: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	body := json.NewDecoder(io.LimitReader(resp.Body, maxReplyBytes))
	if resp.StatusCode != http.StatusOK {
		var problem struct {
			Error string `json:"error"`
		}
		if body.Decode(&problem) == nil && problem.Error != "" {
			return errors.New(problem.Error)
		}
		return fmt.Errorf("the yap-man server answered %d", resp.StatusCode)
	}
	if err := body.Decode(out); err != nil {
		return fmt.Errorf("the yap-man server's answer cannot be read: %w", err)
	}
	return nil
}
