// Package main provides a command-line tool to fetch models from Hyper
// and generate a configuration file for the provider.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"

	"charm.land/catwalk/v3/internal/gen"
	"charm.land/catwalk/v3/pkg/catwalk"
)

// Model represents a model from the Hyper API.
type Model struct {
	ID            string       `json:"id"`
	DisplayName   string       `json:"display_name"`
	ContextWindow int64        `json:"context_window"`
	MaxTokens     int64        `json:"max_output_tokens"`
	Capabilities  Capabilities `json:"capabilities"`
	Reasoning     Reasoning    `json:"reasoning"`
	Pricing       Pricing      `json:"pricing"`
}

// Capabilities contains the capabilities of a model from the Hyper API.
type Capabilities struct {
	Vision bool `json:"vision"`
	Audio  bool `json:"audio"`
}

// Reasoning contains the reasoning information for a model.
type Reasoning struct {
	EffortLevels       []EffortLevel `json:"effort_levels"`
	DefaultEffortLevel string        `json:"default_effort_level"`
}

// EffortLevel is a selectable reasoning effort level from the Hyper API.
type EffortLevel struct {
	Value   string `json:"value"`
	Display string `json:"display"`
}

// Pricing contains the pricing information for a model.
type Pricing struct {
	Input    float64 `json:"input"`
	Output   float64 `json:"output"`
	CacheHit float64 `json:"cache_hit"`
}

// ModelsResponse is the response structure for the Hyper models API.
type ModelsResponse struct {
	Data []Model `json:"data"`
}

func fetchHyperModels() (*ModelsResponse, error) {
	client := &http.Client{Timeout: 30 * time.Second}
	req, err := http.NewRequestWithContext(
		context.Background(),
		"GET",
		"https://hyper.charm.land/v1/models",
		nil,
	)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("User-Agent", "Crush-Client/1.0")
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetching models: %w", err)
	}
	defer resp.Body.Close() //nolint:errcheck
	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("status %d: %s", resp.StatusCode, body)
	}
	var mr ModelsResponse
	if err := json.NewDecoder(resp.Body).Decode(&mr); err != nil {
		return nil, fmt.Errorf("decoding response: %w", err)
	}
	return &mr, nil
}

func main() {
	modelsResp, err := fetchHyperModels()
	if err != nil {
		log.Fatal("Error fetching Hyper models:", err)
	}

	hyperProvider := catwalk.Provider{
		Name:        "Charm Hyper",
		ID:          catwalk.InferenceProviderHyper,
		APIKey:      "$HYPER_API_KEY",
		APIEndpoint: "https://hyper.charm.land/v1",
		Type:        catwalk.TypeCompletions,
		Models:      make([]catwalk.Model, 0, len(modelsResp.Data)),
	}

	for _, model := range modelsResp.Data {
		reasoning := catwalk.Reasoning{Thinking: catwalk.ThinkingAlways}
		if len(model.Reasoning.EffortLevels) > 0 {
			effortLevels := make([]catwalk.EffortLevel, 0, len(model.Reasoning.EffortLevels))
			for _, level := range model.Reasoning.EffortLevels {
				effortLevels = append(effortLevels, catwalk.EffortLevel{
					Value:   level.Value,
					Display: level.Display,
				})
			}
			reasoning = catwalk.Reasoning{
				Thinking:           catwalk.ThinkingToggleable,
				EffortLevels:       effortLevels,
				DefaultEffortLevel: model.Reasoning.DefaultEffortLevel,
			}
		}

		m := catwalk.Model{
			ID:   model.ID,
			Name: model.DisplayName,
			Pricing: catwalk.Pricing{
				Input:    model.Pricing.Input,
				Output:   model.Pricing.Output,
				CacheHit: model.Pricing.CacheHit,
			},
			ContextWindow:    model.ContextWindow,
			DefaultMaxTokens: model.MaxTokens,
			Reasoning:        reasoning,
			Capabilities:     catwalk.Capabilities{Vision: model.Capabilities.Vision, Audio: model.Capabilities.Audio},
		}

		hyperProvider.Models = append(hyperProvider.Models, m)
	}

	defaultsErr := gen.SetDefaults(&hyperProvider, []string{"prism"}, []string{"prism-flash"})

	data, err := json.MarshalIndent(hyperProvider, "", "  ")
	if err != nil {
		log.Fatal("Error marshaling Hyper provider:", err)
	}
	data = append(data, '\n')

	if err := os.WriteFile("internal/providers/configs/hyper.json", data, 0o600); err != nil {
		log.Fatal("Error writing Hyper provider config:", err)
	}
	if defaultsErr != nil {
		log.Fatal(defaultsErr)
	}

	fmt.Printf("Generated hyper.json with %d models\n", len(hyperProvider.Models))
}
