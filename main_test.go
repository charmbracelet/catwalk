package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestProvidersV3Schema(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/v3/providers", nil)
	rec := httptest.NewRecorder()

	mux := newTestMux()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), `"pricing"`) {
		t.Errorf("v3 response should contain nested pricing object")
	}
	if strings.Contains(rec.Body.String(), `"cost_per_1m_in"`) {
		t.Errorf("v3 response should not contain legacy cost_per_1m_in field")
	}
}

func TestProvidersV2Schema(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/v2/providers", nil)
	rec := httptest.NewRecorder()

	mux := newTestMux()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d", rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(body, `"cost_per_1m_in"`) {
		t.Errorf("v2 response should contain legacy cost_per_1m_in field")
	}
	if !strings.Contains(body, `"supports_attachments"`) {
		t.Errorf("v2 response should contain legacy supports_attachments field")
	}
	if strings.Contains(body, `"pricing"`) {
		t.Errorf("v2 response should not contain nested pricing object")
	}
	if strings.Contains(body, `"session_affinity_header"`) {
		t.Errorf("v2 response should not contain session_affinity_header")
	}
	if strings.Contains(body, `"request_encoding"`) {
		t.Errorf("v2 response should not contain request_encoding")
	}

	var providers []map[string]any
	if err := json.Unmarshal([]byte(body), &providers); err != nil {
		t.Fatalf("v2 response is not valid JSON: %v", err)
	}
}

func TestProvidersV2ETag(t *testing.T) {
	mux := newTestMux()

	req := httptest.NewRequest(http.MethodGet, "/v2/providers", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	tag := rec.Header().Get("ETag")
	if tag == "" {
		t.Fatal("expected ETag header")
	}

	req = httptest.NewRequest(http.MethodGet, "/v2/providers", nil)
	req.Header.Set("If-None-Match", tag)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotModified {
		t.Fatalf("expected 304 for matching ETag, got %d", rec.Code)
	}
}

func newTestMux() http.Handler {
	return newMux()
}

func TestIndexServesHTML(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	newMux().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d", rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(strings.ToLower(body), "<!doctype html") {
		t.Errorf("index should serve HTML, got %q", trimForTest(body))
	}
}

func trimForTest(body string) string {
	if len(body) > 120 {
		return body[:120]
	}
	return body
}

func TestProvidersV2NeverReturnsV3Types(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/v2/providers", nil)
	rec := httptest.NewRecorder()
	newTestMux().ServeHTTP(rec, req)

	var providers []struct {
		ID   string `json:"id"`
		Type string `json:"type"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &providers); err != nil {
		t.Fatal(err)
	}
	if len(providers) == 0 {
		t.Fatal("no providers returned")
	}
	for _, p := range providers {
		switch p.Type {
		case "completions", "responses", "messages":
			t.Errorf("provider %q has v3-only type %q", p.ID, p.Type)
		}
	}
}
