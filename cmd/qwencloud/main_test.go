package main

import (
	"slices"
	"strings"
	"testing"

	"charm.land/catwalk/v3/pkg/catwalk"
)

func TestSpecOrder(t *testing.T) {
	want := []catwalk.InferenceProvider{
		catwalk.InferenceProviderQwenCloudTokenPlan,
		catwalk.InferenceProviderQwenCloudPaygSingapore,
		catwalk.InferenceProviderQwenCloudPaygUS,
		catwalk.InferenceProviderQianwenTokenPlan,
		catwalk.InferenceProviderQianwenPaygChina,
	}
	var got []catwalk.InferenceProvider
	for _, spec := range specs {
		got = append(got, spec.id)
	}
	if !slices.Equal(got, want) {
		t.Errorf("provider order = %v, want %v", got, want)
	}
}

func TestBuildProviders(t *testing.T) {
	for _, spec := range specs {
		t.Run(string(spec.id), func(t *testing.T) {
			p, err := buildProvider(spec)
			if err != nil {
				t.Fatalf("buildProvider() error = %v", err)
			}
			if p.Name != spec.name {
				t.Errorf("name = %q, want %q", p.Name, spec.name)
			}
			if p.APIKey != spec.apiKey {
				t.Errorf("api key = %q, want %q", p.APIKey, spec.apiKey)
			}
			if p.APIEndpoint != spec.endpoint {
				t.Errorf("api endpoint = %q, want %q", p.APIEndpoint, spec.endpoint)
			}
			if p.Type != catwalk.TypeCompletions {
				t.Errorf("type = %q, want %q", p.Type, catwalk.TypeCompletions)
			}
			if p.DefaultLargeModelID != "qwen4-max" {
				t.Errorf("default large model = %q, want qwen4-max", p.DefaultLargeModelID)
			}
			if p.DefaultSmallModelID != "qwen4-35b-a3b" {
				t.Errorf("default small model = %q, want qwen4-35b-a3b", p.DefaultSmallModelID)
			}

			var ids []string
			for _, m := range p.Models {
				ids = append(ids, m.ID)
				if strings.HasPrefix(m.ID, "qwen3.7-") {
					t.Errorf("unexpected model %q", m.ID)
				}
				if strings.HasPrefix(m.ID, "deepseek-") && m.ID != "deepseek-v4.1-flash-1214" {
					t.Errorf("unexpected model %q", m.ID)
				}
				var want price
				if !spec.tokenPlan {
					var ok bool
					want, ok = prices[spec.region][m.ID]
					if !ok {
						t.Errorf("missing price for %q", m.ID)
						continue
					}
				}
				if m.Pricing != want.pricing() {
					t.Errorf("model %q pricing = %+v, want %+v", m.ID, m.Pricing, want.pricing())
				}
			}
			wantOrder := modelOrderFor(spec)
			if !slices.Equal(ids, wantOrder) {
				t.Errorf("model order = %v, want %v", ids, wantOrder)
			}
		})
	}
}

func TestModelMetadataCopiesPrimeVariants(t *testing.T) {
	prime := modelMetadata("glm-5.3-prime")
	base := modelMetadata("glm-5.3")
	if prime.ContextWindow != base.ContextWindow || prime.DefaultMaxTokens != base.DefaultMaxTokens {
		t.Errorf("glm prime metadata = %+v, want context/max copied from %+v", prime, base)
	}
	if prime.Capabilities.Vision {
		t.Error("glm-5.3-prime should not support vision")
	}
	if base.Capabilities.Vision {
		t.Error("glm-5.3 should not support vision")
	}

	kimiPrime := modelMetadata("kimi-k3.1-pro-prime")
	kimi := modelMetadata("kimi-k3.1-pro")
	if kimiPrime.ContextWindow != kimi.ContextWindow || kimiPrime.DefaultMaxTokens != kimi.DefaultMaxTokens {
		t.Errorf("kimi prime metadata = %+v, want context/max copied from %+v", kimiPrime, kimi)
	}
	if !kimiPrime.Capabilities.Vision || !kimi.Capabilities.Vision {
		t.Error("kimi k3.1 pro variants should support vision")
	}
}
