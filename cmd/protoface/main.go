// Package main updates the Protoface provider catalog.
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
)

const apiEndpoint = "https://llm.protoface.com/v1"

type model struct {
	ID                string `json:"id"`
	ContextLength     int64  `json:"context_length"`
	DefaultMaxTokens  int64  `json:"default_max_tokens"`
	SupportsTools     bool   `json:"supports_tools"`
	SupportsVision    bool   `json:"supports_vision"`
	SupportsReasoning bool   `json:"supports_reasoning"`
	Pricing           struct {
		Input       *float64 `json:"input"`
		Output      *float64 `json:"output"`
		CachedInput *float64 `json:"cached_input"`
	} `json:"pricing"`
}

func fetchModels(ctx context.Context, endpoint string) ([]model, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint+"/models", nil)
	if err != nil {
		return nil, fmt.Errorf("creating model request: %w", err)
	}
	resp, err := (&http.Client{Timeout: 30 * time.Second}).Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetching models: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetching models: HTTP %d", resp.StatusCode)
	}
	var response struct {
		Data []model `json:"data"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 8<<20)).Decode(&response); err != nil {
		return nil, fmt.Errorf("decoding models: %w", err)
	}
	return response.Data, nil
}

func displayName(id string) string {
	names := map[string]string{
		"deepseek/deepseek-v4.1-flash-1214": "DeepSeek V4.1 Flash 1214",
		"moonshotai/kimi-k3.1-pro":          "Kimi K3.1 Pro",
		"z-ai/glm-5.3":                      "GLM 5.3",
		"z-ai/glm-5.3-flash":                "GLM 5.3 Flash",
	}
	if name, ok := names[id]; ok {
		return name
	}
	return id
}

func validPrice(price *float64) bool {
	return price != nil && *price >= 0 && !math.IsNaN(*price) && !math.IsInf(*price, 0)
}

func providerFromModels(models []model) (catwalk.Provider, error) {
	p := catwalk.Provider{
		Name: "Protoface", ID: catwalk.InferenceProviderProtoface,
		APIKey: "$PROTOFACE_API_KEY", APIEndpoint: apiEndpoint,
		Type: catwalk.TypeCompletions,
	}
	seen := make(map[string]bool)
	for _, m := range models {
		if !m.SupportsTools {
			continue
		}
		if m.ID == "" || seen[m.ID] || m.ContextLength <= 0 || m.DefaultMaxTokens <= 0 || m.DefaultMaxTokens > m.ContextLength {
			return p, fmt.Errorf("invalid model identity or limits: %q", m.ID)
		}
		if !validPrice(m.Pricing.Input) || !validPrice(m.Pricing.Output) || (m.Pricing.CachedInput != nil && !validPrice(m.Pricing.CachedInput)) {
			return p, fmt.Errorf("invalid pricing for model %q", m.ID)
		}
		seen[m.ID] = true
		pricing := catwalk.Pricing{Input: *m.Pricing.Input, Output: *m.Pricing.Output}
		if m.Pricing.CachedInput != nil {
			pricing.CacheHit = *m.Pricing.CachedInput
		}
		thinking := catwalk.ThinkingNever
		if m.SupportsReasoning {
			thinking = catwalk.ThinkingToggleable
		}
		p.Models = append(p.Models, catwalk.Model{
			ID: m.ID, Name: displayName(m.ID), Pricing: pricing,
			ContextWindow: m.ContextLength, DefaultMaxTokens: m.DefaultMaxTokens,
			Reasoning:    catwalk.Reasoning{Thinking: thinking},
			Capabilities: catwalk.Capabilities{Vision: m.SupportsVision},
		})
	}
	slices.SortFunc(p.Models, func(a, b catwalk.Model) int { return strings.Compare(a.ID, b.ID) })
	err := gen.SetDefaults(&p, []string{"deepseek/deepseek-v4.1-flash-1214"}, []string{"z-ai/glm-5.3-flash"})
	return p, err
}

func main() {
	models, err := fetchModels(context.Background(), apiEndpoint)
	if err != nil {
		log.Fatal(err)
	}
	provider, defaultsErr := providerFromModels(models)
	if len(provider.Models) == 0 {
		log.Fatal("No supported Protoface models; refusing to write an empty config")
	}
	if defaultsErr != nil && (provider.DefaultLargeModelID == "" || provider.DefaultSmallModelID == "") {
		log.Fatal(defaultsErr)
	}
	data, err := json.MarshalIndent(provider, "", "  ")
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile("internal/providers/configs/protoface.json", append(data, '\n'), 0o600); err != nil {
		log.Fatal(err)
	}
	if defaultsErr != nil {
		log.Fatal(defaultsErr)
	}
	fmt.Printf("Generated protoface.json with %d models\n", len(provider.Models))
}
