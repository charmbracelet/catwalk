// Package main provides a command-line tool to fetch models from Inference.net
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

const modelsEndpoint = "https://api.inference.net/v1/models"

// Model represents a model entry returned by the Inference.net /v1/models API.
type Model struct {
	ID                  string   `json:"id"`
	ContextLength       int64    `json:"context_length"`
	MaxCompletionTokens int64    `json:"max_completion_tokens"`
	MaxOutputTokens     int64    `json:"max_output_tokens"`
	SupportsTools       bool     `json:"supports_tools"`
	ReasoningEfforts    []string `json:"reasoning_efforts"`
	InputModalities     []string `json:"input_modalities"`
	SupportedEndpoints  []string `json:"supported_endpoints"`
	Pricing             *Pricing `json:"pricing"`
}

// Pricing contains per-token USD prices encoded as decimal strings.
type Pricing struct {
	Prompt         string `json:"prompt"`
	Completion     string `json:"completion"`
	InputCacheRead string `json:"input_cache_read"`
}

// ModelsResponse is the response envelope returned by GET /v1/models.
type ModelsResponse struct {
	Data []Model `json:"data"`
}

func fetchInferenceNetModels(ctx context.Context) (*ModelsResponse, error) {
	client := &http.Client{Timeout: 30 * time.Second}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, modelsEndpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("User-Agent", "Crush-Client/1.0")

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetching models: %w", err)
	}
	defer resp.Body.Close() //nolint:errcheck

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	var mr ModelsResponse
	if err := json.NewDecoder(resp.Body).Decode(&mr); err != nil {
		return nil, fmt.Errorf("decoding response: %w", err)
	}
	return &mr, nil
}

func parsePricePerMillion(raw string) float64 {
	if raw == "" {
		return 0
	}
	v, err := strconv.ParseFloat(raw, 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
		return 0
	}
	// Round to 6 decimal places to avoid floating-point noise.
	return math.Round(v*1e6*1e6) / 1e6
}

func defaultEffortLevel(efforts []string) string {
	for _, preferred := range []string{"medium", "high", "low"} {
		if slices.Contains(efforts, preferred) {
			return preferred
		}
	}
	if len(efforts) > 0 {
		return efforts[0]
	}
	return ""
}

func formatModelName(id string) string {
	base := id
	if idx := strings.LastIndex(id, "/"); idx >= 0 {
		base = id[idx+1:]
	}
	parts := strings.Split(base, "-")
	for i, part := range parts {
		if part == "" {
			continue
		}
		switch strings.ToLower(part) {
		case "gpt":
			parts[i] = "GPT"
		case "glm":
			parts[i] = "GLM"
		case "deepseek":
			parts[i] = "DeepSeek"
		case "minimax":
			parts[i] = "MiniMax"
		case "qwen", "qwen3", "qwen3.7":
			parts[i] = strings.ToUpper(part[:1]) + part[1:]
		default:
			parts[i] = strings.ToUpper(part[:1]) + part[1:]
		}
	}
	return strings.Join(parts, " ")
}

func main() {
	modelsResp, err := fetchInferenceNetModels(context.Background())
	if err != nil {
		log.Fatal("Error fetching Inference.net models:", err)
	}

	provider := catwalk.Provider{
		Name:                "Inference.net",
		ID:                  catwalk.InferenceProviderInferenceNet,
		APIKey:              "$INFERENCE_NET_API_KEY",
		APIEndpoint:         "https://api.inference.net/v1",
		Type:                catwalk.TypeCompletions,
		DefaultLargeModelID: "moonshotai/kimi-k3.1-pro",
		DefaultSmallModelID: "deepseek-v4.1-flash-1017",
		Models:              make([]catwalk.Model, 0, len(modelsResp.Data)),
	}

	seen := make(map[string]struct{}, len(modelsResp.Data))
	for _, model := range modelsResp.Data {
		if model.ID == "" || !model.SupportsTools || !slices.Contains(model.SupportedEndpoints, "chat") {
			continue
		}
		if _, dup := seen[model.ID]; dup {
			continue
		}
		seen[model.ID] = struct{}{}

		maxOut := model.MaxOutputTokens
		if maxOut <= 0 {
			maxOut = model.MaxCompletionTokens
		}
		if maxOut <= 0 {
			maxOut = 8192
		}

		var pricing catwalk.Pricing
		if model.Pricing != nil {
			pricing = catwalk.Pricing{
				Input:    parsePricePerMillion(model.Pricing.Prompt),
				Output:   parsePricePerMillion(model.Pricing.Completion),
				CacheHit: parsePricePerMillion(model.Pricing.InputCacheRead),
			}
		}

		reasoning := catwalk.Reasoning{Thinking: catwalk.ThinkingNever}
		if len(model.ReasoningEfforts) > 0 {
			reasoning = catwalk.Reasoning{
				Thinking:           catwalk.ThinkingToggleable,
				EffortLevels:       catwalk.NewEffortLevels(model.ReasoningEfforts...),
				DefaultEffortLevel: defaultEffortLevel(model.ReasoningEfforts),
			}
		}

		provider.Models = append(provider.Models, catwalk.Model{
			ID:               model.ID,
			Name:             formatModelName(model.ID),
			Pricing:          pricing,
			ContextWindow:    model.ContextLength,
			DefaultMaxTokens: maxOut,
			Reasoning:        reasoning,
			Capabilities: catwalk.Capabilities{
				Vision: slices.Contains(model.InputModalities, "image"),
				Audio:  slices.Contains(model.InputModalities, "audio"),
			},
		})
	}

	slices.SortFunc(provider.Models, func(a, b catwalk.Model) int {
		if a.Name == b.Name {
			return strings.Compare(a.ID, b.ID)
		}
		return strings.Compare(a.Name, b.Name)
	})

	data, err := json.MarshalIndent(provider, "", "  ")
	if err != nil {
		log.Fatal("Error marshaling Inference.net provider:", err)
	}
	data = append(data, '\n')

	if err := os.WriteFile("internal/providers/configs/inference-net.json", data, 0o600); err != nil {
		log.Fatal("Error writing Inference.net provider config:", err)
	}

	fmt.Printf("Generated inference-net.json with %d models\n", len(provider.Models))
}
