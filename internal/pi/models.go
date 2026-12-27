package pi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"

	"github.com/BenjaminBenetti/yap-man/internal/openaimodels"
)

// What Pi is told about a model that is newer than Pi: what OpenAI's models have
// had for a while.
const (
	contextWindow = 272_000
	maxTokens     = 128_000
)

// addedModel is a model as Pi's models.json describes it.
type addedModel struct {
	openaimodels.Choice
	API       string `json:"api"`
	Reasoning bool   `json:"reasoning"`
	// Efforts has OpenAI's name for each effort by Pi's; nil if the model lacks it.
	Efforts       map[string]*string `json:"thinkingLevelMap,omitempty"`
	Input         []string           `json:"input"`
	ContextWindow int                `json:"contextWindow"`
	MaxTokens     int                `json:"maxTokens"`
}

// Learn tells Pi about the models that it does not know yet, and where OpenAI is
// if url is not empty. It counts from the next Start.
func (h Home) Learn(ctx context.Context, models []openaimodels.Model, url string) error {
	path := filepath.Join(h.agentDir(), "models.json")
	// Otherwise the ones that were added before would count as known.
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	known, err := h.knownModels(ctx)
	if err != nil {
		return err
	}
	var added []addedModel
	for _, model := range models {
		if !known[model.ID] {
			added = append(added, describeModel(model))
		}
	}
	if len(added) == 0 && url == "" {
		return nil
	}
	openai := map[string]any{"models": added}
	if url != "" {
		openai["baseUrl"] = url
	}
	data, err := json.MarshalIndent(map[string]any{"providers": map[string]any{provider: openai}}, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o600)
}

// describeModel returns what Pi needs to know about a new model.
func describeModel(model openaimodels.Model) addedModel {
	added := addedModel{
		Choice:        model.Choice,
		API:           "openai-responses",
		Reasoning:     len(model.Efforts) > 0,
		Input:         []string{"text", "image"},
		ContextWindow: contextWindow,
		MaxTokens:     maxTokens,
	}
	if added.Reasoning {
		added.Efforts = map[string]*string{}
		for _, effort := range openaimodels.Efforts {
			added.Efforts[effort.Pi] = nil
			if slices.Contains(model.Efforts, openaimodels.Choice{ID: effort.Pi, Name: effort.Name}) {
				added.Efforts[effort.Pi] = &effort.OpenAI
			}
		}
	}
	return added
}

// knownModels returns the IDs of OpenAI's models that Pi knows.
func (h Home) knownModels(ctx context.Context) (map[string]bool, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	process, err := h.start(ctx, Hands(nil, nil), h.agentDir(), io.Discard, "--no-session")
	if err != nil {
		return nil, err
	}
	defer func() { _ = process.Close() }()
	if err := process.Send(map[string]string{"type": "get_available_models"}); err != nil {
		return nil, err
	}
	for {
		var event struct {
			Command string `json:"command"`
			Data    struct {
				Models []struct {
					ID       string `json:"id"`
					Provider string `json:"provider"`
				} `json:"models"`
			} `json:"data"`
		}
		if err := process.Receive(&event); err != nil {
			return nil, err
		}
		if event.Command != "get_available_models" {
			continue
		}
		known := map[string]bool{}
		for _, model := range event.Data.Models {
			if model.Provider == provider {
				known[model.ID] = true
			}
		}
		return known, nil
	}
}
