// Package main provides a command-line tool to fetch models from io.net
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
	"strings"
	"time"

	"charm.land/catwalk/v3/internal/gen"
	"charm.land/catwalk/v3/pkg/catwalk"
	xstrings "github.com/charmbracelet/x/exp/strings"
)

// Model represents a model from the io.net API.
type Model struct {
	ID                   string  `json:"id"`
	Name                 string  `json:"name"`
	MaxTokens            int     `json:"max_tokens"`
	ContextWindow        int     `json:"context_window"`
	SupportsImagesInput  bool    `json:"supports_images_input"`
	SupportsReasoning    bool    `json:"supports_reasoning"`
	InputTokenPrice      float64 `json:"input_token_price"`
	OutputTokenPrice     float64 `json:"output_token_price"`
	CacheWriteTokenPrice float64 `json:"cache_write_token_price"`
	CacheReadTokenPrice  float64 `json:"cache_read_token_price"`
}

// Response is the response structure for the io.net models API.
type Response struct {
	Data []Model `json:"data"`
}

// This is used to generate the ionet.json config file.
func main() {
	provider := catwalk.Provider{
		Name:        "io.net",
		ID:          "ionet",
		APIKey:      "$IONET_API_KEY",
		APIEndpoint: "https://api.intelligence.io.solutions/api/v1",
		Type:        catwalk.TypeCompletions,
	}

	resp, err := fetchModels(provider.APIEndpoint)
	if err != nil {
		log.Fatal("Error fetching io.net models:", err)
	}

	provider.Models = make([]catwalk.Model, 0, len(resp.Data))

	modelIDSet := make(map[string]struct{})

	for _, model := range resp.Data {
		// Avoid duplicate entries
		if _, ok := modelIDSet[model.ID]; ok {
			continue
		}
		modelIDSet[model.ID] = struct{}{}

		if !shouldSkipModel(model.ID) {
			continue
		}

		reasoning := reasoningFor(model)

		roundCost := func(v float64) float64 { return math.Round(v*1e5) / 1e5 }
		costPerTokenIn := roundCost(model.InputTokenPrice * 1_000_000)
		costPerTokenOut := roundCost(model.OutputTokenPrice * 1_000_000)
		costCacheCreate := roundCost(model.CacheWriteTokenPrice * 1_000_000)
		costCacheHit := roundCost(model.CacheReadTokenPrice * 1_000_000)

		switch model.ID {
		case "google/gemma-4-26b-a4b-it":
			model.ContextWindow = max(256000)
		}

		m := catwalk.Model{
			ID:   model.ID,
			Name: model.Name,
			Pricing: catwalk.Pricing{
				Input:       costPerTokenIn,
				Output:      costPerTokenOut,
				CacheCreate: costCacheCreate,
				CacheHit:    costCacheHit,
			},
			ContextWindow:    int64(model.ContextWindow),
			DefaultMaxTokens: defaultMaxTokens(model.MaxTokens, model.ContextWindow),
			Reasoning:        reasoning,
			Capabilities:     catwalk.Capabilities{Vision: model.SupportsImagesInput},
		}

		provider.Models = append(provider.Models, m)
	}

	slices.SortFunc(provider.Models, func(a, b catwalk.Model) int {
		if a.Name == b.Name {
			return strings.Compare(a.ID, b.ID)
		}
		return strings.Compare(a.Name, b.Name)
	})

	// Save the JSON in internal/providers/configs/ionet.json
	defaultsErr := gen.SetDefaults(&provider, []string{"moonshotai/Kimi-K3.1-Pro"}, []string{"deepseek-ai/DeepSeek-V4.1-Flash"})

	data, err := json.MarshalIndent(provider, "", "  ")
	if err != nil {
		log.Fatal("Error marshaling io.net provider:", err)
	}
	data = append(data, '\n')

	if err := os.WriteFile("internal/providers/configs/ionet.json", data, 0o600); err != nil {
		log.Fatal("Error writing io.net provider config:", err)
	}
	if defaultsErr != nil {
		log.Fatal(defaultsErr)
	}

	fmt.Printf("Generated ionet.json with %d models\n", len(provider.Models))
}

// defaultMaxTokens returns the output limit declared by the API. A tenth of the
// context window is used when none is declared, or when the declared limit would
// leave no room for the input.
func defaultMaxTokens(maxTokens, contextWindow int) int64 {
	if maxTokens <= 0 || maxTokens >= contextWindow {
		return int64(contextWindow / 10)
	}
	return int64(maxTokens)
}

func fetchModels(apiEndpoint string) (*Response, error) {
	client := &http.Client{Timeout: 30 * time.Second}

	req, err := http.NewRequestWithContext(context.Background(), "GET", apiEndpoint+"/models", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create http request: %w", err)
	}
	req.Header.Set("User-Agent", "Charm-Catwalk/1.0")

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to do http request: %w", err)
	}
	defer resp.Body.Close() //nolint:errcheck

	body, _ := io.ReadAll(resp.Body)

	// for debugging
	_ = os.MkdirAll("tmp", 0o700)
	_ = os.WriteFile("tmp/io-net-response.json", body, 0o600)

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status %d: %s", resp.StatusCode, body)
	}

	var mr Response
	if err := json.Unmarshal(body, &mr); err != nil {
		return nil, fmt.Errorf("unable to unmarshal json: %w", err)
	}
	return &mr, nil
}

// reasoningFor returns the reasoning configuration for a model, using the
// effort levels each model family supports.
func reasoningFor(model Model) catwalk.Reasoning {
	if !model.SupportsReasoning {
		return catwalk.Reasoning{Thinking: catwalk.ThinkingNever}
	}

	var reasoningLevels []string
	var defaultReasoning string
	switch {
	case model.ID == "Amazon-FMR/Ergo":
		reasoningLevels = []string{"low", "medium", "high", "xhigh", "max"}
		defaultReasoning = "medium"
	case strings.HasPrefix(model.ID, "deepseek-ai/DeepSeek-V4-Flash-0731"),
		strings.HasPrefix(model.ID, "deepseek-ai/DeepSeek-V4-Pro-0813"):
		reasoningLevels = []string{"none", "low", "high", "max"}
		defaultReasoning = "high"
	case strings.HasPrefix(model.ID, "deepseek-ai/DeepSeek-V4"):
		reasoningLevels = []string{"low", "high", "max"}
		defaultReasoning = "high"
	case strings.HasPrefix(model.ID, "openai/gpt-oss-"):
		reasoningLevels = []string{"none", "minimal", "low", "medium", "high", "xhigh", "max"}
		defaultReasoning = "medium"
	case model.ID == "zai-org/GLM-5.2":
		reasoningLevels = []string{"high", "xhigh"}
		defaultReasoning = "xhigh"
	case strings.HasPrefix(model.ID, "zai-org/GLM-5.3"):
		reasoningLevels = []string{"low", "high", "max"}
		defaultReasoning = "high"
	case model.ID == "moonshotai/Kimi-K2.7-Code":
	case strings.HasPrefix(model.ID, "moonshotai/Kimi-K3"):
		reasoningLevels = []string{"low", "high", "max"}
		defaultReasoning = "high"
	case model.ID == "Qwen/Qwen3.8-27B":
		reasoningLevels = []string{"low", "medium", "xhigh"}
		defaultReasoning = "medium"
	case strings.HasPrefix(model.ID, "Qwen/Qwen4-"):
		reasoningLevels = []string{"none", "low", "high", "xhigh"}
		defaultReasoning = "high"
	case model.ID == "thinkingmachines/inkling-2-mini":
		reasoningLevels = []string{"low", "medium", "xhigh"}
		defaultReasoning = "medium"
	default:
		reasoningLevels = []string{"low", "medium", "high"}
		defaultReasoning = "medium"
	}

	if len(reasoningLevels) == 0 {
		return catwalk.Reasoning{Thinking: catwalk.ThinkingToggleable}
	}
	return catwalk.Reasoning{
		Thinking:           catwalk.ThinkingToggleable,
		EffortLevels:       catwalk.NewEffortLevels(reasoningLevels...),
		DefaultEffortLevel: defaultReasoning,
	}
}

// shouldSkipModel return if we should skip a model, if it's not good enough
// for coding.
func shouldSkipModel(modelID string) bool {
	return !xstrings.ContainsAnyOf(
		strings.ToLower(modelID),
		"deepseek-r1",
		"llama-3.2",
		"mistral-nemo",
	)
}
