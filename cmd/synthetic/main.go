// Package main provides a command-line tool to fetch models from Synthetic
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

// ReasoningParameters describes the reasoning effort levels a model accepts.
type ReasoningParameters struct {
	Efforts []string `json:"efforts"`
}

// Model represents a model from the Synthetic API.
type Model struct {
	ID                  string              `json:"id"`
	Name                string              `json:"name"`
	DisplayName         string              `json:"display_name"`
	InputModalities     []string            `json:"input_modalities"`
	OutputModalities    []string            `json:"output_modalities"`
	ContextLength       int64               `json:"context_length"`
	MaxOutputLength     int64               `json:"max_output_length,omitempty"`
	Pricing             Pricing             `json:"pricing"`
	ReasoningParameters ReasoningParameters `json:"reasoning_parameters"`
	SupportedFeatures   []string            `json:"supported_features,omitempty"`
}

// Pricing contains the pricing information for different operations.
type Pricing struct {
	Prompt           string `json:"prompt"`
	Completion       string `json:"completion"`
	Image            string `json:"image"`
	Request          string `json:"request"`
	InputCacheReads  string `json:"input_cache_reads"`
	InputCacheWrites string `json:"input_cache_writes"`
}

// ModelsResponse is the response structure for the Synthetic models API.
type ModelsResponse struct {
	Data []Model `json:"data"`
}

// parsePrice extracts a float from Synthetic's price format (e.g. "$0.00000055").
func parsePrice(s string) float64 {
	s = strings.TrimPrefix(s, "$")
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0.0
	}
	return v
}

func roundCost(v float64) float64 {
	return math.Round(v*1e5) / 1e5
}

func getPricing(model Model) catwalk.Pricing {
	return catwalk.Pricing{
		Input:       roundCost(parsePrice(model.Pricing.Prompt) * 1_000_000),
		Output:      roundCost(parsePrice(model.Pricing.Completion) * 1_000_000),
		CacheCreate: roundCost(parsePrice(model.Pricing.InputCacheWrites) * 1_000_000),
		CacheHit:    roundCost(parsePrice(model.Pricing.InputCacheReads) * 1_000_000),
	}
}

// getReasoning copies the effort levels Synthetic publishes for the model.
func getReasoning(model Model) catwalk.Reasoning {
	if !slices.Contains(model.SupportedFeatures, "reasoning") {
		return catwalk.Reasoning{Thinking: catwalk.ThinkingNever}
	}

	reasoning := catwalk.Reasoning{Thinking: catwalk.ThinkingToggleable}
	if efforts := model.ReasoningParameters.Efforts; len(efforts) > 0 {
		reasoning.EffortLevels = catwalk.NewEffortLevels(efforts...)
		reasoning.DefaultEffortLevel = defaultEffortLevel(efforts)
	}
	return reasoning
}

// defaultEffortLevel picks the effort sent when the user has not chosen one.
func defaultEffortLevel(efforts []string) string {
	if len(efforts) == 0 {
		return ""
	}
	for _, candidate := range []string{"medium", "high"} {
		if slices.Contains(efforts, candidate) {
			return candidate
		}
	}
	return efforts[len(efforts)-1]
}

// defaultMaxTokens uses the output limit Synthetic publishes, falling back to
// a tenth of the context window when it is missing or fills the window.
func defaultMaxTokens(maxOutput, contextWindow int64) int64 {
	if maxOutput <= 0 || maxOutput >= contextWindow {
		return contextWindow / 10
	}
	return maxOutput
}

// skipReason reports why a model is left out of the config, or an empty string
// when it belongs in it. Every model the API lists is either included or
// explained in the generator's output.
func skipReason(model Model) string {
	if model.ContextLength < 20000 {
		return "context window too small"
	}
	if !slices.Contains(model.InputModalities, "text") ||
		!slices.Contains(model.OutputModalities, "text") {
		return "not a text to text model"
	}
	if !slices.Contains(model.SupportedFeatures, "tools") {
		return "no tool support"
	}
	return ""
}

func buildModel(model Model) catwalk.Model {
	return catwalk.Model{
		ID:               model.ID,
		Name:             getModelName(model),
		Pricing:          getPricing(model),
		ContextWindow:    model.ContextLength,
		DefaultMaxTokens: defaultMaxTokens(model.MaxOutputLength, model.ContextLength),
		Reasoning:        getReasoning(model),
		Capabilities:     catwalk.Capabilities{Vision: slices.Contains(model.InputModalities, "image")},
	}
}

// getModelName returns the name shown in the model picker. Aliases keep their
// ID, since their display name is whichever model they resolve to today.
func getModelName(model Model) string {
	if model.Name != model.ID && model.DisplayName != "" {
		return model.DisplayName
	}

	name := model.Name
	if idx := strings.Index(name, "/"); idx != -1 {
		name = name[idx+1:]
	}
	return strings.ReplaceAll(name, "-", " ")
}

func fetchSyntheticModels(apiEndpoint string) (*ModelsResponse, error) {
	client := &http.Client{Timeout: 30 * time.Second}
	req, err := http.NewRequestWithContext(context.Background(), "GET", apiEndpoint+"/models", nil)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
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

// This is used to generate the synthetic.json config file.
func main() {
	syntheticProvider := catwalk.Provider{
		Name:        "Synthetic",
		ID:          "synthetic",
		APIKey:      "$SYNTHETIC_API_KEY",
		APIEndpoint: "https://api.synthetic.new/openai/v1",
		Type:        catwalk.TypeCompletions,
		Models:      []catwalk.Model{},
	}

	modelsResp, err := fetchSyntheticModels(syntheticProvider.APIEndpoint)
	if err != nil {
		log.Fatal("Error fetching Synthetic models:", err)
	}

	for _, model := range modelsResp.Data {
		if reason := skipReason(model); reason != "" {
			log.Printf("Skipped %s: %s", model.ID, reason)
			continue
		}
		syntheticProvider.Models = append(syntheticProvider.Models, buildModel(model))
	}

	slices.SortFunc(syntheticProvider.Models, func(a, b catwalk.Model) int {
		if a.Name == b.Name {
			return strings.Compare(a.ID, b.ID)
		}
		return strings.Compare(a.Name, b.Name)
	})

	// Save the JSON in internal/providers/configs/synthetic.json
	defaultsErr := gen.SetDefaults(&syntheticProvider, []string{"syn:large:text"}, []string{"syn:small:text"})

	data, err := json.MarshalIndent(syntheticProvider, "", "  ")
	if err != nil {
		log.Fatal("Error marshaling Synthetic provider:", err)
	}

	if err := os.WriteFile("internal/providers/configs/synthetic.json", data, 0o600); err != nil {
		log.Fatal("Error writing Synthetic provider config:", err)
	}
	if defaultsErr != nil {
		log.Fatal(defaultsErr)
	}

	fmt.Printf("Generated synthetic.json with %d models\n", len(syntheticProvider.Models))
}
