package main

import (
	"reflect"
	"testing"

	"charm.land/catwalk/v3/pkg/catwalk"
)

func TestRefresh(t *testing.T) {
	original := catwalk.Provider{Models: []catwalk.Model{{ID: "route/model", Name: "Reviewed name", Reasoning: catwalk.Reasoning{Thinking: catwalk.ThinkingAlways}, Capabilities: catwalk.Capabilities{Vision: true}}}}
	valid := catalogModel{ID: "route/model", Input: "0.029", Output: "0.175", Context: 1048576, MaxOutput: 65536}
	got, err := refresh(original, catalog{Models: []catalogModel{valid, {ID: "new/model", Input: "1", Output: "2", Context: 32768, MaxOutput: 8192}}})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Models) != 1 {
		t.Fatal("unreviewed model was added")
	}
	m := got.Models[0]
	if m.Pricing.Input != 0.029 || m.Pricing.Output != 0.175 || m.ContextWindow != 1048576 || m.DefaultMaxTokens != 16384 {
		t.Fatalf("incorrect units or limits: %+v", m)
	}
	if m.Name != original.Models[0].Name || !reflect.DeepEqual(m.Reasoning, original.Models[0].Reasoning) || m.Capabilities != original.Models[0].Capabilities {
		t.Fatal("reviewed metadata changed")
	}
	if original.Models[0].ContextWindow != 0 {
		t.Fatal("input mutated")
	}
	valid.MaxOutput = 8192
	got, err = refresh(original, catalog{Models: []catalogModel{valid}})
	if err != nil || got.Models[0].DefaultMaxTokens != 8192 {
		t.Fatal("output cap not respected")
	}
}

func TestRejectInvalidCatalog(t *testing.T) {
	valid := catalogModel{ID: "route/model", Input: "0.1", Output: "1", Context: 32768, MaxOutput: 8192}
	original := catwalk.Provider{Models: []catwalk.Model{{ID: valid.ID}}}
	cases := map[string]catalog{"empty": {}, "duplicate": {Models: []catalogModel{valid, valid}}, "removed": {Models: []catalogModel{{ID: "other", Input: "1", Output: "2", Context: 1, MaxOutput: 1}}}}
	for _, price := range []string{"", "NaN", "+Inf", "-1", "oops"} {
		m := valid
		m.Input = price
		cases["input "+price] = catalog{Models: []catalogModel{m}}
		m = valid
		m.Output = price
		cases["output "+price] = catalog{Models: []catalogModel{m}}
	}
	m := valid
	m.Context = 0
	cases["context"] = catalog{Models: []catalogModel{m}}
	m = valid
	m.MaxOutput = 0
	cases["output limit"] = catalog{Models: []catalogModel{m}}
	m = valid
	m.ID = ""
	cases["ID"] = catalog{Models: []catalogModel{m}}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			got, err := refresh(original, c)
			if err == nil {
				t.Fatal("expected error")
			}
			if !reflect.DeepEqual(original, got) {
				t.Fatal("config changed on error")
			}
		})
	}
}
