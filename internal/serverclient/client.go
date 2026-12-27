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

// errNotOurs means that the address is that of something else.
var errNotOurs = errors.New("what answers at this address is not a yap-man server")

// errTooOld means that the server does not know a request.
var errTooOld = errors.New("the yap-man server cannot do this yet; it needs an update")

// Connection is a yap-server and what gets a client in.
type Connection struct {
	// URL is the address of the server, such as http://localhost:8091.
	URL string
	// Key is its API key.
	Key string
}

// Client sends recordings to a yap-server.
type Client struct {
	connect func() (Connection, error)
	http    *http.Client
}

// New returns a client that asks connect for the server before each request, so
// that new settings count from then on.
func New(connect func() (Connection, error), httpClient *http.Client) *Client {
	return &Client{connect: connect, http: httpClient}
}

// Check returns nil if the server is there and the key is right.
func (c *Client) Check(ctx context.Context) error {
	var reply struct {
		Status string `json:"status"`
	}
	err := c.send(ctx, http.MethodGet, "/v1/status", content{}, &reply)
	if err == nil && reply.Status != "ok" {
		return errNotOurs
	}
	return err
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

// Edit returns text with a change made that someone said.
func (c *Client) Edit(ctx context.Context, text, change string) (string, error) {
	body, err := json.Marshal(map[string]string{"text": text, "change": change})
	if err != nil {
		return "", err
	}
	var reply struct {
		Text string `json:"text"`
	}
	err = c.send(ctx, http.MethodPost, "/v1/edits", content{kind: "application/json", data: body}, &reply)
	if errors.Is(err, errNotOurs) {
		// It has just turned speech into text, so it is one.
		err = errTooOld
	}
	return reply.Text, err
}

// post sends pcm as a WAV file and decodes the reply into out.
func (c *Client) post(ctx context.Context, path string, pcm []byte, out any) error {
	return c.send(ctx, http.MethodPost, path, content{kind: "audio/wav", data: audio.WAV(pcm)}, out)
}

// content is what is sent with a request, if anything.
type content struct {
	kind string
	data []byte
}

// send sends a request and decodes the reply into out. Its errors are worded for
// the person dictating.
func (c *Client) send(ctx context.Context, method, path string, with content, out any) error {
	server, err := c.connect()
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, method, strings.TrimRight(server.URL, "/")+path, bytes.NewReader(with.data))
	if err != nil {
		return err
	}
	if with.kind != "" {
		req.Header.Set("Content-Type", with.kind)
	}
	req.Header.Set("Authorization", "Bearer "+server.Key)
	resp, err := c.http.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		var failed *url.Error
		if errors.As(err, &failed) {
			err = failed.Err // without the address, which is long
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
		if resp.StatusCode < http.StatusInternalServerError {
			return errNotOurs
		}
		return fmt.Errorf("the yap-man server is not working right now (%d)", resp.StatusCode)
	}
	if err := body.Decode(out); err != nil {
		return errNotOurs
	}
	return nil
}
