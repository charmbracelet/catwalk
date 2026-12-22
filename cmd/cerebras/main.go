// Package main provides a command-line tool to fetch models from Cerebras
// and generate a configuration file for the provider.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"charm.land/catwalk/v3/pkg/catwalk"
)

// The public endpoint needs no API key and includes pricing and limits.
const modelsURL = "https://api.cerebras.ai/public/v1/models"

// maxDefaultTokens caps default_max_tokens so long completions still leave
// room for the prompt in smaller context windows.
const maxDefaultTokens = 25000

type ModelsResponse struct {
	Data []CerebrasModel `json:"data"`
}

type CerebrasModel struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Deprecated bool   `json:"deprecated"`
	Pricing    struct {
		Prompt     string `json:"prompt"`
		Completion string `json:"completion"`
	} `json:"pricing"`
	Capabilities struct {
		Vision    bool `json:"vision"`
		Tools     bool `json:"tools"`
		Reasoning bool `json:"reasoning"`
	} `json:"capabilities"`
	Limits struct {
		MaxContextLength    int64 `json:"max_context_length"`
		MaxCompletionTokens int64 `json:"max_completion_tokens"`
	} `json:"limits"`
}

// override holds per-model tuning the API does not expose.
type override struct {
	effortLevels  []string
	defaultEffort string
	temperature   *float64
	topP          *float64
}

var overrides = map[string]override{
	"qwen-3.8-27b": {
		effortLevels:  []string{"none", "low", "medium", "high"},
		defaultEffort: "high",
		temperature:   new(1.0),
		topP:          new(0.95),
	},
}

func perMillion(s string) float64 {
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0
	}
	return math.Round(v*1e6*1e5) / 1e5
}

func fetchModels() (*ModelsResponse, error) {
	client := &http.Client{Timeout: 30 * time.Second}
	req, _ := http.NewRequestWithContext(context.Background(), "GET", modelsURL, nil)
	req.Header.Set("User-Agent", "Crush-Client/1.0")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err //nolint:wrapcheck
	}
	defer resp.Body.Close() //nolint:errcheck

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("unable to read response body: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status %d: %s", resp.StatusCode, body)
	}

	var mr ModelsResponse
	if err := json.Unmarshal(body, &mr); err != nil {
		return nil, fmt.Errorf("unable to parse response: %w", err)
	}
	return &mr, nil
}

func pickDefault(models []catwalk.Model, preferred string) string {
	if slices.ContainsFunc(models, func(m catwalk.Model) bool { return m.ID == preferred }) {
		return preferred
	}
	log.Printf("WARNING: default model %s not found, using %s", preferred, models[0].ID)
	return models[0].ID
}

func main() {
	resp, err := fetchModels()
	if err != nil {
		log.Fatal("Error fetching Cerebras models: ", err)
	}

	var models []catwalk.Model
	for _, m := range resp.Data {
		if m.Deprecated || !m.Capabilities.Tools {
			continue
		}

		o := overrides[m.ID]
		reasoning := catwalk.Reasoning{Thinking: catwalk.ThinkingNever}
		if m.Capabilities.Reasoning {
			levels, def := o.effortLevels, o.defaultEffort
			if levels == nil {
				levels, def = []string{"low", "medium", "high"}, "medium"
			}
			reasoning = catwalk.Reasoning{
				Thinking:           catwalk.ThinkingToggleable,
				EffortLevels:       catwalk.NewEffortLevels(levels...),
				DefaultEffortLevel: def,
			}
		}

		models = append(models, catwalk.Model{
			ID:   m.ID,
			Name: m.Name,
			Pricing: catwalk.Pricing{
				Input:  perMillion(m.Pricing.Prompt),
				Output: perMillion(m.Pricing.Completion),
			},
			ContextWindow:    m.Limits.MaxContextLength,
			DefaultMaxTokens: min(m.Limits.MaxCompletionTokens, maxDefaultTokens),
			Reasoning:        reasoning,
			Capabilities:     catwalk.Capabilities{Vision: m.Capabilities.Vision},
			Options:          catwalk.ModelOptions{Temperature: o.temperature, TopP: o.topP},
		})
	}

	if len(models) == 0 {
		log.Fatal("No Cerebras models matched; refusing to write an empty config")
	}

	slices.SortFunc(models, func(a, b catwalk.Model) int {
		if a.Name == b.Name {
			return strings.Compare(a.ID, b.ID)
		}
		return strings.Compare(a.Name, b.Name)
	})

	provider := catwalk.Provider{
		Name:                "Cerebras",
		ID:                  catwalk.InferenceProviderCerebras,
		APIKey:              "$CEREBRAS_API_KEY",
		APIEndpoint:         "https://api.cerebras.ai/v1",
		Type:                catwalk.TypeCompletions,
		DefaultLargeModelID: pickDefault(models, "gpt-oss-120b"),
		DefaultSmallModelID: pickDefault(models, "qwen-3.8-27b"),
		DefaultHeaders:      map[string]string{"X-Cerebras-3rd-Party-Integration": "crush"},
		Models:              models,
	}

	data, err := json.MarshalIndent(provider, "", "  ")
	if err != nil {
		log.Fatal("Error marshaling Cerebras provider: ", err)
	}
	data = append(data, '\n')

	if err := os.WriteFile("internal/providers/configs/cerebras.json", data, 0o600); err != nil {
		log.Fatal("Error writing Cerebras provider config: ", err)
	}

	fmt.Printf("Generated cerebras.json with %d models\n", len(models))
}
