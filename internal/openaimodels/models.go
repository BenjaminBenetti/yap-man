// Package openaimodels asks OpenAI which models an account can use, and how:
// how hard each can think and how fast it can answer.
package openaimodels

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
)

// DefaultURL is the address of OpenAI's API.
const DefaultURL = "https://api.openai.com/v1"

// Standard is the speed that every model has and that costs nothing extra.
const Standard = "standard"

// maxReplyBytes bounds how much of a reply is read into memory.
const maxReplyBytes = 16 << 20

// Choice is one thing to pick from.
type Choice struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Model is a model and what can be chosen for it.
type Model struct {
	Choice
	// Effort is the ID of the effort it uses if none is chosen.
	Effort  string   `json:"effort"`
	Efforts []Choice `json:"efforts"`
	Speeds  []Choice `json:"speeds"`
}

// Effort is how hard a model can think, by its different names.
type Effort struct {
	// OpenAI is its name in requests, and Pi is what Pi calls it.
	OpenAI, Pi string
	// Name is for people.
	Name string
}

// Efforts are the ones that both OpenAI and Pi have, from none to most.
var Efforts = []Effort{
	{"none", "off", "None"},
	{"minimal", "minimal", "Minimal"},
	{"low", "low", "Low"},
	{"medium", "medium", "Medium"},
	{"high", "high", "High"},
	{"xhigh", "xhigh", "Extra high"},
	{"max", "max", "Max"},
}

// entry is a model as OpenAI lists it. API keys get a list with only IDs.
type entry struct {
	Slug       string   `json:"slug"`
	ID         string   `json:"id"`
	Name       string   `json:"display_name"`
	Visibility string   `json:"visibility"`
	Inputs     []string `json:"input_modalities"`
	Effort     string   `json:"default_reasoning_level"`
	Levels     []level  `json:"supported_reasoning_levels"`
	Tiers      []struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	} `json:"service_tiers"`
}

// level is how hard a model can think, by OpenAI's name for it.
type level struct {
	Effort string `json:"effort"`
}

// Fetch returns the models that the account with this token can use, in OpenAI's
// order. Models that cannot see are left out, since they are of no use here.
func Fetch(ctx context.Context, client *http.Client, url, token string) ([]Model, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url+"/models", nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("Authorization", "Bearer "+token)
	reply, err := client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("asking OpenAI for its models: %w", err)
	}
	defer func() { _ = reply.Body.Close() }()
	if reply.StatusCode == http.StatusUnauthorized {
		return nil, errors.New("OpenAI does not accept the login any more: sign out and in again")
	}
	if reply.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("asking OpenAI for its models: it says %s", reply.Status)
	}
	var list struct {
		Models []entry `json:"models"`
		Data   []entry `json:"data"`
	}
	if err := json.NewDecoder(io.LimitReader(reply.Body, maxReplyBytes)).Decode(&list); err != nil {
		return nil, fmt.Errorf("reading OpenAI's models: %w", err)
	}
	var models []Model
	for _, listed := range append(list.Models, list.Data...) {
		if listed.isUseful() {
			models = append(models, listed.model())
		}
	}
	if len(models) == 0 {
		return nil, errors.New("OpenAI lists no models for this account")
	}
	return models, nil
}

// isUseful reports whether the model is meant to be chosen, and can see.
func (e entry) isUseful() bool {
	isShown := e.Visibility == "" || e.Visibility == "list"
	return e.id() != "" && isShown && (len(e.Inputs) == 0 || slices.Contains(e.Inputs, "image"))
}

// id returns what requests call the model.
func (e entry) id() string {
	if e.Slug != "" {
		return e.Slug
	}
	return e.ID
}

// model returns the model with everything that can be chosen for it.
func (e entry) model() Model {
	model := Model{Choice: Choice{ID: e.id(), Name: e.Name}, Speeds: []Choice{{ID: Standard, Name: "Standard"}}}
	if model.Name == "" {
		model.Name = model.ID
	}
	for _, effort := range Efforts {
		if slices.Contains(e.Levels, level{Effort: effort.OpenAI}) {
			model.Efforts = append(model.Efforts, Choice{ID: effort.Pi, Name: effort.Name})
			if e.Effort == effort.OpenAI {
				model.Effort = effort.Pi
			}
		}
	}
	for _, tier := range e.Tiers {
		if tier.ID == "" || tier.ID == "default" || tier.ID == Standard {
			continue
		}
		name := tier.Name
		if name == "" {
			name = strings.ToUpper(tier.ID[:1]) + tier.ID[1:]
		}
		model.Speeds = append(model.Speeds, Choice{ID: tier.ID, Name: name})
	}
	return model
}
