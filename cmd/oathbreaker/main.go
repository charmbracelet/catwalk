// Package main provides a command-line tool to fetch models from Oathbreaker AI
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

	"charm.land/catwalk/v3/pkg/catwalk"
)

const (
	apiEndpoint  = "https://oathbreaker.ai/v1"
	configURL    = "https://oathbreaker.ai/api/config"
	defaultLarge = "oathbreaker-kimi-k3.1-pro"
	defaultSmall = "oathbreaker-glm-5.3-flash"
)

// ModelArchitecture holds modality metadata from /v1/models.
type ModelArchitecture struct {
	InputModalities []string `json:"input_modalities"`
}

// Model is a model from the public /v1/models endpoint.
type Model struct {
	ID              string             `json:"id"`
	Name            string             `json:"name"`
	ContextLength   int64              `json:"context_length"`
	MaxOutputTokens int64              `json:"max_output_tokens"`
	Architecture    *ModelArchitecture `json:"architecture,omitempty"`
}

// ModelsResponse is the response of the public /v1/models endpoint.
type ModelsResponse struct {
	Data []Model `json:"data"`
}

// ModelConfig is a model entry from the public /api/config endpoint, which
// carries the list prices per 1M tokens.
type ModelConfig struct {
	Model                 string          `json:"model"`
	InferenceReady        bool            `json:"inferenceReady"`
	InputPerMillion       float64         `json:"inputPerMillion"`
	CachedInputPerMillion float64         `json:"cachedInputPerMillion"`
	OutputPerMillion      float64         `json:"outputPerMillion"`
	Reasoning             bool            `json:"reasoning"`
	ImageInput            json.RawMessage `json:"imageInput,omitempty"`
}

// ConfigResponse is the response of the public /api/config endpoint.
type ConfigResponse struct {
	Models []ModelConfig `json:"models"`
}

func fetchJSON(url string, v any) error {
	client := &http.Client{Timeout: 30 * time.Second}
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, url, nil)
	if err != nil {
		return fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("User-Agent", "Crush-Client/1.0")
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("fetching %s: %w", url, err)
	}
	defer resp.Body.Close() //nolint:errcheck
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("status %d from %s: %s", resp.StatusCode, url, body)
	}
	if err := json.NewDecoder(resp.Body).Decode(v); err != nil {
		return fmt.Errorf("decoding %s: %w", url, err)
	}
	return nil
}

// displayName turns "Oathbreaker DeepSeek Fast — V4.1 Flash 1017 Abliterated"
// into "DeepSeek V4.1 Flash 1017 Abliterated (Fast)".
func displayName(name string) string {
	family, rest, found := strings.Cut(name, " — ")
	if !found {
		return strings.TrimSpace(strings.TrimPrefix(name, "Oathbreaker"))
	}
	words := strings.Fields(strings.TrimPrefix(family, "Oathbreaker"))
	rest = strings.TrimSpace(rest)
	if len(words) == 0 || strings.Contains(rest, words[0]) {
		return rest
	}
	out := words[0] + " " + rest
	if len(words) > 1 {
		out += " (" + strings.Join(words[1:], " ") + ")"
	}
	return out
}

func main() {
	var models ModelsResponse
	if err := fetchJSON(apiEndpoint+"/models", &models); err != nil {
		log.Fatal("Error fetching Oathbreaker models: ", err)
	}
	var config ConfigResponse
	if err := fetchJSON(configURL, &config); err != nil {
		log.Fatal("Error fetching Oathbreaker config: ", err)
	}

	prices := make(map[string]ModelConfig, len(config.Models))
	for _, m := range config.Models {
		prices[m.Model] = m
	}

	provider := catwalk.Provider{
		Name:                "Oathbreaker AI",
		ID:                  catwalk.InferenceProviderOathbreaker,
		APIKey:              "$OATHBREAKER_API_KEY",
		APIEndpoint:         apiEndpoint,
		Type:                catwalk.TypeCompletions,
		DefaultLargeModelID: defaultLarge,
		DefaultSmallModelID: defaultSmall,
		Models:              []catwalk.Model{},
	}

	for _, model := range models.Data {
		cfg, ok := prices[model.ID]
		if !ok || !cfg.InferenceReady {
			continue
		}
		reasoning := catwalk.Reasoning{Thinking: catwalk.ThinkingNever}
		if cfg.Reasoning {
			reasoning = catwalk.Reasoning{Thinking: catwalk.ThinkingAlways}
		}
		supportsVision := (model.Architecture != nil && slices.Contains(model.Architecture.InputModalities, "image")) ||
			(len(cfg.ImageInput) > 0 && string(cfg.ImageInput) != "null")
		provider.Models = append(provider.Models, catwalk.Model{
			ID:   model.ID,
			Name: displayName(model.Name),
			Pricing: catwalk.Pricing{
				Input:    cfg.InputPerMillion,
				Output:   cfg.OutputPerMillion,
				CacheHit: cfg.CachedInputPerMillion,
			},
			ContextWindow:    model.ContextLength,
			DefaultMaxTokens: model.MaxOutputTokens,
			Reasoning:        reasoning,
			Capabilities:     catwalk.Capabilities{Vision: supportsVision, Audio: false},
		})
	}

	if len(provider.Models) == 0 {
		log.Fatal("No Oathbreaker models found")
	}
	for _, id := range []string{defaultLarge, defaultSmall} {
		if !slices.ContainsFunc(provider.Models, func(m catwalk.Model) bool { return m.ID == id }) {
			log.Fatalf("Default model %s is missing from the model list", id)
		}
	}

	slices.SortFunc(provider.Models, func(a, b catwalk.Model) int {
		return strings.Compare(a.Name, b.Name)
	})

	data, err := json.MarshalIndent(provider, "", "  ")
	if err != nil {
		log.Fatal("Error marshaling Oathbreaker provider: ", err)
	}
	data = append(data, '\n')

	if err := os.WriteFile("internal/providers/configs/oathbreaker.json", data, 0o600); err != nil {
		log.Fatal("Error writing Oathbreaker provider config: ", err)
	}

	fmt.Printf("Generated oathbreaker.json with %d models\n", len(provider.Models))
}
