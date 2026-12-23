package main

import (
	"testing"

	"charm.land/catwalk/v3/pkg/catwalk"
)

func listed(id, name, input string, reasoning bool) KoiModel {
	var m KoiModel
	m.ID = id
	m.Koi.Name = name
	m.Koi.ContextLength = 1048576
	m.Koi.MaxOutputTokens = 131072
	m.Koi.Capabilities.Reasoning = reasoning
	m.Koi.Pricing.Unit = "per_1m_tokens"
	m.Koi.Pricing.InputUSD = input
	m.Koi.Pricing.OutputUSD = "0.120000"
	m.Koi.Pricing.CachedInputUSD = "0.001000"
	return m
}

func provider() catwalk.Provider {
	toggleable := catwalk.Reasoning{
		Thinking:           catwalk.ThinkingToggleable,
		EffortLevels:       catwalk.NewEffortLevels("low", "high", "max"),
		DefaultEffortLevel: "high",
	}
	return catwalk.Provider{
		ID:                  "koi",
		DefaultLargeModelID: "a/large",
		DefaultSmallModelID: "a/small",
		Models: []catwalk.Model{
			{ID: "a/large", Name: "Large", DefaultMaxTokens: 65536, Reasoning: toggleable},
			{ID: "a/small", Name: "Small", DefaultMaxTokens: 32768, Reasoning: toggleable},
		},
	}
}

func TestUpdateKeepsHandSetFieldsAndTakesPrices(t *testing.T) {
	got, err := update(provider(), []KoiModel{listed("a/large", "Large", "0.030000", true)})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Models) != 1 {
		t.Fatalf("got %d models, want 1 (a/small is no longer listed)", len(got.Models))
	}
	model := got.Models[0]
	if model.Pricing != (catwalk.Pricing{Input: 0.03, Output: 0.12, CacheHit: 0.001}) {
		t.Errorf("pricing = %+v", model.Pricing)
	}
	if model.Reasoning.Thinking != catwalk.ThinkingToggleable || model.Reasoning.DefaultEffortLevel != "high" {
		t.Errorf("reasoning was not kept: %+v", model.Reasoning)
	}
	if model.DefaultMaxTokens != 65536 || model.ContextWindow != 1048576 {
		t.Errorf("limits = %d / %d", model.DefaultMaxTokens, model.ContextWindow)
	}
	if got.DefaultSmallModelID != "a/large" {
		t.Errorf("default small model = %q, want a listed model", got.DefaultSmallModelID)
	}
}

func TestUpdateAddsNewModelsWithoutEffortLevels(t *testing.T) {
	got, err := update(provider(), []KoiModel{
		listed("a/large", "Large", "0.400000", true),
		listed("b/new", "New", "0.100000", true),
	})
	if err != nil {
		t.Fatal(err)
	}
	model := got.Models[1]
	if model.Name != "New" || model.DefaultMaxTokens != 65536 {
		t.Errorf("new model = %+v", model)
	}
	if model.Reasoning.Thinking != catwalk.ThinkingAlways || len(model.Reasoning.EffortLevels) != 0 {
		t.Errorf("new model reasoning = %+v", model.Reasoning)
	}
}

func TestUpdateRefusesBadLists(t *testing.T) {
	if _, err := update(provider(), nil); err == nil {
		t.Error("an empty list was accepted")
	}
	bad := listed("a/large", "Large", "free", true)
	if _, err := update(provider(), []KoiModel{bad}); err == nil {
		t.Error("a non-numeric price was accepted")
	}
}
