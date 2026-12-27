// Package main generates the OpenCode Zen provider configuration.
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
	"strings"
	"time"

	"charm.land/catwalk/v3/internal/gen"
	"charm.land/catwalk/v3/pkg/catwalk"
)

type ZenModel struct {
	ID      string `json:"id"`
	Object  string `json:"object"`
	Created int64  `json:"created"`
	OwnedBy string `json:"owned_by"`
}

type ZenModelsResponse struct {
	Object string     `json:"object"`
	Data   []ZenModel `json:"data"`
}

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

type ModelEnrichment struct {
	Name       string      `json:"name"`
	Attachment bool        `json:"attachment"`
	Reasoning  bool        `json:"reasoning"`
	Cost       PricingData `json:"cost"`
	Limit      ModelLimit  `json:"limit"`
}

func fetchZenModels() ([]ZenModel, error) {
	apiKey := cmp.Or(os.Getenv("OPENCODE_API_KEY"), "public")

	client := &http.Client{Timeout: 30 * time.Second}
	req, _ := http.NewRequestWithContext(
		context.Background(),
		"GET",
		"https://opencode.ai/zen/v1/models",
		nil,
	)
	req.Header.Set("User-Agent", "Catwalk/1.0")
	req.Header.Set("Authorization", "Bearer "+apiKey)

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch zen models: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("status %d: %s", resp.StatusCode, body)
	}

	var mr ZenModelsResponse
	if err := json.NewDecoder(resp.Body).Decode(&mr); err != nil {
		return nil, fmt.Errorf("failed to decode zen models: %w", err)
	}

	return mr.Data, nil
}

func fetchEnrichmentData() (map[string]ModelEnrichment, error) {
	client := &http.Client{Timeout: 30 * time.Second}
	req, _ := http.NewRequestWithContext(
		context.Background(),
		"GET",
		"https://models.dev/api.json",
		nil,
	)
	req.Header.Set("User-Agent", "Catwalk/1.0")

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed fetching enrichment data: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("status %d: %s", resp.StatusCode, body)
	}

	var fullData map[string]json.RawMessage
	if err := json.NewDecoder(resp.Body).Decode(&fullData); err != nil {
		return nil, fmt.Errorf("failed to decode when fetching enrichment data: %w", err)
	}

	rawOpenCode, ok := fullData["opencode"]
	if !ok {
		return nil, fmt.Errorf("opencode provider not found in models.dev/api.json")
	}

	var openCodeData struct {
		Models map[string]ModelEnrichment `json:"models"`
	}
	if err := json.Unmarshal(rawOpenCode, &openCodeData); err != nil {
		return nil, fmt.Errorf("failed to unmarshal when fetching enrichment data: %w", err)
	}

	return openCodeData.Models, nil
}

func main() {
	zenModels, err := fetchZenModels()
	if err != nil {
		log.Fatal("Error fetching OpenCode Zen models:", err)
	}

	enrichmentData, err := fetchEnrichmentData()
	if err != nil {
		log.Fatal("Error fetching enrichment data:", err)
	}

	zenProvider := catwalk.Provider{
		Name:                  "OpenCode Zen",
		ID:                    catwalk.InferenceProviderOpenCodeZen,
		APIKey:                "$OPENCODE_API_KEY",
		APIEndpoint:           "https://opencode.ai/zen/v1",
		Type:                  catwalk.TypeCompletions,
		SessionAffinityHeader: "x-opencode-session",
	}

	for _, zenModel := range zenModels {
		if strings.HasSuffix(zenModel.ID, "-free") {
			continue
		}

		enrichment, hasEnrichment := enrichmentData[zenModel.ID]

		var costInput, costOutput, costCacheCreate, costCacheHit float64
		var contextWindow, defaultMaxTokens int64 = 200000, 20000
		var supportsImages bool
		reasoning := catwalk.Reasoning{Thinking: catwalk.ThinkingNever}
		modelName := zenModel.ID

		if hasEnrichment {
			costInput = math.Round(enrichment.Cost.Input*100) / 100
			costOutput = math.Round(enrichment.Cost.Output*100) / 100
			costCacheCreate = math.Round(enrichment.Cost.CacheWrite*100) / 100
			costCacheHit = math.Round(enrichment.Cost.CacheRead*100) / 100
			contextWindow = enrichment.Limit.Context
			defaultMaxTokens = enrichment.Limit.Output
			supportsImages = enrichment.Attachment
			modelName = enrichment.Name

			if enrichment.Reasoning {
				reasoning.Thinking = catwalk.ThinkingToggleable

				var reasoningLevels []string
				var defaultReasoningEffort string
				switch {
				case strings.Contains(zenModel.ID, "deepseek-v4"):
					reasoningLevels = []string{"low", "high", "max"}
					defaultReasoningEffort = "high"
				case zenModel.ID == "glm-5.3":
					reasoningLevels = []string{"low", "high", "max"}
					defaultReasoningEffort = "high"
				case zenModel.ID == "glm-5.3-flash":
					reasoningLevels = []string{"low", "high", "max"}
					defaultReasoningEffort = "high"
				case zenModel.ID == "qwen3.8-flash":
					reasoningLevels = []string{"low", "medium", "xhigh"}
					defaultReasoningEffort = "medium"
				case zenModel.ID == "qwen3.8-max":
					reasoningLevels = []string{"low", "medium", "xhigh"}
					defaultReasoningEffort = "xhigh"
				default:
					reasoningLevels = []string{"low", "medium", "high"}
					defaultReasoningEffort = "medium"
				}
				reasoning.EffortLevels = catwalk.NewEffortLevels(reasoningLevels...)
				reasoning.DefaultEffortLevel = defaultReasoningEffort
			}
		} else {
			log.Printf("WARNING: No enrichment found for model %s, using defaults\n", zenModel.ID)
		}

		m := catwalk.Model{
			ID:   zenModel.ID,
			Name: modelName,
			Type: modelEndpointType(zenModel.ID),
			Pricing: catwalk.Pricing{
				Input:       costInput,
				Output:      costOutput,
				CacheCreate: costCacheCreate,
				CacheHit:    costCacheHit,
			},
			ContextWindow:    contextWindow,
			DefaultMaxTokens: defaultMaxTokens,
			Reasoning:        reasoning,
			Capabilities:     catwalk.Capabilities{Vision: supportsImages},
		}

		zenProvider.Models = append(zenProvider.Models, m)
	}

	slices.SortFunc(zenProvider.Models, func(a, b catwalk.Model) int {
		if a.Name == b.Name {
			return strings.Compare(a.ID, b.ID)
		}
		return strings.Compare(a.Name, b.Name)
	})

	defaultsErr := gen.SetDefaults(&zenProvider, []string{"deepseek-v4.1-flash"}, []string{"deepseek-v4.1-flash"})

	data, err := json.MarshalIndent(zenProvider, "", "  ")
	if err != nil {
		log.Fatal("Error marshaling provider:", err)
	}
	data = append(data, '\n')

	if err := os.WriteFile("internal/providers/configs/opencode-zen.json", data, 0o600); err != nil {
		log.Fatal("Error writing provider config:", err)
	}
	if defaultsErr != nil {
		log.Fatal(defaultsErr)
	}

	fmt.Printf("Generated opencode-zen.json with %d models\n", len(zenProvider.Models))
}

// modelEndpointType returns the endpoint type override for the given model,
// or the empty string when the model uses the provider's default endpoint
// type. See https://opencode.ai/docs/zen.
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
	return strings.HasPrefix(modelID, "claude-") ||
		strings.HasPrefix(modelID, "qwen3.5-") ||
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
