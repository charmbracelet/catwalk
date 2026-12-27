// Package main provides a command-line tool to fetch models from Avian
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
	"slices"
	"strings"
	"time"

	"charm.land/catwalk/v3/internal/gen"
	"charm.land/catwalk/v3/pkg/catwalk"
)

// Model represents a model from the Avian API.
type Model struct {
	ID            string  `json:"id"`
	DisplayName   string  `json:"display_name"`
	ContextLength int64   `json:"context_length"`
	MaxOutput     int64   `json:"max_output"`
	Reasoning     bool    `json:"reasoning"`
	Pricing       Pricing `json:"pricing"`
}

// Pricing contains the pricing information for a model.
type Pricing struct {
	InputPerMillion     float64 `json:"input_per_million"`
	OutputPerMillion    float64 `json:"output_per_million"`
	CacheReadPerMillion float64 `json:"cache_read_per_million"`
}

// ModelsResponse is the response structure for the Avian models API.
type ModelsResponse struct {
	Data []Model `json:"data"`
}

func fetchAvianModels() (*ModelsResponse, error) {
	client := &http.Client{Timeout: 30 * time.Second}
	req, _ := http.NewRequestWithContext(
		context.Background(),
		"GET",
		"https://api.avian.io/v1/models",
		nil,
	)
	req.Header.Set("User-Agent", "Crush-Client/1.0")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err //nolint:wrapcheck
	}
	defer resp.Body.Close() //nolint:errcheck
	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("status %d: %s", resp.StatusCode, body)
	}
	var mr ModelsResponse
	if err := json.NewDecoder(resp.Body).Decode(&mr); err != nil {
		return nil, err //nolint:wrapcheck
	}
	return &mr, nil
}

func main() {
	modelsResp, err := fetchAvianModels()
	if err != nil {
		log.Fatal("Error fetching Avian models:", err)
	}

	avianProvider := catwalk.Provider{
		Name:        "Avian",
		ID:          catwalk.InferenceProviderAvian,
		APIKey:      "$AVIAN_API_KEY",
		APIEndpoint: "https://api.avian.io/v1",
		Type:        catwalk.TypeCompletions,
		Models:      []catwalk.Model{},
	}

	for _, model := range modelsResp.Data {
		reasoning := catwalk.Reasoning{Thinking: catwalk.ThinkingNever}
		if model.Reasoning {
			reasoning = catwalk.Reasoning{
				Thinking:           catwalk.ThinkingToggleable,
				EffortLevels:       catwalk.NewEffortLevels("low", "medium", "high"),
				DefaultEffortLevel: "medium",
			}
		}

		m := catwalk.Model{
			ID:   model.ID,
			Name: model.DisplayName,
			Pricing: catwalk.Pricing{
				Input:    model.Pricing.InputPerMillion,
				Output:   model.Pricing.OutputPerMillion,
				CacheHit: model.Pricing.CacheReadPerMillion,
			},
			ContextWindow:    model.ContextLength,
			DefaultMaxTokens: model.MaxOutput,
			Reasoning:        reasoning,
			Capabilities:     catwalk.Capabilities{Vision: false},
		}

		avianProvider.Models = append(avianProvider.Models, m)
	}

	slices.SortFunc(avianProvider.Models, func(a, b catwalk.Model) int {
		if a.Name == b.Name {
			return strings.Compare(a.ID, b.ID)
		}
		return strings.Compare(a.Name, b.Name)
	})

	// Save the JSON in internal/providers/configs/avian.json
	defaultsErr := gen.SetDefaults(&avianProvider, []string{"moonshotai/kimi-k3"}, []string{"deepseek/deepseek-v4.1-flash"})

	data, err := json.MarshalIndent(avianProvider, "", "  ")
	if err != nil {
		log.Fatal("Error marshaling Avian provider:", err)
	}
	data = append(data, '\n')

	if err := os.WriteFile("internal/providers/configs/avian.json", data, 0o600); err != nil {
		log.Fatal("Error writing Avian provider config:", err)
	}
	if defaultsErr != nil {
		log.Fatal(defaultsErr)
	}

	fmt.Printf("Generated avian.json with %d models\n", len(avianProvider.Models))
}
