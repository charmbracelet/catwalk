// Package main provides a command-line tool to update the configuration file
// for the Koi provider, which is OpenAI compatible.
//
// Prices, context windows, names and vision come from Koi's public model
// list. Reasoning settings and default max tokens are kept from the existing
// config, because the list doesn't publish effort levels.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"charm.land/catwalk/v3/pkg/catwalk"
)

const (
	modelsURL  = "https://api.koicompute.co/v1/models"
	configPath = "./internal/providers/configs/koi.json"

	maxDefaultMaxTokens = 65536
)

// KoiModel is one entry of Koi's model list.
type KoiModel struct {
	ID  string `json:"id"`
	Koi struct {
		Name            string `json:"name"`
		ContextLength   int64  `json:"context_length"`
		MaxOutputTokens int64  `json:"max_output_tokens"`
		Capabilities    struct {
			Vision    bool `json:"vision"`
			Reasoning bool `json:"reasoning"`
		} `json:"capabilities"`
		Pricing struct {
			Unit           string `json:"unit"`
			InputUSD       string `json:"input_usd"`
			OutputUSD      string `json:"output_usd"`
			CachedInputUSD string `json:"cached_input_usd"`
		} `json:"pricing"`
	} `json:"koi"`
}

// ModelsResponse is Koi's model list.
type ModelsResponse struct {
	Data []KoiModel `json:"data"`
}

func main() {
	client := &http.Client{Timeout: 30 * time.Second}
	req, _ := http.NewRequestWithContext(context.Background(), "GET", modelsURL, nil)
	req.Header.Set("User-Agent", "Crush-Client/1.0")

	resp, err := client.Do(req)
	if err != nil {
		log.Fatal("Error fetching Koi models:", err)
	}
	defer resp.Body.Close() //nolint:errcheck

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatal("Error reading Koi models response:", err)
	}
	if resp.StatusCode != http.StatusOK {
		log.Fatalf("Error fetching Koi models: status %d: %s", resp.StatusCode, body)
	}

	var modelsResp ModelsResponse
	if err := json.Unmarshal(body, &modelsResp); err != nil {
		log.Fatal("Error parsing Koi models response:", err)
	}

	existing, err := os.ReadFile(configPath)
	if err != nil {
		log.Fatal("Error reading Koi provider config:", err)
	}
	var provider catwalk.Provider
	if err := json.Unmarshal(existing, &provider); err != nil {
		log.Fatal("Error parsing Koi provider config:", err)
	}

	provider, err = update(provider, modelsResp.Data)
	if err != nil {
		log.Fatal(err)
	}

	data, err := json.MarshalIndent(provider, "", "  ")
	if err != nil {
		log.Fatal("Error marshaling Koi provider:", err)
	}
	data = append(data, '\n')

	if err := os.WriteFile(configPath, data, 0o600); err != nil {
		log.Fatal("Error writing Koi provider config:", err)
	}

	fmt.Println("Koi provider configuration generated successfully!")
}

// update returns the provider with one model per listed Koi model, in list
// order. Models Koi no longer lists are dropped.
func update(provider catwalk.Provider, listed []KoiModel) (catwalk.Provider, error) {
	// Koi lists only models on sale, so an empty list would remove every model.
	if len(listed) == 0 {
		return provider, fmt.Errorf("koi returned no models; refusing to write an empty config")
	}

	current := make(map[string]catwalk.Model, len(provider.Models))
	for _, model := range provider.Models {
		current[model.ID] = model
	}

	models := make([]catwalk.Model, 0, len(listed))
	for _, source := range listed {
		model, err := toModel(source, current[source.ID])
		if err != nil {
			return provider, err
		}
		models = append(models, model)
	}
	provider.Models = models

	if !hasModel(models, provider.DefaultLargeModelID) {
		provider.DefaultLargeModelID = models[0].ID
	}
	if !hasModel(models, provider.DefaultSmallModelID) {
		provider.DefaultSmallModelID = models[len(models)-1].ID
	}
	return provider, nil
}

func toModel(source KoiModel, model catwalk.Model) (catwalk.Model, error) {
	if source.Koi.Pricing.Unit != "per_1m_tokens" {
		return model, fmt.Errorf("koi model %s: unknown pricing unit %q", source.ID, source.Koi.Pricing.Unit)
	}
	input, err := price(source.Koi.Pricing.InputUSD)
	if err != nil {
		return model, fmt.Errorf("koi model %s input price: %w", source.ID, err)
	}
	output, err := price(source.Koi.Pricing.OutputUSD)
	if err != nil {
		return model, fmt.Errorf("koi model %s output price: %w", source.ID, err)
	}
	cached := 0.0
	if source.Koi.Pricing.CachedInputUSD != "" {
		if cached, err = price(source.Koi.Pricing.CachedInputUSD); err != nil {
			return model, fmt.Errorf("koi model %s cached input price: %w", source.ID, err)
		}
	}

	isNew := model.ID == ""
	model.ID = source.ID
	model.Name = source.Koi.Name
	if model.Name == "" {
		model.Name = source.ID
	}
	model.Pricing = catwalk.Pricing{Input: input, Output: output, CacheHit: cached}
	model.ContextWindow = source.Koi.ContextLength
	model.Capabilities.Vision = source.Koi.Capabilities.Vision

	if isNew || model.DefaultMaxTokens == 0 {
		model.DefaultMaxTokens = maxDefaultMaxTokens
	}
	if source.Koi.MaxOutputTokens > 0 && model.DefaultMaxTokens > source.Koi.MaxOutputTokens {
		model.DefaultMaxTokens = source.Koi.MaxOutputTokens
	}

	// A new model's effort levels aren't published, so it starts with
	// thinking always on and no levels until they are set by hand.
	switch {
	case !source.Koi.Capabilities.Reasoning:
		model.Reasoning = catwalk.Reasoning{Thinking: catwalk.ThinkingNever}
	case isNew || model.Reasoning.Thinking == catwalk.ThinkingNever || model.Reasoning.Thinking == "":
		model.Reasoning = catwalk.Reasoning{Thinking: catwalk.ThinkingAlways}
	}
	return model, nil
}

func price(value string) (float64, error) {
	parsed, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return 0, err
	}
	if parsed < 0 {
		return 0, fmt.Errorf("negative price %q", value)
	}
	return parsed, nil
}

func hasModel(models []catwalk.Model, id string) bool {
	for _, model := range models {
		if model.ID == id {
			return true
		}
	}
	return false
}
