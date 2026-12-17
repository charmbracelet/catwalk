package main

import (
	"testing"

	"charm.land/catwalk/v3/pkg/catwalk"
)

func int64Ptr(v int64) *int64 {
	return &v
}

func float64Ptr(v float64) *float64 {
	return &v
}

func TestResolvePricing(t *testing.T) {
	t.Parallel()

	offers := []providerOffer{
		{
			Slug:      "value",
			Protocols: []string{"anthropic_messages"},
			Pricing: &apiPricing{
				InputText:  &priceQuote{Value: 0.0000003, Unit: "token", Currency: "USD"},
				OutputText: &priceQuote{Value: 0.0000015, Unit: "token", Currency: "USD"},
				CacheRead:  &priceQuote{Value: 0.00000003, Unit: "token", Currency: "USD"},
				CacheWrite: &priceQuote{
					Unit:     "token",
					Currency: "USD",
					Tiers: []priceTier{
						{Value: 0.000000375, Variant: priceVariant{TTL: "5m"}},
						{Value: 0.0000006, Variant: priceVariant{TTL: "1h"}},
					},
				},
			},
		},
		{
			Slug:      "official",
			Protocols: []string{"anthropic_messages"},
			Pricing: &apiPricing{
				InputText: &priceQuote{
					Unit:     "token",
					Currency: "USD",
					Tiers: []priceTier{
						{Value: 0.000002},
						{Value: 0.000004, Variant: priceVariant{MinContext: float64Ptr(200000)}},
					},
				},
				OutputText: &priceQuote{Value: 0.00001, Unit: "token", Currency: "USD"},
				CacheRead:  &priceQuote{Value: 0.0000001, Unit: "token", Currency: "USD"},
				CacheWrite: &priceQuote{
					Unit:     "token",
					Currency: "USD",
					Tiers: []priceTier{
						{Value: 0.0000025, Variant: priceVariant{TTL: "5m"}},
						{Value: 0.000004, Variant: priceVariant{TTL: "1h"}},
						{Value: 0.000005, Variant: priceVariant{TTL: "5m", MinContext: float64Ptr(200000)}},
					},
				},
			},
		},
	}

	got := resolvePricing(offers, nil)
	if got.Input != 2 || got.Output != 10 || got.CacheCreate != 2.5 || got.CacheHit != 0.1 {
		t.Fatalf("unexpected pricing: %+v", got)
	}
}

func TestBuildModelFilteringAndRouting(t *testing.T) {
	t.Parallel()

	t.Run("routes anthropic and minimax to messages, openai to responses, others to default completions", func(t *testing.T) {
		t.Parallel()

		cases := []struct {
			canonicalID string
			wantType    catwalk.Type
		}{
			{"anthropic/claude-sonnet-5-5", catwalk.TypeMessages},
			{"minimax/minimax-m4", catwalk.TypeMessages},
			{"openai/gpt-6.2-sol", catwalk.TypeResponses},
			{"deepseek/deepseek-v4.1-flash", ""},
			{"google/gemini-4-argon", ""},
		}

		for _, tc := range cases {
			model, ok := buildModel(apiModel{
				CanonicalID:      tc.canonicalID,
				DisplayName:      tc.canonicalID,
				ModelType:        "chat",
				Status:           "active",
				ContextLength:    int64Ptr(1_000_000),
				MaxOutput:        int64Ptr(128_000),
				InputModalities:  []string{"text", "image"},
				OutputModalities: []string{"text"},
				Capabilities:     apiCapabilities{Tools: true, Reasoning: true, Vision: true},
				Providers: []providerOffer{
					{
						Slug:          "upstream",
						ContextLength: int64Ptr(1_000_000),
						MaxOutput:     int64Ptr(128_000),
						Protocols:     []string{"openai_chat", "openai_responses", "anthropic_messages"},
					},
				},
			})
			if !ok {
				t.Fatalf("expected %s to build", tc.canonicalID)
			}
			if model.Type != tc.wantType {
				t.Errorf("%s: got type %q, want %q", tc.canonicalID, model.Type, tc.wantType)
			}
		}
	})

	t.Run("skips non-chat, deprecated, and unroutable models", func(t *testing.T) {
		t.Parallel()

		skip := []apiModel{
			{
				CanonicalID:      "openai/text-embedding-3-large",
				ModelType:        "embedding",
				Status:           "active",
				ContextLength:    int64Ptr(8192),
				InputModalities:  []string{"text"},
				OutputModalities: []string{"embedding"},
				Capabilities:     apiCapabilities{Tools: false},
				Providers:        []providerOffer{{Protocols: []string{"openai_chat"}}},
			},
			{
				CanonicalID:      "anthropic/claude-deprecated",
				ModelType:        "chat",
				Status:           "deprecated",
				ContextLength:    int64Ptr(200_000),
				InputModalities:  []string{"text"},
				OutputModalities: []string{"text"},
				Capabilities:     apiCapabilities{Tools: true},
				Providers:        []providerOffer{{Protocols: []string{"anthropic_messages"}}},
			},
			{
				CanonicalID:      "vendor/no-protocols",
				ModelType:        "chat",
				Status:           "active",
				ContextLength:    int64Ptr(200_000),
				InputModalities:  []string{"text"},
				OutputModalities: []string{"text"},
				Capabilities:     apiCapabilities{Tools: true},
				Providers:        []providerOffer{{Protocols: nil}},
			},
		}

		for _, m := range skip {
			if _, ok := buildModel(m); ok {
				t.Errorf("expected %s to be skipped", m.CanonicalID)
			}
		}
	})

	t.Run("caps default_max_tokens when max_output equals context_window", func(t *testing.T) {
		t.Parallel()

		model, ok := buildModel(apiModel{
			CanonicalID:      "x-ai/grok-4.5",
			DisplayName:      "xAI: Grok 4.5",
			ModelType:        "chat",
			Status:           "active",
			ContextLength:    int64Ptr(500_000),
			MaxOutput:        int64Ptr(500_000),
			InputModalities:  []string{"text", "image"},
			OutputModalities: []string{"text"},
			Capabilities:     apiCapabilities{Tools: true, Reasoning: true, Vision: true},
			Providers: []providerOffer{
				{
					Slug:          "xai",
					ContextLength: int64Ptr(500_000),
					MaxOutput:     int64Ptr(500_000),
					Protocols:     []string{"openai_chat"},
				},
			},
		})
		if !ok {
			t.Fatal("expected model to build")
		}
		if model.DefaultMaxTokens != 50_000 {
			t.Errorf("got DefaultMaxTokens=%d, want 50000", model.DefaultMaxTokens)
		}
	})
}
