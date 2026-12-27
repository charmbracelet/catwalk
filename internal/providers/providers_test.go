package providers

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"testing"

	"charm.land/catwalk/v3/pkg/catwalk"
)

func TestValidDefaultModels(t *testing.T) {
	for _, p := range GetAll() {
		t.Run(p.Name, func(t *testing.T) {
			var modelIds []string
			for _, m := range p.Models {
				modelIds = append(modelIds, m.ID)
			}
			if !slices.Contains(modelIds, p.DefaultLargeModelID) {
				t.Errorf("Default large model %q not found in provider %q", p.DefaultLargeModelID, p.Name)
			}
			if !slices.Contains(modelIds, p.DefaultSmallModelID) {
				t.Errorf("Default small model %q not found in provider %q", p.DefaultSmallModelID, p.Name)
			}
		})
	}
}

func TestKnownProvidersMatchesRegistry(t *testing.T) {
	known := catwalk.KnownProviders()

	registered := make([]catwalk.InferenceProvider, 0, len(providerRegistry))
	for _, p := range GetAll() {
		registered = append(registered, p.ID)
		if !slices.Contains(known, p.ID) {
			t.Errorf("Provider %q is registered but missing from catwalk.KnownProviders()", p.ID)
		}
	}

	for _, id := range known {
		if !slices.Contains(registered, id) {
			t.Errorf("Provider %q is in catwalk.KnownProviders() but is not registered", id)
		}
	}
}

func TestEveryConfigIsRegistered(t *testing.T) {
	var registered []catwalk.InferenceProvider
	for _, p := range GetAll() {
		registered = append(registered, p.ID)
	}

	paths, err := filepath.Glob("configs/*.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range paths {
		t.Run(filepath.Base(path), func(t *testing.T) {
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			var p catwalk.Provider
			if err := json.Unmarshal(data, &p); err != nil {
				t.Fatalf("invalid config: %v", err)
			}
			if !slices.Contains(registered, p.ID) {
				t.Errorf("Provider %q from %s is not embedded and registered in providers.go", p.ID, path)
			}
		})
	}
}

func TestValidRequestEncoding(t *testing.T) {
	known := catwalk.KnownRequestEncodings()
	for _, p := range GetAll() {
		if p.RequestEncoding == "" {
			continue
		}
		t.Run(p.Name, func(t *testing.T) {
			if !slices.Contains(known, p.RequestEncoding) {
				t.Errorf("Invalid request encoding %q in provider %q", p.RequestEncoding, p.Name)
			}
		})
	}
}

// validSessionAffinityHeader matches a lowercase HTTP header name (e.g.
// "x-opencode-session").
var validSessionAffinityHeader = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)

func TestValidSessionAffinityHeader(t *testing.T) {
	for _, p := range GetAll() {
		if p.SessionAffinityHeader == "" {
			continue
		}
		t.Run(p.Name, func(t *testing.T) {
			if !validSessionAffinityHeader.MatchString(p.SessionAffinityHeader) {
				t.Errorf("Invalid session affinity header %q in provider %q", p.SessionAffinityHeader, p.Name)
			}
		})
	}
}

func TestPopNowProvider(t *testing.T) {
	var found *catwalk.Provider
	for _, p := range GetAll() {
		if p.ID == catwalk.InferenceProviderPopNow {
			cp := p
			found = &cp
			break
		}
	}
	if found == nil {
		t.Fatal("PopNow provider not registered")
	}
	if found.APIEndpoint != "https://api.popnow.ai/v1" {
		t.Errorf("APIEndpoint = %q, want https://api.popnow.ai/v1", found.APIEndpoint)
	}
	if found.APIKey != "$POPNOW_API_KEY" {
		t.Errorf("APIKey = %q, want $POPNOW_API_KEY", found.APIKey)
	}
	if found.Type != catwalk.TypeCompletions {
		t.Errorf("Type = %q, want %q", found.Type, catwalk.TypeCompletions)
	}
	if len(found.Models) == 0 {
		t.Error("expected PopNow provider to define models")
	}
}
