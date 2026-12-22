package gen

import (
	"testing"

	"charm.land/catwalk/v3/pkg/catwalk"
)

func provider(ids ...string) *catwalk.Provider {
	p := &catwalk.Provider{ID: "test"}
	for _, id := range ids {
		p.Models = append(p.Models, catwalk.Model{ID: id})
	}
	return p
}

func TestSetDefaultsPicksFirstAvailable(t *testing.T) {
	p := provider("a", "b", "c")
	if err := SetDefaults(p, []string{"gone", "c", "b"}, []string{"b"}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p.DefaultLargeModelID != "c" || p.DefaultSmallModelID != "b" {
		t.Errorf("got %q / %q, want c / b", p.DefaultLargeModelID, p.DefaultSmallModelID)
	}
}

func TestSetDefaultsFallsBackAndErrors(t *testing.T) {
	p := provider("a", "b")
	err := SetDefaults(p, []string{"gone"}, []string{"b"})
	if err == nil {
		t.Fatal("expected an error for a missing preferred model")
	}
	if p.DefaultLargeModelID != "a" {
		t.Errorf("large = %q, want fallback to first model a", p.DefaultLargeModelID)
	}
	if p.DefaultSmallModelID != "b" {
		t.Errorf("small = %q, want b", p.DefaultSmallModelID)
	}
}

func TestSetDefaultsNoModels(t *testing.T) {
	if err := SetDefaults(provider(), []string{"a"}, []string{"a"}); err == nil {
		t.Fatal("expected an error for a provider with no models")
	}
}
