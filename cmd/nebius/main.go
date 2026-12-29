// Package main provides a command-line tool to fetch models from Nebius Token Factory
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

// Model represents a model from the Nebius Token Factory API.
type Model struct {
	ID                string   `json:"id"`
	DisplayName       string   `json:"name"`
	ContextLength     int64    `json:"context_length"`
	SupportedFeatures []string `json:"supported_features,omitempty"`
	Pricing           Pricing  `json:"pricing"`
	Architecture      struct {
		Modality string `json:"modality"`
	} `json:"architecture"`
}

type Pricing struct {
	Prompt     string `json:"prompt"`
	Completion string `json:"completion"`
}

type ModelsResponse struct {
	Data []Model `json:"data"`
}

func (m Model) hasFeature(featureValue string) bool {
	if m.SupportedFeatures != nil {
		for _, feature := range m.SupportedFeatures {
			if strings.EqualFold(feature, featureValue) {
				return true
			}
		}
	}
	return false
}

func fetchNebiusModels() (*ModelsResponse, error) {
	client := &http.Client{Timeout: 30 * time.Second}
	req, _ := http.NewRequestWithContext(
		context.Background(),
		"GET",
		"https://api.tokenfactory.nebius.com/v1/models?verbose=true",
		nil,
	)
	req.Header.Set("User-Agent", "Crush-Client/1.0")

	// Read API key from environment variable
	apiKey := os.Getenv("NEBIUS_API_KEY")
	if apiKey == "" {
		return nil, fmt.Errorf("$NEBIUS_API_KEY is required")
	}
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
	var mr ModelsResponse
	if err := json.NewDecoder(resp.Body).Decode(&mr); err != nil {
		return nil, err //nolint:wrapcheck
	}
	return &mr, nil
}

func main() {
	modelsResp, err := fetchNebiusModels()
	if err != nil {
		log.Fatal("Error fetching Nebius models:", err)
	}

	nebiusProvider := catwalk.Provider{
		Name:        "Nebius Token Factory",
		ID:          catwalk.InferenceProviderNebius,
		APIKey:      "$NEBIUS_API_KEY",
		APIEndpoint: "https://api.tokenfactory.nebius.com/v1", // this is their default region, eu-north1
		Type:        catwalk.TypeCompletions,
	}

	for _, model := range modelsResp.Data {
		// we skip models that don't support tool calling
		if !model.hasFeature("tools") {
			continue
		}

		// Convert pricing from string to float64
		var costPerTokenIn, costPerTokenOut float64

		// Handle prompt price conversion
		promptPrice, err := strconv.ParseFloat(model.Pricing.Prompt, 64)
		if err != nil {
			promptPrice = 0.0
		}
		costPerTokenIn = math.Round(promptPrice*1_000_000*100) / 100 // Round to 2 decimal places

		// Handle completion price conversion
		completionPrice, err := strconv.ParseFloat(model.Pricing.Completion, 64)
		if err != nil {
			completionPrice = 0.0
		}
		costPerTokenOut = math.Round(completionPrice*1_000_000*100) / 100 // Round to 2 decimal places

		var (
			supportsImages = strings.Contains(strings.ToLower(model.Architecture.Modality), "image")
			reasoning      = catwalk.Reasoning{Thinking: catwalk.ThinkingNever}
		)
		if model.hasFeature("reasoning") {
			reasoning = catwalk.Reasoning{
				Thinking:           catwalk.ThinkingToggleable,
				EffortLevels:       catwalk.NewEffortLevels("low", "medium", "high"),
				DefaultEffortLevel: "medium",
			}
		}

		m := catwalk.Model{
			ID:   model.ID,
			Name: model.DisplayName,
			Pricing: catwalk.Pricing{
				Input:  costPerTokenIn,
				Output: costPerTokenOut,
			},
			ContextWindow: model.ContextLength,
			// The API exposes no output limit, so leave room for the prompt
			// and stop at the 128K most models' own docs allow.
			DefaultMaxTokens: min(model.ContextLength/4, 131072),
			Reasoning:        reasoning,
			Capabilities:     catwalk.Capabilities{Vision: supportsImages},
		}

		nebiusProvider.Models = append(nebiusProvider.Models, m)
	}

	slices.SortFunc(nebiusProvider.Models, func(a, b catwalk.Model) int {
		if a.Name == b.Name {
			return strings.Compare(a.ID, b.ID)
		}
		return strings.Compare(a.Name, b.Name)
	})

	// Save the JSON in internal/providers/configs/nebius.json
	defaultsErr := gen.SetDefaults(&nebiusProvider, []string{"zai-org/GLM-5.4", "moonshotai/Kimi-K3.1-Pro"}, []string{"zai-org/GLM-5.3-Flash", "deepseek-ai/DeepSeek-V4.1-Flash-1017"})

	data, err := json.MarshalIndent(nebiusProvider, "", "  ")
	if err != nil {
		log.Fatal("Error marshaling Nebius provider:", err)
	}
	data = append(data, '\n')

	if err := os.WriteFile("internal/providers/configs/nebius.json", data, 0o600); err != nil {
		log.Fatal("Error writing Nebius provider config:", err)
	}
	if defaultsErr != nil {
		log.Fatal(defaultsErr)
	}

	fmt.Printf("Generated nebius.json with %d models\n", len(nebiusProvider.Models))
}
