// Package main generates the OpenCode Go provider configuration.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net/http"
	"os"
	"slices"
	"strings"
	"time"

	"charm.land/catwalk/v3/internal/gen"
	"charm.land/catwalk/v3/pkg/catwalk"
)

type PricingData struct {
	Input      float64 `json:"input"`
	Output     float64 `json:"output"`
	CacheRead  float64 `json:"cache_read,omitempty"`
	CacheWrite float64 `json:"cache_write,omitempty"`
}

type ModelLimit struct {
	Context int64 `json:"context"`
	Output  int64 `json:"output"`
}

type GoModel struct {
	ID         string      `json:"id"`
	Name       string      `json:"name"`
	Attachment bool        `json:"attachment"`
	Reasoning  bool        `json:"reasoning"`
	Cost       PricingData `json:"cost"`
	Limit      ModelLimit  `json:"limit"`
}

type GoProviderData struct {
	ID     string             `json:"id"`
	Name   string             `json:"name"`
	API    string             `json:"api"`
	Env    []string           `json:"env"`
	Models map[string]GoModel `json:"models"`
}

func fetchGoModels() (map[string]GoModel, error) {
	client := &http.Client{Timeout: 30 * time.Second}
	req, _ := http.NewRequestWithContext(context.Background(), "GET", "https://models.dev/api.json", nil)
	req.Header.Set("User-Agent", "Catwalk/1.0")

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch models: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status %d", resp.StatusCode)
	}

	var fullData map[string]json.RawMessage
	if err := json.NewDecoder(resp.Body).Decode(&fullData); err != nil {
		return nil, fmt.Errorf("failed to decode api.json: %w", err)
	}

	rawGoData, ok := fullData["opencode-go"]
	if !ok {
		return nil, fmt.Errorf("opencode-go provider not found in models.dev/api.json")
	}

	var goData GoProviderData
	if err := json.Unmarshal(rawGoData, &goData); err != nil {
		return nil, fmt.Errorf("failed to unmarshal opencode-go data: %w", err)
	}

	return goData.Models, nil
}

func main() {
	goModels, err := fetchGoModels()
	if err != nil {
		log.Fatal("Error fetching OpenCode Go models:", err)
	}

	goProvider := catwalk.Provider{
		Name:                  "OpenCode Go",
		ID:                    catwalk.InferenceProviderOpenCodeGo,
		APIKey:                "$OPENCODE_API_KEY",
		APIEndpoint:           "https://opencode.ai/zen/go/v1",
		Type:                  catwalk.TypeCompletions,
		SessionAffinityHeader: "x-opencode-session",
	}

	for _, goModel := range goModels {
		if strings.HasSuffix(goModel.ID, "-free") {
			continue
		}

		var (
			costPerTokenIn  = math.Round(goModel.Cost.Input*100) / 100
			costPerTokenOut = math.Round(goModel.Cost.Output*100) / 100
			costCacheCreate = math.Round(goModel.Cost.CacheWrite*100) / 100
			costCacheHit    = math.Round(goModel.Cost.CacheRead*100) / 100
		)

		reasoning := catwalk.Reasoning{Thinking: catwalk.ThinkingNever}
		if goModel.Reasoning {
			reasoning.Thinking = catwalk.ThinkingToggleable
			var reasoningLevels []string
			var defaultReasoningEffort string
			switch {
			case strings.Contains(goModel.ID, "deepseek-v4"):
				reasoningLevels = []string{"low", "high", "max"}
				defaultReasoningEffort = "high"
			case goModel.ID == "glm-5.3":
				reasoningLevels = []string{"low", "high", "max"}
				defaultReasoningEffort = "high"
			case goModel.ID == "glm-5.3-flash":
				reasoningLevels = []string{"low", "high", "max"}
				defaultReasoningEffort = "high"
			case goModel.ID == "qwen3.8-flash":
				reasoningLevels = []string{"low", "medium", "xhigh"}
				defaultReasoningEffort = "medium"
			case goModel.ID == "qwen3.8-max":
				reasoningLevels = []string{"low", "medium", "xhigh"}
				defaultReasoningEffort = "xhigh"
			default:
				reasoningLevels = []string{"low", "medium", "high"}
				defaultReasoningEffort = "medium"
			}
			reasoning.EffortLevels = catwalk.NewEffortLevels(reasoningLevels...)
			reasoning.DefaultEffortLevel = defaultReasoningEffort
		}

		m := catwalk.Model{
			ID:   goModel.ID,
			Name: goModel.Name,
			Type: modelEndpointType(goModel.ID),
			Pricing: catwalk.Pricing{
				Input:       costPerTokenIn,
				Output:      costPerTokenOut,
				CacheCreate: costCacheCreate,
				CacheHit:    costCacheHit,
			},
			ContextWindow:    goModel.Limit.Context,
			DefaultMaxTokens: goModel.Limit.Output,
			Reasoning:        reasoning,
			Capabilities:     catwalk.Capabilities{Vision: goModel.Attachment},
		}

		goProvider.Models = append(goProvider.Models, m)
	}

	slices.SortFunc(goProvider.Models, func(a, b catwalk.Model) int {
		if a.Name == b.Name {
			return strings.Compare(a.ID, b.ID)
		}
		return strings.Compare(a.Name, b.Name)
	})

	defaultsErr := gen.SetDefaults(&goProvider, []string{"deepseek-v4.1-flash"}, []string{"deepseek-v4.1-flash"})

	data, err := json.MarshalIndent(goProvider, "", "  ")
	if err != nil {
		log.Fatal("Error marshaling provider:", err)
	}
	data = append(data, '\n')

	if err := os.WriteFile("internal/providers/configs/opencode-go.json", data, 0o600); err != nil {
		log.Fatal("Error writing provider config:", err)
	}
	if defaultsErr != nil {
		log.Fatal(defaultsErr)
	}

	fmt.Printf("Generated opencode-go.json with %d models\n", len(goProvider.Models))
}

// modelEndpointType returns the endpoint type override for the given model, or
// the empty string when the model uses the provider's default endpoint type.
// See https://opencode.ai/docs/go.
func modelEndpointType(modelID string) catwalk.Type {
	switch {
	case isMessagesModel(modelID):
		return catwalk.TypeMessages
	case isResponsesModel(modelID):
		return catwalk.TypeResponses
	default:
		return ""
	}
}

// isMessagesModel reports whether the model is served through the Anthropic
// Messages API instead of Chat Completions.
func isMessagesModel(modelID string) bool {
	return strings.HasPrefix(modelID, "minimax-") ||
		strings.HasPrefix(modelID, "qwen3.6-") ||
		strings.HasPrefix(modelID, "qwen3.7-") ||
		strings.HasPrefix(modelID, "qwen3.8-")
}

// isResponsesModel reports whether the model is served through the OpenAI
// Responses API instead of Chat Completions.
func isResponsesModel(modelID string) bool {
	return strings.HasPrefix(modelID, "gpt-") ||
		strings.HasPrefix(modelID, "grok-") ||
		strings.HasPrefix(modelID, "muse-spark-")
}
