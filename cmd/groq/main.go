// Package main provides a command-line tool to fetch models from Groq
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

type ModelsResponse struct {
	Models []GroqModel `json:"data"`
}

type GroqModel struct {
	ID                  string            `json:"id"`
	Name                string            `json:"name"`
	InputModalities     []string          `json:"input_modalities"`
	OutputModalities    []string          `json:"output_modalities"`
	ContextWindow       int64             `json:"context_window"`
	Pricing             *GroqModelPricing `json:"pricing"`
	SupportedFeatures   []string          `json:"supported_features"`
	MaxCompletionTokens int64             `json:"max_completion_tokens"`
}

type GroqModelPricing struct {
	Prompt         string `json:"prompt"`
	Completion     string `json:"completion"`
	InputCacheRead string `json:"input_cache_read"`
}

func roundCost(v float64) float64 {
	return math.Round(v*1e5) / 1e5
}

func fetchGrokModels() (*ModelsResponse, error) {
	apiKey := os.Getenv("GROQ_API_KEY")
	if apiKey == "" {
		return nil, fmt.Errorf("GROQ_API_KEY environment variable is not set")
	}

	client := &http.Client{Timeout: 30 * time.Second}
	req, _ := http.NewRequestWithContext(
		context.Background(),
		"GET",
		"https://api.groq.com/openai/v1/models",
		nil,
	)
	req.Header.Set("User-Agent", "Crush-Client/1.0")
	req.Header.Set("Authorization", "Bearer "+apiKey)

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

	_ = os.MkdirAll("tmp", 0o700)
	_ = os.WriteFile("tmp/groq-response.json", body, 0o600)

	var mr ModelsResponse
	if err := json.Unmarshal(body, &mr); err != nil {
		return nil, err //nolint:wrapcheck
	}
	return &mr, nil
}

func main() {
	modelsResp, err := fetchGrokModels()
	if err != nil {
		log.Fatal("Error fetching Groq models:", err)
	}

	groqProvider := catwalk.Provider{
		Name:                "Groq",
		ID:                  catwalk.InferenceProviderGROQ,
		APIKey:              "$GROQ_API_KEY",
		APIEndpoint:         "https://api.groq.com/openai/v1",
		Type:                catwalk.TypeCompletions,
		DefaultLargeModelID: "openai/gpt-oss-20b",
		DefaultSmallModelID: "openai/gpt-oss-20b",
	}

	for _, model := range modelsResp.Models {
		// Filtering out models that do not support text input and do not have pricing set
		if !slices.Contains(model.InputModalities, "text") || !slices.Contains(model.OutputModalities, "text") || model.Pricing == nil {
			continue
		}

		var (
			reasoning      = catwalk.Reasoning{Thinking: catwalk.ThinkingNever}
			supportsImages = slices.Contains(model.InputModalities, "image")
		)

		if slices.Contains(model.SupportedFeatures, "reasoning") {
			reasoning = catwalk.Reasoning{
				Thinking:           catwalk.ThinkingToggleable,
				EffortLevels:       catwalk.NewEffortLevels("low", "medium", "high"),
				DefaultEffortLevel: "low", // to save costs
			}
		}

		pricing := catwalk.Pricing{}
		inputPrice, err := strconv.ParseFloat(model.Pricing.Prompt, 64)
		if err != nil {
			inputPrice = 0.0
		}
		pricing.Input = roundCost(inputPrice * 1_000_000)
		outputPrice, err := strconv.ParseFloat(model.Pricing.Completion, 64)
		if err != nil {
			outputPrice = 0.0
		}
		pricing.Output = roundCost(outputPrice * 1_000_000)
		cacheHitPrice, err := strconv.ParseFloat(model.Pricing.InputCacheRead, 64)
		if err != nil {
			cacheHitPrice = 0.0
		}
		pricing.CacheHit = roundCost(cacheHitPrice * 1_000_000)

		m := catwalk.Model{
			ID:               model.ID,
			Name:             model.Name,
			Pricing:          pricing,
			ContextWindow:    model.ContextWindow,
			DefaultMaxTokens: model.MaxCompletionTokens,
			Reasoning:        reasoning,
			Capabilities:     catwalk.Capabilities{Vision: supportsImages},
		}

		groqProvider.Models = append(groqProvider.Models, m)
	}

	slices.SortFunc(groqProvider.Models, func(a, b catwalk.Model) int {
		if a.Name == b.Name {
			return strings.Compare(a.ID, b.ID)
		}
		return strings.Compare(a.Name, b.Name)
	})

	// save the json in internal/providers/config/groq.json
	data, err := json.MarshalIndent(groqProvider, "", "  ")
	if err != nil {
		log.Fatal("Error marshaling Groq provider:", err)
	}
	// write to file
	if err := os.WriteFile("internal/providers/configs/groq.json", data, 0o600); err != nil {
		log.Fatal("Error writing Groq provider config:", err)
	}
}
