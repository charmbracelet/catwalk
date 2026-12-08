// Package main provides a command-line tool to fetch models from FlexAI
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

// FlexAIModel represents a model from the FlexAI models endpoint.
type FlexAIModel struct {
	ID               string   `json:"id"`
	Name             string   `json:"name"`
	IsReady          bool     `json:"is_ready"`
	ContextLength    int64    `json:"context_length"`
	Pricing          *Pricing `json:"pricing"`
	Supports         []string `json:"supports"`
	Features         []string `json:"supported_features"`
	InputModalities  []string `json:"input_modalities"`
	OutputModalities []string `json:"output_modalities"`
}

// Pricing contains the pricing for a model in USD per 1M tokens.
type Pricing struct {
	Input       float64 `json:"input_per_mtok"`
	Output      float64 `json:"output_per_mtok"`
	CachedInput float64 `json:"cached_input_per_mtok"`
}

// ModelsResponse is the response structure for the FlexAI models API.
type ModelsResponse struct {
	Data []FlexAIModel `json:"data"`
}

func fetchFlexAIModels() (*ModelsResponse, error) {
	apiKey := os.Getenv("FLEXAI_API_KEY")
	if apiKey == "" {
		return nil, fmt.Errorf("FLEXAI_API_KEY environment variable is not set")
	}

	client := &http.Client{Timeout: 30 * time.Second}
	req, _ := http.NewRequestWithContext(
		context.Background(),
		"GET",
		"https://api.flex.ai/v1/models",
		nil,
	)
	req.Header.Set("User-Agent", "Crush-Client/1.0")
	req.Header.Set("Authorization", "Bearer "+apiKey)

	resp, err := client.Do(req)
	if err != nil {
		return nil, err //nolint:wrapcheck
	}
	defer resp.Body.Close() //nolint:errcheck
	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("status %d: %s", resp.StatusCode, body)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("unable to read response body: %w", err)
	}

	_ = os.MkdirAll("tmp", 0o700)
	_ = os.WriteFile("tmp/flexai-response.json", body, 0o600)

	var mr ModelsResponse
	if err := json.Unmarshal(body, &mr); err != nil {
		return nil, err //nolint:wrapcheck
	}
	return &mr, nil
}

// thinking maps the model's advertised thinking mode to catwalk's.
func thinking(m FlexAIModel) catwalk.Thinking {
	switch {
	case !slices.Contains(m.Features, "reasoning"):
		return catwalk.ThinkingNever
	case slices.Contains(m.Supports, "always_thinking"):
		return catwalk.ThinkingAlways
	default:
		return catwalk.ThinkingToggleable
	}
}

func main() {
	modelsResp, err := fetchFlexAIModels()
	if err != nil {
		log.Fatal("Error fetching FlexAI models:", err)
	}

	flexAIProvider := catwalk.Provider{
		Name:                "FlexAI",
		ID:                  catwalk.InferenceProviderFlexAI,
		APIKey:              "$FLEXAI_API_KEY",
		APIEndpoint:         "https://api.flex.ai/v1",
		Type:                catwalk.TypeCompletions,
		DefaultLargeModelID: "DeepSeek-V4-Flash-0731",
		DefaultSmallModelID: "gpt-oss-120b",
		Models:              []catwalk.Model{},
	}

	for _, model := range modelsResp.Data {
		// Chat models that can call tools only: embedding, rerank, image,
		// speech, video, OCR and moderation models are left out.
		if !model.IsReady || model.Pricing == nil {
			continue
		}
		if !slices.Contains(model.Supports, "chat") || !slices.Contains(model.Features, "tools") {
			continue
		}
		if !slices.Contains(model.InputModalities, "text") || !slices.Contains(model.OutputModalities, "text") {
			continue
		}

		m := catwalk.Model{
			ID:   model.ID,
			Name: model.Name,
			Pricing: catwalk.Pricing{
				Input:    model.Pricing.Input,
				Output:   model.Pricing.Output,
				CacheHit: model.Pricing.CachedInput,
			},
			ContextWindow:    model.ContextLength,
			DefaultMaxTokens: min(32768, model.ContextLength/4),
			Reasoning:        catwalk.Reasoning{Thinking: thinking(model)},
			Capabilities: catwalk.Capabilities{
				Vision: slices.Contains(model.InputModalities, "image"),
				Audio:  slices.Contains(model.InputModalities, "audio"),
			},
		}

		flexAIProvider.Models = append(flexAIProvider.Models, m)
	}

	slices.SortFunc(flexAIProvider.Models, func(a, b catwalk.Model) int {
		if a.Name == b.Name {
			return strings.Compare(a.ID, b.ID)
		}
		return strings.Compare(a.Name, b.Name)
	})

	data, err := json.MarshalIndent(flexAIProvider, "", "  ")
	if err != nil {
		log.Fatal("Error marshaling FlexAI provider:", err)
	}
	data = append(data, '\n')

	if err := os.WriteFile("internal/providers/configs/flexai.json", data, 0o600); err != nil {
		log.Fatal("Error writing FlexAI provider config:", err)
	}

	fmt.Printf("Generated flexai.json with %d models\n", len(flexAIProvider.Models))
}
