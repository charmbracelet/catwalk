// Package main provides a command-line tool to generate the configuration file
// for the OpenLux provider, which is OpenAI compatible.
//
// Prices come from the public pricing API that backs
// https://www.openlux.ai/console/models, so they follow OpenLux price changes.
// The API does not expose context windows, output limits, reasoning controls
// or cache prices, so those are kept in the model list below.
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
	"time"

	"charm.land/catwalk/v3/pkg/catwalk"
)

const pricingURL = "https://www.openlux.ai/api/pricing_new"

// pricingResponse is the subset of the public pricing API used here.
type pricingResponse struct {
	Success bool `json:"success"`
	Data    []struct {
		ModelName       string   `json:"model_name"`
		QuotaType       int      `json:"quota_type"`
		ModelRatio      float64  `json:"model_ratio"`
		CompletionRatio float64  `json:"completion_ratio"`
		EnableGroups    []string `json:"enable_groups"`
	} `json:"data"`
	GroupRatio  map[string]float64 `json:"group_ratio"`
	UsableGroup map[string]string  `json:"usable_group"`
}

// model holds what the pricing API does not expose. Cache prices are
// multiples of the input price.
type model struct {
	id            string
	name          string
	contextWindow int64
	maxTokens     int64
	vision        bool
	reasoning     catwalk.Reasoning
	cacheHit      float64
	cacheCreate   float64
}

func toggleable(defaultLevel string, levels ...string) catwalk.Reasoning {
	return catwalk.Reasoning{
		Thinking:           catwalk.ThinkingToggleable,
		EffortLevels:       catwalk.NewEffortLevels(levels...),
		DefaultEffortLevel: defaultLevel,
	}
}

func always(defaultLevel string, levels ...string) catwalk.Reasoning {
	return catwalk.Reasoning{
		Thinking:           catwalk.ThinkingAlways,
		EffortLevels:       catwalk.NewEffortLevels(levels...),
		DefaultEffortLevel: defaultLevel,
	}
}

var fullLevels = []string{"low", "medium", "high", "xhigh", "max"}

// models is the curated list published for Crush. Reasoning was checked
// against OpenLux: claude-sonnet-5-5 still returned reasoning with effort
// "none", and the GLM and Kimi models expose no "none" effort, so they are
// marked as always thinking.
var models = []model{
	{"claude-opus-5-5", "Claude Opus 5.5", 1_000_000, 128_000, true, toggleable("medium", fullLevels...), 0.05, 1.25},
	{"claude-fable-5-2", "Claude Fable 5.2", 1_000_000, 128_000, true, toggleable("high", fullLevels...), 0.025, 1.25},
	{"claude-sonnet-5-5", "Claude Sonnet 5.5", 1_000_000, 128_000, true, always("high", fullLevels...), 0.05, 1.25},
	{"claude-haiku-5-5", "Claude Haiku 5.5", 1_000_000, 128_000, true, toggleable("medium", fullLevels...), 0.1, 1.25},
	{"gpt-6.2-astra", "GPT-6.2 Astra", 1_050_000, 128_000, true, toggleable("medium", fullLevels...), 0.05, 0},
	{"gpt-6.1-sol", "GPT-6.1 Sol", 1_050_000, 128_000, true, toggleable("medium", fullLevels...), 0.05, 0},
	{"deepseek-v4.1-flash", "DeepSeek V4.1 Flash", 1_000_000, 384_000, true, toggleable("high", "low", "high", "max"), 0.02, 0},
	{"kimi-k3", "Kimi K3", 1_048_576, 131_072, true, always("high", "low", "high", "max"), 0.1, 1},
	{"glm-5.3", "GLM-5.3", 1_000_000, 131_072, false, always("high", "low", "high", "max"), 0.185714, 0},
	{"qwen4-max", "Qwen4 Max", 1_000_000, 128_000, true, toggleable("high", "low", "high", "xhigh"), 0.05, 1.25},
}

func roundCost(v float64) float64 {
	return math.Round(v*1e6) / 1e6
}

func fetchPricing() (*pricingResponse, error) {
	client := &http.Client{Timeout: 30 * time.Second}
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, pricingURL, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("User-Agent", "Crush-Client/1.0")

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetching pricing: %w", err)
	}
	defer resp.Body.Close() //nolint:errcheck

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading pricing: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status %d: %s", resp.StatusCode, body)
	}

	var pricing pricingResponse
	if err := json.Unmarshal(body, &pricing); err != nil {
		return nil, fmt.Errorf("parsing pricing: %w", err)
	}
	if !pricing.Success || len(pricing.Data) == 0 {
		return nil, fmt.Errorf("pricing response has no models")
	}
	return &pricing, nil
}

// This is used to generate the openlux.json config file.
func main() {
	pricing, err := fetchPricing()
	if err != nil {
		log.Fatal("Error fetching OpenLux pricing:", err)
	}

	byID := make(map[string]int, len(pricing.Data))
	for i, m := range pricing.Data {
		byID[m.ModelName] = i
	}

	result := make([]catwalk.Model, 0, len(models))
	for _, m := range models {
		i, ok := byID[m.id]
		if !ok {
			log.Printf("Skipping %s: not in the OpenLux pricing API", m.id)
			continue
		}
		p := pricing.Data[i]
		if p.QuotaType != 0 {
			log.Printf("Skipping %s: not priced per token", m.id)
			continue
		}

		// The pricing page shows the price of the cheapest group open to
		// every account. A model ratio of 1 is $2 per 1M input tokens, and
		// the completion ratio is the output price over the input price.
		groupRatio := math.Inf(1)
		for _, g := range p.EnableGroups {
			if _, usable := pricing.UsableGroup[g]; !usable {
				continue
			}
			if r, ok := pricing.GroupRatio[g]; ok && r < groupRatio {
				groupRatio = r
			}
		}
		if math.IsInf(groupRatio, 1) {
			log.Printf("Skipping %s: no group open to every account", m.id)
			continue
		}
		input := p.ModelRatio * 2 * groupRatio

		result = append(result, catwalk.Model{
			ID:   m.id,
			Name: m.name,
			Pricing: catwalk.Pricing{
				Input:       roundCost(input),
				Output:      roundCost(input * p.CompletionRatio),
				CacheCreate: roundCost(input * m.cacheCreate),
				CacheHit:    roundCost(input * m.cacheHit),
			},
			ContextWindow:    m.contextWindow,
			DefaultMaxTokens: m.maxTokens,
			Reasoning:        m.reasoning,
			Capabilities:     catwalk.Capabilities{Vision: m.vision},
		})
	}

	provider := catwalk.Provider{
		Name:                "OpenLux",
		ID:                  catwalk.InferenceProviderOpenLux,
		APIKey:              "$OPENLUX_API_KEY",
		APIEndpoint:         "https://api.openlux.ai/v1",
		Type:                catwalk.TypeCompletions,
		DefaultLargeModelID: "claude-sonnet-5-5",
		DefaultSmallModelID: "claude-haiku-5-5",
		Models:              result,
	}
	for _, id := range []string{provider.DefaultLargeModelID, provider.DefaultSmallModelID} {
		if !slices.ContainsFunc(result, func(m catwalk.Model) bool { return m.ID == id }) {
			log.Fatalf("Default model %s is missing from the generated list", id)
		}
	}

	data, err := json.MarshalIndent(provider, "", "  ")
	if err != nil {
		log.Fatal("Error marshaling OpenLux provider:", err)
	}
	data = append(data, '\n')

	if err := os.WriteFile("./internal/providers/configs/openlux.json", data, 0o600); err != nil {
		log.Fatal("Error writing OpenLux provider config:", err)
	}

	fmt.Printf("OpenLux provider configuration generated with %d models\n", len(result))
}
