// Package main provides a command-line tool to fetch models from Fastino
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
	"strings"
	"time"

	"charm.land/catwalk/v3/pkg/catwalk"
)

type FastinoModel struct {
	ID                 string  `json:"id"`
	Label              string  `json:"label"`
	ContextWindow      int64   `json:"context_window"`
	InputPrice         float64 `json:"input_price_per_million"`
	OutputPrice        float64 `json:"output_price_per_million"`
	TaskType           string  `json:"task_type"`
	IsChatModel        bool    `json:"is_chat_model"`
	Tier               string  `json:"tier"`
	MaxOutputTokens    int64   `json:"max_output_tokens"`
	CacheReadPrice     float64 `json:"cache_read_price_per_million"`
	CacheWritePrice    float64 `json:"cache_write_price_per_million"`
	SupportsInference  bool    `json:"supports_inference"`
	SupportsOnDemand   bool    `json:"supports_on_demand_inference"`
	SupportsImageInput bool    `json:"supports_image_input"`
	Deprecated         bool    `json:"deprecated"`
}

type FastinoResponse struct {
	Models []FastinoModel `json:"models"`
}

func roundCost(v float64) float64 {
	return math.Round(v*1e5) / 1e5
}

// pickDefault returns preferred if it is in models, otherwise the first model,
// so the defaults never point at a model the config does not contain.
func pickDefault(models []catwalk.Model, preferred string) string {
	if slices.ContainsFunc(models, func(m catwalk.Model) bool { return m.ID == preferred }) {
		return preferred
	}
	log.Printf("WARNING: default model %s not found, using %s", preferred, models[0].ID)
	return models[0].ID
}

func main() {
	client := &http.Client{Timeout: 30 * time.Second}
	req, _ := http.NewRequestWithContext(
		context.Background(),
		"GET",
		"https://api.fastino.ai/v1/base-models",
		nil,
	)
	req.Header.Set("User-Agent", "Crush-Client/1.0")

	resp, err := client.Do(req)
	if err != nil {
		log.Fatal("Error fetching Fastino models:", err)
	}
	defer resp.Body.Close() //nolint:errcheck

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatal("Error reading Fastino models response:", err)
	}

	if resp.StatusCode != http.StatusOK {
		log.Fatalf("Error fetching Fastino models: status %d: %s", resp.StatusCode, body)
	}

	_ = os.MkdirAll("tmp", 0o700)
	_ = os.WriteFile("tmp/fastino-response.json", body, 0o600)

	var respData FastinoResponse
	if err := json.Unmarshal(body, &respData); err != nil {
		log.Fatal("Error parsing Fastino models response:", err)
	}

	var models []catwalk.Model
	for _, m := range respData.Models {
		if !m.IsChatModel {
			continue
		}
		if m.TaskType != "decoder" {
			continue
		}
		if m.Deprecated || !(m.SupportsInference || m.SupportsOnDemand) {
			continue
		}

		contextWindow := m.ContextWindow
		if contextWindow == 0 {
			contextWindow = 8192
		}

		defaultMaxTokens := m.MaxOutputTokens
		if defaultMaxTokens == 0 {
			defaultMaxTokens = max(min(contextWindow/4, 128000), 4096)
		}

		isDeepSeek := strings.Contains(m.ID, "deepseek") || strings.Contains(m.Label, "DeepSeek")
		isQwen := strings.Contains(m.ID, "Qwen") || strings.Contains(m.Label, "Qwen3")

		reasoning := catwalk.Reasoning{Thinking: catwalk.ThinkingNever}
		if isDeepSeek || isQwen {
			reasoning = catwalk.Reasoning{
				Thinking:           catwalk.ThinkingToggleable,
				EffortLevels:       catwalk.NewEffortLevels("low", "medium", "high"),
				DefaultEffortLevel: "medium",
			}
		}

		model := catwalk.Model{
			ID:   m.ID,
			Name: m.Label,
			Pricing: catwalk.Pricing{
				Input:       roundCost(m.InputPrice),
				Output:      roundCost(m.OutputPrice),
				CacheCreate: roundCost(m.CacheWritePrice),
				CacheHit:    roundCost(m.CacheReadPrice),
			},
			ContextWindow:    contextWindow,
			DefaultMaxTokens: defaultMaxTokens,
			Reasoning:        reasoning,
			Capabilities:     catwalk.Capabilities{Vision: m.SupportsImageInput},
		}
		models = append(models, model)
	}

	slices.SortFunc(models, func(a, b catwalk.Model) int {
		if a.Name == b.Name {
			return strings.Compare(a.ID, b.ID)
		}
		return strings.Compare(a.Name, b.Name)
	})

	if len(models) == 0 {
		log.Fatal("No Fastino models matched; refusing to write an empty config")
	}

	fastinoProvider := catwalk.Provider{
		Name:                "Fastino",
		ID:                  catwalk.InferenceProviderFastino,
		APIKey:              "$FASTINO_API_KEY",
		APIEndpoint:         "https://api.fastino.ai/v1",
		Type:                catwalk.TypeCompletions,
		DefaultLargeModelID: pickDefault(models, "nvidia/NVIDIA-Nemotron-3.5-Super-VL-120B-A12B-NVFP4"),
		DefaultSmallModelID: pickDefault(models, "nvidia/NVIDIA-Nemotron-3.5-Lightning-30B-A3B-BF16"),
		Models:              models,
	}

	data, err := json.MarshalIndent(fastinoProvider, "", "  ")
	if err != nil {
		log.Fatal("Error marshaling Fastino provider:", err)
	}
	data = append(data, '\n')

	if err := os.WriteFile("./internal/providers/configs/fastino.json", data, 0o600); err != nil {
		log.Fatal("Error writing Fastino provider config:", err)
	}

	fmt.Println("Fastino provider configuration generated successfully!")
}
