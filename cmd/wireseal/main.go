// Package main provides a command-line tool to fetch models from Wireseal
// and generate a configuration file for the provider.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"slices"
	"strings"
	"time"

	"charm.land/catwalk/v3/internal/gen"
	"charm.land/catwalk/v3/pkg/catwalk"
)

type wiresealCapabilities struct {
	SupportsTools  bool `json:"supports_tools"`
	SupportsVision bool `json:"supports_vision"`
}

type wiresealModel struct {
	ID              string               `json:"id"`
	Name            string               `json:"name"`
	Category        string               `json:"category"`
	ContextLength   int64                `json:"context_length"`
	MaxOutputTokens int64                `json:"max_output_tokens"`
	InputModalities []string             `json:"input_modalities"`
	IsAlias         bool                 `json:"is_alias"`
	LiveAvailable   bool                 `json:"live_available"`
	Capabilities    wiresealCapabilities `json:"capabilities"`
}

type modelsResponse struct {
	Data []wiresealModel `json:"data"`
}

func displayName(m wiresealModel) string {
	if !m.IsAlias {
		if m.Name != "" {
			return m.Name
		}
		return m.ID
	}
	suffix := strings.TrimPrefix(m.ID, "wireseal/")
	parts := strings.Split(suffix, "-")
	for i, part := range parts {
		if len(part) > 0 {
			parts[i] = strings.ToUpper(part[:1]) + part[1:]
		}
	}
	return "Wireseal " + strings.Join(parts, " ")
}

func main() {
	client := &http.Client{Timeout: 30 * time.Second}
	req, err := http.NewRequestWithContext(
		context.Background(),
		http.MethodGet,
		"https://api.wireseal.dev/v1/models",
		nil,
	)
	if err != nil {
		log.Fatal("Error creating Wireseal request:", err)
	}
	req.Header.Set("User-Agent", "Crush-Client/1.0")

	resp, err := client.Do(req)
	if err != nil {
		log.Fatal("Error fetching Wireseal models:", err)
	}
	defer resp.Body.Close() //nolint:errcheck

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatal("Error reading Wireseal models response:", err)
	}

	if resp.StatusCode != http.StatusOK {
		log.Fatalf("Error fetching Wireseal models: status %d: %s", resp.StatusCode, body)
	}

	var modelsResp modelsResponse
	if err := json.Unmarshal(body, &modelsResp); err != nil {
		log.Fatal("Error parsing Wireseal models response:", err)
	}

	models := make([]catwalk.Model, 0, len(modelsResp.Data))
	for _, m := range modelsResp.Data {
		if !m.LiveAvailable || !m.Capabilities.SupportsTools {
			continue
		}
		if m.ContextLength <= 0 {
			continue
		}

		defaultMaxTokens := m.MaxOutputTokens
		if defaultMaxTokens <= 0 {
			defaultMaxTokens = min(m.ContextLength/4, 16384)
		}
		if defaultMaxTokens > 65536 {
			defaultMaxTokens = 65536
		}
		if defaultMaxTokens >= m.ContextLength {
			defaultMaxTokens = m.ContextLength / 2
		}

		reasoning := catwalk.Reasoning{Thinking: catwalk.ThinkingNever}
		if m.Category == "reasoning" {
			reasoning = catwalk.Reasoning{Thinking: catwalk.ThinkingToggleable}
		}

		hasVision := m.Capabilities.SupportsVision || slices.Contains(m.InputModalities, "image")
		hasAudio := slices.Contains(m.InputModalities, "audio")

		models = append(models, catwalk.Model{
			ID:               m.ID,
			Name:             displayName(m),
			Pricing:          catwalk.Pricing{Input: 0, Output: 0},
			ContextWindow:    m.ContextLength,
			DefaultMaxTokens: defaultMaxTokens,
			Reasoning:        reasoning,
			Capabilities: catwalk.Capabilities{
				Vision: hasVision,
				Audio:  hasAudio,
			},
		})
	}

	slices.SortFunc(models, func(a, b catwalk.Model) int {
		if a.Name == b.Name {
			return strings.Compare(a.ID, b.ID)
		}
		return strings.Compare(a.Name, b.Name)
	})

	if len(models) == 0 {
		log.Fatal("No Wireseal models matched; refusing to write an empty config")
	}

	wiresealProvider := catwalk.Provider{
		Name:                  "Wireseal",
		ID:                    catwalk.InferenceProviderWireseal,
		APIKey:                "$WIRESEAL_API_KEY",
		APIEndpoint:           "https://api.wireseal.dev/v1",
		Type:                  catwalk.TypeCompletions,
		SessionAffinityHeader: "x-wireseal-session-id",
		Models:                models,
	}

	defaultsErr := gen.SetDefaults(
		&wiresealProvider,
		[]string{"wireseal/never-stop", "wireseal/auto", "deepseek/deepseek-v4.1-flash-1214"},
		[]string{"wireseal/fast", "wireseal/subagent", "qwen/qwen4-35b-a3b"},
	)

	data, err := json.MarshalIndent(wiresealProvider, "", "  ")
	if err != nil {
		log.Fatal("Error marshaling Wireseal provider:", err)
	}
	data = append(data, '\n')

	if err := os.WriteFile("./internal/providers/configs/wireseal.json", data, 0o600); err != nil {
		log.Fatal("Error writing Wireseal provider config:", err)
	}
	if defaultsErr != nil {
		log.Fatal(defaultsErr)
	}

	fmt.Println("Wireseal provider configuration generated successfully!")
}
