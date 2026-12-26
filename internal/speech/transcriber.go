// Package speech turns recordings into text through a transcription API.
package speech

import (
	"bytes"
	"context"
	"fmt"
	"mime/multipart"
	"strings"

	"github.com/BenjaminBenetti/yap-man/internal/openai"
)

// Transcriber recognizes speech with an OpenAI-compatible transcription API.
type Transcriber struct {
	api      *openai.Client
	model    string
	language string
}

// NewTranscriber returns a Transcriber that asks api for model. The language is
// a code such as "en"; an empty one leaves the choice to the API.
func NewTranscriber(api *openai.Client, model, language string) *Transcriber {
	return &Transcriber{api: api, model: model, language: language}
}

// Transcribe returns the text spoken in a WAV recording; empty if there is none.
func (t *Transcriber) Transcribe(ctx context.Context, wav []byte) (string, error) {
	fields := [][2]string{{"model", t.model}, {"response_format", "json"}}
	if t.language != "" {
		fields = append(fields, [2]string{"language", t.language})
	}
	var reply struct {
		Text string `json:"text"`
	}
	if err := postAudio(ctx, t.api, "/audio/transcriptions", wav, fields, &reply); err != nil {
		return "", fmt.Errorf("speech to text: %w", err)
	}
	return strings.TrimSpace(reply.Text), nil
}

// postAudio sends a WAV recording and form fields to path, and decodes the
// JSON reply into out.
func postAudio(ctx context.Context, api *openai.Client, path string, wav []byte, fields [][2]string, out any) error {
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	for _, field := range fields {
		if err := form.WriteField(field[0], field[1]); err != nil {
			return err
		}
	}
	file, err := form.CreateFormFile("file", "dictation.wav")
	if err != nil {
		return err
	}
	if _, err := file.Write(wav); err != nil {
		return err
	}
	if err := form.Close(); err != nil {
		return err
	}
	return api.Post(ctx, path, form.FormDataContentType(), &body, out)
}
