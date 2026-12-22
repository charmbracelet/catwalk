package main

import (
	"os"
	"slices"
	"testing"

	"charm.land/catwalk/v3/pkg/catwalk"
)

func loadFixture(t *testing.T) catwalk.Provider {
	t.Helper()
	body, err := os.ReadFile("testdata/models.json")
	if err != nil {
		t.Fatal(err)
	}
	mr, err := parseModels(body)
	if err != nil {
		t.Fatal(err)
	}
	return buildProvider(mr.Data)
}

func TestBuildProviderFilters(t *testing.T) {
	p := loadFixture(t)
	ids := make([]string, 0, len(p.Models))
	for _, m := range p.Models {
		ids = append(ids, m.ID)
	}
	for _, bad := range []string{"GLM-OCR", "Qwen3-Embedding-8B"} {
		if slices.Contains(ids, bad) {
			t.Errorf("%s must be filtered out", bad)
		}
	}
	if len(ids) != 9 {
		t.Errorf("want 9 chat models, got %d: %v", len(ids), ids)
	}
	for _, want := range []string{p.DefaultLargeModelID, p.DefaultSmallModelID} {
		if !slices.Contains(ids, want) {
			t.Errorf("default model %s missing", want)
		}
	}
}

func TestUnknownModelDefaults(t *testing.T) {
	p := buildProvider([]Model{{ID: "Future-Model-1", Mode: "chat", MaxInputTokens: 200000, MaxOutputTokens: 100000}})
	if len(p.Models) != 1 {
		t.Fatalf("want 1 model, got %d", len(p.Models))
	}
	m := p.Models[0]
	if !m.CanReason() || m.Capabilities.Vision {
		t.Errorf("unknown model should reason and be text only: %+v", m)
	}
	if m.DefaultMaxTokens != 50000 {
		t.Errorf("default max tokens = %d, want 50000 (context/4)", m.DefaultMaxTokens)
	}
}

func TestDefaultMaxTokens(t *testing.T) {
	tests := []struct{ out, ctx, want int64 }{
		{262144, 1048576, 131072},
		{131072, 131072, 32768},
		{32768, 256000, 32768},
		{0, 0, 131072},
	}
	for _, tt := range tests {
		if got := defaultMaxTokens(tt.out, tt.ctx); got != tt.want {
			t.Errorf("defaultMaxTokens(%d, %d) = %d, want %d", tt.out, tt.ctx, got, tt.want)
		}
	}
}
