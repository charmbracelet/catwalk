// Package main provides a command-line tool to fetch models from Vercel AI Gateway
// and generate a configuration file for the provider.
package main

import (
	"cmp"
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

	"charm.land/catwalk/v3/internal/gen"
	"charm.land/catwalk/v3/pkg/catwalk"
)

// Model represents a model from the Vercel API.
type Model struct {
	ID            string   `json:"id"`
	Object        string   `json:"object"`
	Created       int64    `json:"created"`
	OwnedBy       string   `json:"owned_by"`
	Name          string   `json:"name"`
	Description   string   `json:"description"`
	ContextWindow int64    `json:"context_window"`
	MaxTokens     int64    `json:"max_tokens"`
	Type          string   `json:"type"`
	Tags          []string `json:"tags"`
	Pricing       Pricing  `json:"pricing"`
}

// Pricing contains the pricing information for a model.
type Pricing struct {
	Input           string `json:"input,omitempty"`
	Output          string `json:"output,omitempty"`
	InputCacheRead  string `json:"input_cache_read,omitempty"`
	InputCacheWrite string `json:"input_cache_write,omitempty"`
	WebSearch       string `json:"web_search,omitempty"`
	Image           string `json:"image,omitempty"`
}

// ModelsResponse is the response structure for the Vercel models API.
type ModelsResponse struct {
	Object string  `json:"object"`
	Data   []Model `json:"data"`
}

func fetchVercelModels() (*ModelsResponse, error) {
	client := &http.Client{Timeout: 30 * time.Second}
	req, _ := http.NewRequestWithContext(
		context.Background(),
		"GET",
		"https://ai-gateway.vercel.sh/v1/models",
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
	modelsResp, err := fetchVercelModels()
	if err != nil {
		log.Fatal("Error fetching Vercel models:", err)
	}

	vercelProvider := catwalk.Provider{
		Name:        "Vercel",
		ID:          catwalk.InferenceProviderVercel,
		APIKey:      "$VERCEL_API_KEY",
		APIEndpoint: "https://ai-gateway.vercel.sh/v1",
		Type:        catwalk.TypeCompletions,
		Models:      []catwalk.Model{},
		DefaultHeaders: map[string]string{
			"HTTP-Referer": "https://charm.land",
			"X-Title":      "Crush",
		},
	}

	for _, model := range modelsResp.Data {
		// Only include language models, skip embedding and image models
		if model.Type != "language" {
			continue
		}

		// Skip models without tool support
		if !slices.Contains(model.Tags, "tool-use") {
			continue
		}

		// Parse pricing
		roundCost := func(v float64) float64 { return math.Round(v*1e5) / 1e5 }
		costInput := 0.0
		costOutput := 0.0
		costCacheCreate := 0.0
		costCacheHit := 0.0

		if model.Pricing.Input != "" {
			costPrompt, err := strconv.ParseFloat(model.Pricing.Input, 64)
			if err == nil {
				costInput = roundCost(costPrompt * 1_000_000)
			}
		}

		if model.Pricing.Output != "" {
			costCompletion, err := strconv.ParseFloat(model.Pricing.Output, 64)
			if err == nil {
				costOutput = roundCost(costCompletion * 1_000_000)
			}
		}

		if model.Pricing.InputCacheRead != "" {
			costCacheRead, err := strconv.ParseFloat(model.Pricing.InputCacheRead, 64)
			if err == nil {
				costCacheHit = roundCost(costCacheRead * 1_000_000)
			}
		}

		if model.Pricing.InputCacheWrite != "" {
			costCacheWrite, err := strconv.ParseFloat(model.Pricing.InputCacheWrite, 64)
			if err == nil {
				costCacheCreate = roundCost(costCacheWrite * 1_000_000)
			}
		}

		// Check if model supports reasoning
		canReason := slices.Contains(model.Tags, "reasoning")

		reasoning := catwalk.Reasoning{Thinking: catwalk.ThinkingNever}
		if canReason {
			reasoning.Thinking = catwalk.ThinkingToggleable
			var reasoningLevels []string
			var defaultReasoning string
			switch {
			case strings.HasPrefix(model.ID, "anthropic/"):
				reasoningLevels = []string{"none", "minimal", "low", "medium", "high", "xhigh"}
				defaultReasoning = "medium"
			case strings.HasPrefix(model.ID, "deepseek/deepseek-v4-flash-0731"),
				strings.HasPrefix(model.ID, "deepseek/deepseek-v4-pro-0813"):
				reasoningLevels = []string{"none", "low", "high", "max"}
				defaultReasoning = "high"
			case strings.HasPrefix(model.ID, "deepseek/deepseek-v4"):
				reasoningLevels = []string{"low", "high", "max"}
				defaultReasoning = "high"
			case model.ID == "zai/glm-5.2":
				reasoningLevels = []string{"high", "xhigh"}
				defaultReasoning = "high"
			case model.ID == "zai/glm-5.3", model.ID == "zai/glm-5.3-flash", model.ID == "zai/glm-5.4":
				reasoningLevels = []string{"low", "high", "max"}
				defaultReasoning = "high"
			case strings.HasPrefix(model.ID, "moonshotai/kimi-k2.7-code"):
				// Kimi K2.7 Code uses binary thinking (no reasoning levels).
			case strings.HasPrefix(model.ID, "moonshotai/kimi-k3"):
				reasoningLevels = []string{"low", "high", "max"}
				defaultReasoning = "high"
			case model.ID == "amazon/ergo-1.0":
				reasoningLevels = []string{"low", "medium", "high", "xhigh", "max"}
				defaultReasoning = "medium"
			case model.ID == "openai/gpt-oss-120b":
				reasoningLevels = []string{"none", "minimal", "low", "medium", "high", "xhigh", "max"}
				defaultReasoning = "medium"
			case model.ID == "thinkingmachines/inkling":
				reasoningLevels = []string{"none", "minimal", "low", "medium", "high", "xhigh"}
				defaultReasoning = "medium"
			case model.ID == "meta/muse-spark-open":
				reasoningLevels = []string{"low", "medium", "high", "xhigh"}
				defaultReasoning = "xhigh"
			case strings.HasPrefix(model.ID, "mistral/"):
				reasoningLevels = []string{"none", "high"}
				defaultReasoning = "high"
			case strings.HasPrefix(model.ID, "alibaba/qwen4"):
				reasoningLevels = []string{"none", "low", "high", "xhigh"}
				defaultReasoning = "high"
			default:
				reasoningLevels = []string{"low", "medium", "high"}
				defaultReasoning = "medium"
			}
			reasoning.EffortLevels = catwalk.NewEffortLevels(reasoningLevels...)
			reasoning.DefaultEffortLevel = defaultReasoning
		}

		// Check if model supports images
		supportsImages := slices.Contains(model.Tags, "vision")

		m := catwalk.Model{
			ID:   model.ID,
			Name: model.Name,
			Pricing: catwalk.Pricing{
				Input:       costInput,
				Output:      costOutput,
				CacheCreate: costCacheCreate,
				CacheHit:    costCacheHit,
			},
			ContextWindow:    model.ContextWindow,
			DefaultMaxTokens: cmp.Or(model.MaxTokens, model.ContextWindow/10),
			Reasoning:        reasoning,
			Capabilities:     catwalk.Capabilities{Vision: supportsImages},
		}

		vercelProvider.Models = append(vercelProvider.Models, m)
	}

	slices.SortFunc(vercelProvider.Models, func(a, b catwalk.Model) int {
		if a.Name == b.Name {
			return strings.Compare(a.ID, b.ID)
		}
		return strings.Compare(a.Name, b.Name)
	})

	// Save the JSON in internal/providers/configs/vercel.json
	defaultsErr := gen.SetDefaults(&vercelProvider, []string{"deepseek/deepseek-v4.1-flash"}, []string{"deepseek/deepseek-v4.1-flash"})

	data, err := json.MarshalIndent(vercelProvider, "", "  ")
	if err != nil {
		log.Fatal("Error marshaling Vercel provider:", err)
	}
	data = append(data, '\n')

	if err := os.WriteFile("internal/providers/configs/vercel.json", data, 0o600); err != nil {
		log.Fatal("Error writing Vercel provider config:", err)
	}
	if defaultsErr != nil {
		log.Fatal(defaultsErr)
	}

	fmt.Printf("Generated vercel.json with %d models\n", len(vercelProvider.Models))
}
