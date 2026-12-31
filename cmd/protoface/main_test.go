package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFetchAndConvertModels(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/models" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		_, _ = fmt.Fprint(w, `{"data":[
			{"id":"z-ai/glm-5.3-flash","context_length":1048576,"default_max_tokens":16384,"supports_tools":true,"supports_vision":true,"supports_reasoning":true,"pricing":{"input":0.15,"output":0.5,"cached_input":0.03},"extra":"ignored"},
			{"id":"deepseek/deepseek-v4.1-flash-1214","context_length":1048576,"default_max_tokens":16384,"supports_tools":true,"pricing":{"input":0.044,"output":0.22,"cached_input":0.0012}},
			{"id":"other-model","supports_tools":false}
		]}`)
	}))
	defer server.Close()
	models, err := fetchModels(context.Background(), server.URL)
	if err != nil {
		t.Fatal(err)
	}
	p, err := providerFromModels(models)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Models) != 2 || p.Models[0].ID != "deepseek/deepseek-v4.1-flash-1214" {
		t.Fatalf("unexpected models: %+v", p.Models)
	}
	if p.Models[0].Pricing.CacheHit != 0.0012 || p.Models[0].Pricing.Input != 0.044 || p.Models[0].Pricing.Output != 0.22 || p.Models[0].Pricing.CacheCreate != 0 {
		t.Fatalf("incorrect per-million pricing: %+v", p.Models[0].Pricing)
	}
	if !p.Models[1].Capabilities.Vision || !p.Models[1].CanReason() {
		t.Fatalf("incorrect model capabilities: %+v", p.Models[1])
	}
	if p.DefaultLargeModelID != p.Models[0].ID || p.DefaultSmallModelID != p.Models[1].ID {
		t.Fatalf("incorrect default models: %+v", p)
	}
}

func TestRejectInvalidModels(t *testing.T) {
	for _, input := range []string{
		`{"data":[]}`,
		`{"data":[{"id":"test","supports_tools":true}]}`,
		`{"data":[{"id":"test","supports_tools":true,"context_length":100,"default_max_tokens":10,"pricing":{"input":-1,"output":1}}]}`,
	} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = fmt.Fprint(w, input) }))
		models, err := fetchModels(context.Background(), server.URL)
		server.Close()
		if err != nil {
			t.Fatal(err)
		}
		if _, err := providerFromModels(models); err == nil {
			t.Errorf("accepted invalid catalog: %s", input)
		}
	}
}

func TestFetchHTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusServiceUnavailable) }))
	defer server.Close()
	if _, err := fetchModels(context.Background(), server.URL); err == nil {
		t.Fatal("accepted an unsuccessful HTTP response")
	}
}
