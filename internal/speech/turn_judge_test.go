package speech

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/BenjaminBenetti/yap-man/internal/openai"
)

// TestTurnEnded checks the answers, and that an API without turn detection is recognized.
func TestTurnEnded(t *testing.T) {
	tests := []struct {
		status  int
		body    string
		want    bool
		noModel bool
		wantErr bool
	}{
		{200, `{"ended":true,"probability":0.9}`, true, false, false},
		{200, `{"ended":false}`, false, false, false},
		{404, "", false, true, true},
		{501, "", false, true, true},
		{500, "", false, false, true},
	}
	for _, tt := range tests {
		api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/v1/audio/turns" {
				t.Errorf("path = %s", r.URL.Path)
			}
			w.WriteHeader(tt.status)
			_, _ = io.WriteString(w, tt.body)
		}))
		got, err := NewTurnJudge(openai.NewClient(api.URL+"/v1", "", api.Client())).TurnEnded(t.Context(), nil)
		api.Close()
		if got != tt.want || errors.Is(err, ErrNoTurnModel) != tt.noModel || (err != nil) != tt.wantErr {
			t.Errorf("status %d: got %v, %v", tt.status, got, err)
		}
	}
}
