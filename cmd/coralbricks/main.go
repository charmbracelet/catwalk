// Package main provides a command-line tool to fetch models from CoralBricks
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

// The models endpoint needs no API key and includes pricing and limits.
const modelsURL = "https://inference.coralbricks.ai/v1/models"

type ModelsResponse struct {
	Data []CoralBricksModel `json:"data"`
}

type CoralBricksModel struct {
	ID              string   `json:"id"`
	Name            string   `json:"name"`
	Type            string   `json:"type"`
	ContextLength   int64    `json:"context_length"`
	MaxOutputTokens int64    `json:"max_output_tokens"`
	InputModalities []string `json:"input_modalities"`
	Capabilities    struct {
		Tools     bool `json:"tools"`
		Reasoning bool `json:"reasoning"`
	} `json:"capabilities"`
	Pricing struct {
		Input       string `json:"input"`
		Output      string `json:"output"`
		CachedInput string `json:"cached_input"`
		CacheWrite  string `json:"cache_write"`
	} `json:"pricing"`
	Lifecycle struct {
		Status string `json:"status"`
	} `json:"lifecycle"`
}

func price(s string) float64 {
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0
	}
	return math.Round(v*1e5) / 1e5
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

func reasoningFor(m CoralBricksModel) catwalk.Reasoning {
	switch {
	case !m.Capabilities.Reasoning:
		return catwalk.Reasoning{Thinking: catwalk.ThinkingNever}
	case strings.Contains(m.ID, "deepseek"):
		return catwalk.Reasoning{
			Thinking:           catwalk.ThinkingToggleable,
			EffortLevels:       catwalk.NewEffortLevels("low", "high", "max"),
			DefaultEffortLevel: "high",
		}
	default:
		return catwalk.Reasoning{Thinking: catwalk.ThinkingToggleable}
	}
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
		log.Fatal("Error fetching CoralBricks models: ", err)
	}

	var models []catwalk.Model
	for _, m := range resp.Data {
		if m.Type != "chat" || m.Lifecycle.Status != "active" || !m.Capabilities.Tools {
			continue
		}

		models = append(models, catwalk.Model{
			// Keep the unprefixed IDs this config has always shipped, so
			// users' saved model selections keep working.
			ID:   strings.TrimPrefix(m.ID, "coralbricks/"),
			Name: m.Name,
			Pricing: catwalk.Pricing{
				Input:       price(m.Pricing.Input),
				Output:      price(m.Pricing.Output),
				CacheCreate: price(m.Pricing.CacheWrite),
				CacheHit:    price(m.Pricing.CachedInput),
			},
			ContextWindow:    m.ContextLength,
			DefaultMaxTokens: m.MaxOutputTokens,
			Reasoning:        reasoningFor(m),
			Capabilities:     catwalk.Capabilities{Vision: slices.Contains(m.InputModalities, "image")},
		})
	}

	if len(models) == 0 {
		log.Fatal("No CoralBricks models matched; refusing to write an empty config")
	}

	slices.SortFunc(models, func(a, b catwalk.Model) int {
		if a.Name == b.Name {
			return strings.Compare(a.ID, b.ID)
		}
		return strings.Compare(a.Name, b.Name)
	})

	provider := catwalk.Provider{
		Name:                "CoralBricks",
		ID:                  catwalk.InferenceProviderCoralBricks,
		APIKey:              "$CORALBRICKS_API_KEY",
		APIEndpoint:         "https://inference.coralbricks.ai/v1",
		Type:                catwalk.TypeCompletions,
		DefaultLargeModelID: pickDefault(models, "deepseek-v4.1-flash"),
		DefaultSmallModelID: pickDefault(models, "deepseek-v4.1-flash-value"),
		Models:              models,
	}

	data, err := json.MarshalIndent(provider, "", "  ")
	if err != nil {
		log.Fatal("Error marshaling CoralBricks provider: ", err)
	}
	data = append(data, '\n')

	if err := os.WriteFile("internal/providers/configs/coralbricks.json", data, 0o600); err != nil {
		log.Fatal("Error writing CoralBricks provider config: ", err)
	}

	fmt.Printf("Generated coralbricks.json with %d models\n", len(models))
}
