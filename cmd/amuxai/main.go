// Package main provides a command-line tool to fetch models from Amux AI
// and generate a configuration file for the provider.
package main

import (
	"bytes"
	"cmp"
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

const (
	apiEndpoint       = "https://gateway.amux.ai/v1"
	modelsEndpoint    = apiEndpoint + "/models"
	configOutputPath  = "internal/providers/configs/amuxai.json"
	defaultLargeModel = "anthropic/claude-sonnet-5-5"
	defaultSmallModel = "anthropic/claude-haiku-5-5"
	minContextWindow  = 20_000
	defaultTokensDiv  = 10
)

type flexFloat float64

func (f *flexFloat) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		*f = 0
		return nil
	}
	if len(trimmed) >= 2 && trimmed[0] == '"' && trimmed[len(trimmed)-1] == '"' {
		trimmed = trimmed[1 : len(trimmed)-1]
	}
	v, err := strconv.ParseFloat(string(trimmed), 64)
	if err != nil {
		return fmt.Errorf("parsing numeric value %q: %w", string(data), err)
	}
	if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
		return fmt.Errorf("invalid price value: %v", v)
	}
	*f = flexFloat(v)
	return nil
}

type priceVariant struct {
	MinContext *float64 `json:"minContext"`
	TTL        string   `json:"ttl"`
}

type priceTier struct {
	Value   flexFloat    `json:"value"`
	Variant priceVariant `json:"variant"`
}

type priceQuote struct {
	Value    flexFloat    `json:"value"`
	Unit     string       `json:"unit"`
	Currency string       `json:"currency"`
	Variant  priceVariant `json:"variant"`
	Tiers    []priceTier  `json:"tiers"`
}

type apiPricing struct {
	InputText  *priceQuote `json:"input_text"`
	OutputText *priceQuote `json:"output_text"`
	CacheRead  *priceQuote `json:"cache_read"`
	CacheWrite *priceQuote `json:"cache_write"`
}

type providerOffer struct {
	Slug          string      `json:"slug"`
	ContextLength *int64      `json:"context_length"`
	MaxOutput     *int64      `json:"max_output"`
	Protocols     []string    `json:"protocols"`
	Pricing       *apiPricing `json:"pricing"`
}

type apiCapabilities struct {
	Tools     bool `json:"tools"`
	Reasoning bool `json:"reasoning"`
	Vision    bool `json:"vision"`
}

type apiModel struct {
	ID               string          `json:"id"`
	CanonicalID      string          `json:"canonical_id"`
	DisplayName      string          `json:"display_name"`
	ModelType        string          `json:"model_type"`
	Status           string          `json:"status"`
	ContextLength    *int64          `json:"context_length"`
	MaxOutput        *int64          `json:"max_output"`
	InputModalities  []string        `json:"input_modalities"`
	OutputModalities []string        `json:"output_modalities"`
	Capabilities     apiCapabilities `json:"capabilities"`
	Providers        []providerOffer `json:"providers"`
	Pricing          *apiPricing     `json:"pricing"`
}

type modelsResponse struct {
	Data []apiModel `json:"data"`
}

func fetchAmuxModels(ctx context.Context) (*modelsResponse, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, modelsEndpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("User-Agent", "Crush-Client/1.0")

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetching models: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status %d: %s", resp.StatusCode, string(body))
	}

	var mr modelsResponse
	if err := json.NewDecoder(resp.Body).Decode(&mr); err != nil {
		return nil, fmt.Errorf("decoding response: %w", err)
	}
	return &mr, nil
}

func roundCost(v float64) float64 {
	return math.Round(v*1e5) / 1e5
}

func quoteBaseEntries(q *priceQuote) []priceTier {
	if q == nil || q.Unit != "token" || q.Currency != "USD" {
		return nil
	}
	raw := q.Tiers
	if len(raw) == 0 {
		raw = []priceTier{{Value: q.Value, Variant: q.Variant}}
	}
	base := make([]priceTier, 0, len(raw))
	for _, tier := range raw {
		if tier.Variant.MinContext != nil && *tier.Variant.MinContext > 0 {
			continue
		}
		base = append(base, tier)
	}
	return base
}

func maxTokenPrice(quotes []*priceQuote) float64 {
	best := 0.0
	for _, q := range quotes {
		for _, entry := range quoteBaseEntries(q) {
			price := float64(entry.Value) * 1_000_000
			if price > best {
				best = price
			}
		}
	}
	return roundCost(best)
}

func maxCacheWritePrice(quotes []*priceQuote) float64 {
	best5m := 0.0
	has5m := false
	bestPlain := 0.0
	hasPlain := false
	bestAny := 0.0

	for _, q := range quotes {
		for _, entry := range quoteBaseEntries(q) {
			price := float64(entry.Value) * 1_000_000
			if price > bestAny {
				bestAny = price
			}
			switch entry.Variant.TTL {
			case "5m":
				has5m = true
				if price > best5m {
					best5m = price
				}
			case "":
				hasPlain = true
				if price > bestPlain {
					bestPlain = price
				}
			}
		}
	}

	if has5m {
		return roundCost(best5m)
	}
	if hasPlain {
		return roundCost(bestPlain)
	}
	return roundCost(bestAny)
}

func resolvePricing(offers []providerOffer, fallback *apiPricing) catwalk.Pricing {
	pricings := make([]*apiPricing, 0, len(offers)+1)
	for _, offer := range offers {
		if offer.Pricing != nil && offer.Pricing.InputText != nil && offer.Pricing.OutputText != nil {
			pricings = append(pricings, offer.Pricing)
		}
	}
	if len(pricings) == 0 && fallback != nil && fallback.InputText != nil && fallback.OutputText != nil {
		pricings = append(pricings, fallback)
	}
	if len(pricings) == 0 {
		return catwalk.Pricing{}
	}

	inputs := make([]*priceQuote, 0, len(pricings))
	outputs := make([]*priceQuote, 0, len(pricings))
	cacheReads := make([]*priceQuote, 0, len(pricings))
	cacheWrites := make([]*priceQuote, 0, len(pricings))
	for _, p := range pricings {
		inputs = append(inputs, p.InputText)
		outputs = append(outputs, p.OutputText)
		if p.CacheRead != nil {
			cacheReads = append(cacheReads, p.CacheRead)
		}
		if p.CacheWrite != nil {
			cacheWrites = append(cacheWrites, p.CacheWrite)
		}
	}

	return catwalk.Pricing{
		Input:       maxTokenPrice(inputs),
		Output:      maxTokenPrice(outputs),
		CacheCreate: maxCacheWritePrice(cacheWrites),
		CacheHit:    maxTokenPrice(cacheReads),
	}
}

func minPositiveOfferLimit(offers []providerOffer, pick func(providerOffer) *int64, fallback *int64) int64 {
	var best int64
	for _, offer := range offers {
		v := pick(offer)
		if v == nil || *v <= 0 {
			continue
		}
		if best == 0 || *v < best {
			best = *v
		}
	}
	if best > 0 {
		return best
	}
	if fallback != nil && *fallback > 0 {
		return *fallback
	}
	return 0
}

func resolveDefaultMaxTokens(contextWindow, maxOutput int64) int64 {
	if maxOutput <= 0 || maxOutput >= contextWindow {
		return contextWindow / defaultTokensDiv
	}
	return maxOutput
}

func modelEndpointType(canonicalID string, protocols map[string]bool) (catwalk.Type, bool) {
	if (strings.HasPrefix(canonicalID, "anthropic/") || strings.HasPrefix(canonicalID, "minimax/")) && protocols["anthropic_messages"] {
		return catwalk.TypeMessages, true
	}
	if strings.HasPrefix(canonicalID, "openai/") && protocols["openai_responses"] {
		return catwalk.TypeResponses, true
	}
	if protocols["openai_chat"] {
		return "", true
	}
	return "", false
}

func buildReasoningConfig(canonicalID string, canReason bool) catwalk.Reasoning {
	if !canReason {
		return catwalk.Reasoning{Thinking: catwalk.ThinkingNever}
	}

	switch {
	case canonicalID == "anthropic/claude-haiku-4-5":
		return catwalk.Reasoning{Thinking: catwalk.ThinkingToggleable}
	case canonicalID == "anthropic/claude-opus-4-6" || canonicalID == "anthropic/claude-sonnet-4-6":
		return catwalk.Reasoning{
			Thinking:           catwalk.ThinkingToggleable,
			EffortLevels:       catwalk.NewEffortLevels("low", "medium", "high", "max"),
			DefaultEffortLevel: "high",
		}
	case canonicalID == "anthropic/claude-haiku-5-5" || canonicalID == "anthropic/claude-opus-5-5":
		return catwalk.Reasoning{
			Thinking:           catwalk.ThinkingToggleable,
			EffortLevels:       catwalk.NewEffortLevels("low", "medium", "high", "xhigh", "max"),
			DefaultEffortLevel: "medium",
		}
	case strings.HasPrefix(canonicalID, "anthropic/"):
		return catwalk.Reasoning{
			Thinking:           catwalk.ThinkingToggleable,
			EffortLevels:       catwalk.NewEffortLevels("low", "medium", "high", "xhigh", "max"),
			DefaultEffortLevel: "high",
		}
	case canonicalID == "openai/gpt-6-sol" || canonicalID == "openai/gpt-6-luna" || strings.HasPrefix(canonicalID, "openai/gpt-5.6-"):
		return catwalk.Reasoning{
			Thinking:           catwalk.ThinkingToggleable,
			EffortLevels:       catwalk.NewEffortLevels("none", "low", "medium", "high", "xhigh", "max"),
			DefaultEffortLevel: "medium",
		}
	case strings.HasPrefix(canonicalID, "openai/gpt-6"):
		return catwalk.Reasoning{
			Thinking:           catwalk.ThinkingToggleable,
			EffortLevels:       catwalk.NewEffortLevels("low", "medium", "high", "xhigh", "max"),
			DefaultEffortLevel: "medium",
		}
	case strings.HasPrefix(canonicalID, "openai/gpt-5.4") || strings.HasPrefix(canonicalID, "openai/gpt-5.5"):
		return catwalk.Reasoning{
			Thinking:           catwalk.ThinkingToggleable,
			EffortLevels:       catwalk.NewEffortLevels("low", "medium", "high", "xhigh"),
			DefaultEffortLevel: "medium",
		}
	case strings.HasPrefix(canonicalID, "deepseek/deepseek-v4"):
		return catwalk.Reasoning{
			Thinking:           catwalk.ThinkingToggleable,
			EffortLevels:       catwalk.NewEffortLevels("low", "high", "max"),
			DefaultEffortLevel: "high",
		}
	case strings.HasPrefix(canonicalID, "z-ai/glm-5."):
		return catwalk.Reasoning{
			Thinking:           catwalk.ThinkingToggleable,
			EffortLevels:       catwalk.NewEffortLevels("low", "high", "max"),
			DefaultEffortLevel: "high",
		}
	case canonicalID == "minimax/minimax-m3":
		return catwalk.Reasoning{Thinking: catwalk.ThinkingToggleable}
	case strings.HasPrefix(canonicalID, "minimax/"):
		return catwalk.Reasoning{
			Thinking:           catwalk.ThinkingAlways,
			EffortLevels:       catwalk.NewEffortLevels("low", "medium", "high", "xhigh", "max"),
			DefaultEffortLevel: "max",
		}
	case strings.HasPrefix(canonicalID, "google/gemini-3.5-") || strings.HasPrefix(canonicalID, "google/gemini-3.6-"):
		return catwalk.Reasoning{
			Thinking:           catwalk.ThinkingToggleable,
			EffortLevels:       catwalk.NewEffortLevels("minimal", "low", "medium", "high"),
			DefaultEffortLevel: "medium",
		}
	case strings.HasPrefix(canonicalID, "x-ai/grok-"):
		return catwalk.Reasoning{
			Thinking:           catwalk.ThinkingToggleable,
			EffortLevels:       catwalk.NewEffortLevels("low", "medium", "high"),
			DefaultEffortLevel: "high",
		}
	case strings.HasPrefix(canonicalID, "moonshotai/kimi-k3"):
		return catwalk.Reasoning{
			Thinking:           catwalk.ThinkingToggleable,
			EffortLevels:       catwalk.NewEffortLevels("low", "high", "max"),
			DefaultEffortLevel: "high",
		}
	default:
		return catwalk.Reasoning{
			Thinking:           catwalk.ThinkingToggleable,
			EffortLevels:       catwalk.NewEffortLevels("low", "medium", "high"),
			DefaultEffortLevel: "medium",
		}
	}
}

func buildModel(m apiModel) (catwalk.Model, bool) {
	if m.ModelType != "chat" || m.Status == "deprecated" || !m.Capabilities.Tools {
		return catwalk.Model{}, false
	}
	if !slices.Contains(m.InputModalities, "text") || !slices.Contains(m.OutputModalities, "text") {
		return catwalk.Model{}, false
	}

	canonicalID := strings.TrimSpace(cmp.Or(m.CanonicalID, m.ID))
	if canonicalID == "" {
		return catwalk.Model{}, false
	}

	activeOffers := make([]providerOffer, 0, len(m.Providers))
	protocols := make(map[string]bool)
	for _, offer := range m.Providers {
		if len(offer.Protocols) == 0 {
			continue
		}
		activeOffers = append(activeOffers, offer)
		for _, proto := range offer.Protocols {
			protocols[proto] = true
		}
	}
	if len(activeOffers) == 0 {
		return catwalk.Model{}, false
	}

	endpointType, ok := modelEndpointType(canonicalID, protocols)
	if !ok {
		return catwalk.Model{}, false
	}

	contextWindow := minPositiveOfferLimit(activeOffers, func(o providerOffer) *int64 { return o.ContextLength }, m.ContextLength)
	if contextWindow < minContextWindow {
		return catwalk.Model{}, false
	}
	maxOutput := minPositiveOfferLimit(activeOffers, func(o providerOffer) *int64 { return o.MaxOutput }, m.MaxOutput)

	supportsVision := m.Capabilities.Vision || slices.Contains(m.InputModalities, "image")

	return catwalk.Model{
		ID:               canonicalID,
		Type:             endpointType,
		Name:             cmp.Or(strings.TrimSpace(m.DisplayName), canonicalID),
		Pricing:          resolvePricing(activeOffers, m.Pricing),
		ContextWindow:    contextWindow,
		DefaultMaxTokens: resolveDefaultMaxTokens(contextWindow, maxOutput),
		Reasoning:        buildReasoningConfig(canonicalID, m.Capabilities.Reasoning),
		Capabilities:     catwalk.Capabilities{Vision: supportsVision},
	}, true
}

func buildProvider(models []apiModel) (catwalk.Provider, error) {
	provider := catwalk.Provider{
		Name:                "Amux AI",
		ID:                  catwalk.InferenceProviderAmuxAI,
		APIKey:              "$AMUX_API_KEY",
		APIEndpoint:         apiEndpoint,
		Type:                catwalk.TypeCompletions,
		DefaultLargeModelID: defaultLargeModel,
		DefaultSmallModelID: defaultSmallModel,
		Models:              make([]catwalk.Model, 0, len(models)),
	}

	seen := make(map[string]bool, len(models))
	for _, raw := range models {
		model, ok := buildModel(raw)
		if !ok || seen[model.ID] {
			continue
		}
		seen[model.ID] = true
		provider.Models = append(provider.Models, model)
	}

	if len(provider.Models) == 0 {
		return catwalk.Provider{}, fmt.Errorf("no routable chat models found")
	}
	if !seen[provider.DefaultLargeModelID] {
		return catwalk.Provider{}, fmt.Errorf("default large model %q missing from catalog", provider.DefaultLargeModelID)
	}
	if !seen[provider.DefaultSmallModelID] {
		return catwalk.Provider{}, fmt.Errorf("default small model %q missing from catalog", provider.DefaultSmallModelID)
	}

	slices.SortFunc(provider.Models, func(a, b catwalk.Model) int {
		if a.Name == b.Name {
			return strings.Compare(a.ID, b.ID)
		}
		return strings.Compare(a.Name, b.Name)
	})

	return provider, nil
}

func main() {
	modelsResp, err := fetchAmuxModels(context.Background())
	if err != nil {
		log.Fatal("Error fetching Amux AI models:", err)
	}

	provider, err := buildProvider(modelsResp.Data)
	if err != nil {
		log.Fatal("Error building Amux AI provider config:", err)
	}

	data, err := json.MarshalIndent(provider, "", "  ")
	if err != nil {
		log.Fatal("Error marshaling Amux AI provider:", err)
	}
	data = append(data, '\n')

	if err := os.WriteFile(configOutputPath, data, 0o600); err != nil {
		log.Fatal("Error writing Amux AI provider config:", err)
	}

	fmt.Printf("Generated %s with %d models\n", configOutputPath, len(provider.Models))
}
