// Package main provides a command-line tool to fetch models from Oathbreaker AI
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

	"charm.land/catwalk/v3/internal/gen"
	"charm.land/catwalk/v3/pkg/catwalk"
)

// The models endpoint needs no API key and includes pricing and limits.
const apiEndpoint = "https://oathbreaker.ai/v1"

// aliases are older IDs that still work but serve the same model as a newer
// one, so they are left out of the list.
var aliases = []string{
	"oathbreaker-deepseek-v4.1-flash", // oathbreaker-deepseek-v4.1-flash-1214
}

// Model is a model from the public /v1/models endpoint. Prices are in dollars
// per token.
type Model struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	ContextLength   int64  `json:"context_length"`
	MaxOutputTokens int64  `json:"max_output_tokens"`
	Pricing         struct {
		Prompt         string `json:"prompt"`
		Completion     string `json:"completion"`
		InputCacheRead string `json:"input_cache_read"`
	} `json:"pricing"`
	Architecture struct {
		InputModalities []string `json:"input_modalities"`
	} `json:"architecture"`
}

// ModelsResponse is the response of the public /v1/models endpoint.
type ModelsResponse struct {
	Data []Model `json:"data"`
}

func fetchModels() (*ModelsResponse, error) {
	client := &http.Client{Timeout: 30 * time.Second}
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, apiEndpoint+"/models", nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("User-Agent", "Crush-Client/1.0")

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetching models: %w", err)
	}
	defer resp.Body.Close() //nolint:errcheck

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading models response: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status %d: %s", resp.StatusCode, body)
	}

	var mr ModelsResponse
	if err := json.Unmarshal(body, &mr); err != nil {
		return nil, fmt.Errorf("decoding models response: %w", err)
	}
	return &mr, nil
}

// perMillion converts a per-token price to dollars per 1M tokens.
func perMillion(price string) (float64, error) {
	v, err := strconv.ParseFloat(price, 64)
	if err != nil {
		return 0, fmt.Errorf("parsing price %q: %w", price, err)
	}
	return math.Round(v*1e6*1e5) / 1e5, nil
}

func pricing(m Model) (catwalk.Pricing, error) {
	input, err := perMillion(m.Pricing.Prompt)
	if err != nil {
		return catwalk.Pricing{}, err
	}
	output, err := perMillion(m.Pricing.Completion)
	if err != nil {
		return catwalk.Pricing{}, err
	}
	cacheHit, err := perMillion(m.Pricing.InputCacheRead)
	if err != nil {
		return catwalk.Pricing{}, err
	}
	return catwalk.Pricing{Input: input, Output: output, CacheHit: cacheHit}, nil
}

// reasoning returns the effort levels from https://oathbreaker.ai/docs. All
// models always reason, at high effort unless a request asks for another
// level. Hy4.1 Flash runs at high whatever the request says, so it has no
// levels to choose from.
func reasoning(id string) catwalk.Reasoning {
	if strings.HasPrefix(id, "oathbreaker-hy") {
		return catwalk.Reasoning{Thinking: catwalk.ThinkingAlways}
	}
	return catwalk.Reasoning{
		Thinking:           catwalk.ThinkingAlways,
		EffortLevels:       catwalk.NewEffortLevels("low", "high", "max"),
		DefaultEffortLevel: "high",
	}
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
	resp, err := fetchModels()
	if err != nil {
		log.Fatal("Error fetching Oathbreaker models: ", err)
	}

	var models []catwalk.Model
	for _, m := range resp.Data {
		if slices.Contains(aliases, m.ID) {
			continue
		}
		price, err := pricing(m)
		if err != nil {
			log.Fatalf("Error reading pricing of %s: %v", m.ID, err)
		}
		models = append(models, catwalk.Model{
			ID:               m.ID,
			Name:             displayName(m.Name),
			Pricing:          price,
			ContextWindow:    m.ContextLength,
			DefaultMaxTokens: m.MaxOutputTokens,
			Reasoning:        reasoning(m.ID),
			Capabilities: catwalk.Capabilities{
				Vision: slices.Contains(m.Architecture.InputModalities, "image"),
			},
		})
	}

	if len(models) == 0 {
		log.Fatal("No Oathbreaker models found; refusing to write an empty config")
	}

	slices.SortFunc(models, func(a, b catwalk.Model) int {
		if a.Name == b.Name {
			return strings.Compare(a.ID, b.ID)
		}
		return strings.Compare(a.Name, b.Name)
	})

	provider := catwalk.Provider{
		Name:        "Oathbreaker AI",
		ID:          catwalk.InferenceProviderOathbreaker,
		APIKey:      "$OATHBREAKER_API_KEY",
		APIEndpoint: apiEndpoint,
		Type:        catwalk.TypeCompletions,
		Models:      models,
	}

	defaultsErr := gen.SetDefaults(
		&provider,
		[]string{"oathbreaker-kimi-k3.1-pro", "oathbreaker-glm-5.4"},
		[]string{"oathbreaker-glm-5.3-flash", "oathbreaker-deepseek-v4.1-flash-1214"},
	)

	data, err := json.MarshalIndent(provider, "", "  ")
	if err != nil {
		log.Fatal("Error marshaling Oathbreaker provider: ", err)
	}
	data = append(data, '\n')

	if err := os.WriteFile("internal/providers/configs/oathbreaker.json", data, 0o600); err != nil {
		log.Fatal("Error writing Oathbreaker provider config: ", err)
	}
	if defaultsErr != nil {
		log.Fatal(defaultsErr)
	}

	fmt.Printf("Generated oathbreaker.json with %d models\n", len(models))
}
