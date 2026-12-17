// Package main provides a command-line tool to fetch models from mittwald AI
// Hosting and generate a configuration file for the provider.
//
// The model list is read live from GET /v1/models, so new, renamed and
// retired models flow into the catalog through the scheduled sync workflow
// without any manual change. The endpoint exposes no capability flags, so
// reasoning and vision metadata come from the seed tables below for known
// ids, with conservative defaults for unknown ones.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"slices"
	"strings"
	"time"

	"charm.land/catwalk/v3/pkg/catwalk"
)

const (
	apiEndpoint = "https://llm.aihosting.mittwald.de/v1"
	outputPath  = "internal/providers/configs/mittwald.json"

	defaultLargeModelID = "DeepSeek-V4.1-Flash-1214"
	defaultSmallModelID = "Ministral-3-14B-Instruct-2512"

	// maxDefaultTokens caps the default output budget so it does not eat the
	// whole context window.
	maxDefaultTokens = 131072
)

// Model represents a model from the mittwald /v1/models endpoint.
type Model struct {
	ID              string `json:"id"`
	Mode            string `json:"mode"`
	MaxInputTokens  int64  `json:"max_input_tokens"`
	MaxOutputTokens int64  `json:"max_output_tokens"`
}

// ModelsResponse is the response structure for the mittwald models API.
type ModelsResponse struct {
	Data []Model `json:"data"`
}

// excludedModels are chat-mode models that are not usable by a coding agent.
var excludedModels = []string{
	"GLM-OCR", // OCR only, no tool calling.
}

// names maps known ids to display names. Unknown ids are shown by id.
var names = map[string]string{
	"DeepSeek-V4.1-Flash-1214":      "DeepSeek V4.1 Flash 1214",
	"Qwen4-35B-A3B-NVFP4":           "Qwen4 35B A3B NVFP4",
	"Qwen3.8-27B-NVFP4":             "Qwen3.8 27B NVFP4",
	"Qwen3.6-35B-A3B-FP8":           "Qwen3.6 35B A3B FP8",
	"Qwen3.5-122B-A10B-FP8":         "Qwen3.5 122B A10B FP8",
	"Qwen3.5-0.8B":                  "Qwen3.5 0.8B",
	"Kolibri-1.1":                   "Kolibri 1.1",
	"gpt-oss-120b":                  "GPT-OSS 120B",
	"Ministral-3-14B-Instruct-2512": "Ministral 3 14B Instruct 2512",
}

// visionModels accept image input.
var visionModels = []string{
	"DeepSeek-V4.1-Flash-1214",
	"Qwen4-35B-A3B-NVFP4",
	"Qwen3.8-27B-NVFP4",
	"Qwen3.6-35B-A3B-FP8",
	"Qwen3.5-122B-A10B-FP8",
	"Ministral-3-14B-Instruct-2512",
}

func fetchModels(ctx context.Context, apiKey string) (*ModelsResponse, error) {
	client := &http.Client{Timeout: 30 * time.Second}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, apiEndpoint+"/models", nil)
	if err != nil {
		return nil, fmt.Errorf("unable to build request: %w", err)
	}
	req.Header.Set("User-Agent", "Crush-Client/1.0")
	req.Header.Set("Authorization", "Bearer "+apiKey)

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("unable to fetch models: %w", err)
	}
	defer resp.Body.Close() //nolint:errcheck
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("unable to read response body: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status %d: %s", resp.StatusCode, body)
	}
	return parseModels(body)
}

func parseModels(body []byte) (*ModelsResponse, error) {
	var mr ModelsResponse
	if err := json.Unmarshal(body, &mr); err != nil {
		return nil, fmt.Errorf("unable to decode models: %w", err)
	}
	return &mr, nil
}

// reasoningFor returns the reasoning configuration of a model. Models that
// are not in the seed table are assumed to reason, with the common levels.
func reasoningFor(id string) catwalk.Reasoning {
	toggleable := func(def string, levels ...string) catwalk.Reasoning {
		r := catwalk.Reasoning{Thinking: catwalk.ThinkingToggleable}
		if len(levels) > 0 {
			r.EffortLevels = catwalk.NewEffortLevels(levels...)
			r.DefaultEffortLevel = def
		}
		return r
	}

	switch {
	case strings.HasPrefix(id, "DeepSeek-V4"):
		return toggleable("high", "none", "low", "high", "max")
	case strings.HasPrefix(id, "Qwen4-"):
		return toggleable("high", "none", "low", "high", "xhigh")
	case strings.HasPrefix(id, "Qwen3.8-"):
		return toggleable("xhigh", "low", "medium", "high", "xhigh")
	case strings.HasPrefix(id, "Kolibri-"):
		return toggleable("medium", "none", "low", "medium", "high")
	case strings.HasPrefix(id, "gpt-oss-"):
		return toggleable("medium", "low", "medium", "high")
	case strings.HasPrefix(id, "Qwen3.6-"), strings.HasPrefix(id, "Qwen3.5-"):
		// Binary thinking, no effort levels.
		return toggleable("")
	case strings.HasPrefix(id, "Ministral-"):
		return catwalk.Reasoning{Thinking: catwalk.ThinkingNever}
	default:
		return toggleable("medium", "low", "medium", "high")
	}
}

// defaultMaxTokens caps the default output budget at maxDefaultTokens and at a
// quarter of the context window. Missing fields fall back to a safe value.
func defaultMaxTokens(maxOutput, contextWindow int64) int64 {
	n := int64(maxDefaultTokens)
	if maxOutput > 0 {
		n = min(n, maxOutput)
	}
	if contextWindow > 0 {
		n = min(n, contextWindow/4)
	}
	return n
}

// buildProvider turns the live model list into the provider config.
func buildProvider(models []Model) catwalk.Provider {
	provider := catwalk.Provider{
		Name:                "mittwald AI Hosting",
		ID:                  catwalk.InferenceProviderMittwald,
		APIKey:              "$MITTWALD_API_KEY",
		APIEndpoint:         apiEndpoint,
		Type:                catwalk.TypeCompletions,
		DefaultLargeModelID: defaultLargeModelID,
		DefaultSmallModelID: defaultSmallModelID,
		Models:              []catwalk.Model{},
	}

	seen := make(map[string]struct{})
	for _, model := range models {
		if model.Mode != "chat" || slices.Contains(excludedModels, model.ID) {
			continue
		}
		if _, ok := seen[model.ID]; ok {
			continue
		}
		seen[model.ID] = struct{}{}

		name, ok := names[model.ID]
		if !ok {
			name = model.ID
		}
		provider.Models = append(provider.Models, catwalk.Model{
			ID:               model.ID,
			Name:             name,
			ContextWindow:    model.MaxInputTokens,
			DefaultMaxTokens: defaultMaxTokens(model.MaxOutputTokens, model.MaxInputTokens),
			Reasoning:        reasoningFor(model.ID),
			Capabilities:     catwalk.Capabilities{Vision: slices.Contains(visionModels, model.ID)},
		})
	}

	slices.SortFunc(provider.Models, func(a, b catwalk.Model) int {
		if a.Name == b.Name {
			return strings.Compare(a.ID, b.ID)
		}
		return strings.Compare(a.Name, b.Name)
	})
	return provider
}

// loadModels reads the model list from a file when given, else from the API.
func loadModels(input string) (*ModelsResponse, error) {
	if input != "" {
		body, err := os.ReadFile(input)
		if err != nil {
			return nil, fmt.Errorf("unable to read models file: %w", err)
		}
		return parseModels(body)
	}
	apiKey := os.Getenv("MITTWALD_API_KEY")
	if apiKey == "" {
		return nil, errors.New("MITTWALD_API_KEY environment variable is not set")
	}
	return fetchModels(context.Background(), apiKey)
}

func main() {
	input := flag.String("input", "", "read the /v1/models response from this file instead of calling the API (offline, no key needed)")
	flag.Parse()

	mr, err := loadModels(*input)
	if err != nil {
		log.Fatal("Error loading mittwald models:", err)
	}

	provider := buildProvider(mr.Data)
	if !slices.ContainsFunc(provider.Models, func(m catwalk.Model) bool { return m.ID == provider.DefaultLargeModelID }) {
		log.Fatalf("default large model %q is not offered by the API", provider.DefaultLargeModelID)
	}
	if !slices.ContainsFunc(provider.Models, func(m catwalk.Model) bool { return m.ID == provider.DefaultSmallModelID }) {
		log.Fatalf("default small model %q is not offered by the API", provider.DefaultSmallModelID)
	}

	data, err := json.MarshalIndent(provider, "", "  ")
	if err != nil {
		log.Fatal("Error marshaling mittwald provider:", err)
	}
	data = append(data, '\n')

	if err := os.WriteFile(outputPath, data, 0o600); err != nil {
		log.Fatal("Error writing mittwald provider config:", err)
	}
	fmt.Printf("Generated mittwald.json with %d models\n", len(provider.Models))
}
