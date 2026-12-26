package serverconfig

import (
	"strings"
	"testing"
	"time"
)

// env returns a lookup function over fixed variables.
func env(vars map[string]string) func(string) (string, bool) {
	return func(name string) (string, bool) {
		value, ok := vars[name]
		return value, ok
	}
}

// TestLoad checks the defaults, and that cleanup can be left out.
func TestLoad(t *testing.T) {
	config, err := Load(env(map[string]string{"YAP_KEY": "k", "YAP_SPEECH_URL": "http://ai:8090/v1"}))
	if err != nil {
		t.Fatal(err)
	}
	if config.Listen != ":8091" || config.MaxAudioBytes != 100<<20 || config.Speech.Timeout != 2*time.Minute {
		t.Errorf("defaults = %+v", config)
	}
	if config.Cleanup.URL != "" || config.Reasoning != "none" {
		t.Errorf("cleanup = %+v, reasoning %q", config.Cleanup, config.Reasoning)
	}
}

// TestLoadEmptyReasoning checks that an empty value turns the option off.
func TestLoadEmptyReasoning(t *testing.T) {
	config, err := Load(env(map[string]string{"YAP_KEY": "k", "YAP_SPEECH_URL": "http://ai/v1", "YAP_CLEANUP_REASONING": ""}))
	if err != nil || config.Reasoning != "" {
		t.Errorf("reasoning = %q, %v", config.Reasoning, err)
	}
}

// TestLoadProblems checks that every wrong setting is named at once.
func TestLoadProblems(t *testing.T) {
	_, err := Load(env(map[string]string{
		"YAP_SPEECH_URL": "ai:8090", "YAP_CLEANUP_URL": "ftp://ai", "YAP_MAX_AUDIO_MB": "lots", "YAP_CLEANUP_TIMEOUT": "60",
	}))
	if err == nil {
		t.Fatal("no error")
	}
	for _, name := range []string{"YAP_KEY", "YAP_SPEECH_URL", "YAP_CLEANUP_URL", "YAP_MAX_AUDIO_MB", "YAP_CLEANUP_TIMEOUT"} {
		if !strings.Contains(err.Error(), name) {
			t.Errorf("%s is not mentioned in: %v", name, err)
		}
	}
}
