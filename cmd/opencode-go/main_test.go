package main

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"

	"charm.land/catwalk/v3/pkg/catwalk"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestGeneratedPricingIncludesCacheCreate(t *testing.T) {
	const body = `{"opencode-go":{"models":{"m":{"id":"m","name":"M",` +
		`"cost":{"input":2,"output":6,"cache_read":0.25,"cache_write":2.5}}}}}`

	transport := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = transport })
	http.DefaultTransport = roundTripFunc(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
	})

	t.Chdir(t.TempDir())
	if err := os.MkdirAll("internal/providers/configs", 0o700); err != nil {
		t.Fatal(err)
	}

	main()

	data, err := os.ReadFile("internal/providers/configs/opencode-go.json")
	if err != nil {
		t.Fatal(err)
	}
	var provider catwalk.Provider
	if err := json.Unmarshal(data, &provider); err != nil {
		t.Fatal(err)
	}

	want := catwalk.Pricing{Input: 2, Output: 6, CacheCreate: 2.5, CacheHit: 0.25}
	if len(provider.Models) != 1 || provider.Models[0].Pricing != want {
		t.Fatalf("got %+v, want pricing %+v", provider.Models, want)
	}
}
