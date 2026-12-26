package speech

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/BenjaminBenetti/yap-man/internal/openai"
)

// ErrNoTurnModel means the speech API cannot tell whether someone is done talking.
var ErrNoTurnModel = errors.New("the speech API has no turn detection")

// TurnJudge asks whether a speaker is done talking or only pausing. This is an
// addition of yap-man's own speech service; other APIs do not have it.
type TurnJudge struct {
	api *openai.Client
}

// NewTurnJudge returns a TurnJudge that asks api.
func NewTurnJudge(api *openai.Client) *TurnJudge {
	return &TurnJudge{api: api}
}

// TurnEnded reports whether the speaker in a WAV recording is done.
func (j *TurnJudge) TurnEnded(ctx context.Context, wav []byte) (bool, error) {
	var reply struct {
		Ended bool `json:"ended"`
	}
	err := postAudio(ctx, j.api, "/audio/turns", wav, nil, &reply)
	var status *openai.StatusError
	if errors.As(err, &status) && (status.Status == http.StatusNotFound || status.Status == http.StatusNotImplemented) {
		return false, ErrNoTurnModel
	}
	if err != nil {
		return false, fmt.Errorf("turn detection: %w", err)
	}
	return reply.Ended, nil
}
