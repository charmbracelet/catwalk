package main

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/molecule-man/go-brrr"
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

func TestProvidersCompression(t *testing.T) {
	mux := newTestMux()
	bodies := make(map[string][]byte)

	for _, enc := range []string{"", "gzip", "br"} {
		req := httptest.NewRequest(http.MethodGet, "/v3/providers", nil)
		if enc != "" {
			req.Header.Set("Accept-Encoding", enc)
		}
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("%q: status = %d, want 200", enc, rec.Code)
		}
		if got := rec.Header().Get("Vary"); got != "Accept-Encoding" {
			t.Errorf("%q: Vary = %q, want Accept-Encoding", enc, got)
		}
		if got := rec.Header().Get("Cache-Control"); !strings.Contains(got, "s-maxage=300") {
			t.Errorf("%q: Cache-Control = %q, want shared caching", enc, got)
		}
		if got, want := rec.Header().Get("Content-Length"), strconv.Itoa(rec.Body.Len()); got != want {
			t.Errorf("%q: Content-Length = %q, want %q", enc, got, want)
		}

		body := decodeBody(t, enc, rec.Body.Bytes())
		bodies[enc] = body
	}

	if len(bodies["br"]) == 0 {
		t.Fatal("empty response body")
	}
	if !bytes.Equal(bodies["gzip"], bodies[""]) {
		t.Error("gzip response differs from identity")
	}
	if !bytes.Equal(bodies["br"], bodies[""]) {
		t.Error("brotli response differs from identity")
	}
}

func TestProvidersETagsArePerEncoding(t *testing.T) {
	mux := newTestMux()
	tags := make(map[string]string)

	for _, enc := range []string{"", "gzip", "br"} {
		req := httptest.NewRequest(http.MethodGet, "/v3/providers", nil)
		if enc != "" {
			req.Header.Set("Accept-Encoding", enc)
		}
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)

		tags[enc] = rec.Header().Get("ETag")
		if tags[enc] == "" {
			t.Fatalf("%q: missing ETag", enc)
		}
		if tags[enc] == tags[""] && enc != "" {
			t.Errorf("%q: ETag collides with the identity representation", enc)
		}
	}

	req := httptest.NewRequest(http.MethodGet, "/v3/providers", nil)
	req.Header.Set("Accept-Encoding", "br")
	req.Header.Set("If-None-Match", tags["br"])
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotModified {
		t.Fatalf("status = %d, want 304", rec.Code)
	}
	if got := rec.Header().Get("Vary"); got != "Accept-Encoding" {
		t.Errorf("304 Vary = %q, want Accept-Encoding", got)
	}
	if got := rec.Header().Get("Cache-Control"); !strings.Contains(got, "s-maxage=300") {
		t.Errorf("304 Cache-Control = %q, want shared caching", got)
	}
}

func TestProvidersHead(t *testing.T) {
	req := httptest.NewRequest(http.MethodHead, "/v3/providers", nil)
	req.Header.Set("Accept-Encoding", "br")
	rec := httptest.NewRecorder()
	newTestMux().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if rec.Body.Len() != 0 {
		t.Errorf("HEAD body length = %d, want 0", rec.Body.Len())
	}
	if rec.Header().Get("Content-Length") == "" {
		t.Error("HEAD response is missing Content-Length")
	}
}

func TestProvidersMethodNotAllowed(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/v3/providers", nil)
	rec := httptest.NewRecorder()
	newTestMux().ServeHTTP(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want 405", rec.Code)
	}
	if got := rec.Header().Get("Allow"); got != "GET, HEAD" {
		t.Errorf("Allow = %q, want GET, HEAD", got)
	}
}

func TestProvidersNotAcceptable(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/v3/providers", nil)
	req.Header.Set("Accept-Encoding", "identity;q=0, br;q=0, gzip;q=0")
	rec := httptest.NewRecorder()
	newTestMux().ServeHTTP(rec, req)

	if rec.Code != http.StatusNotAcceptable {
		t.Fatalf("status = %d, want 406", rec.Code)
	}
	if got := rec.Header().Get("Vary"); got != "Accept-Encoding" {
		t.Errorf("Vary = %q, want Accept-Encoding", got)
	}
}

func decodeBody(t *testing.T, enc string, data []byte) []byte {
	t.Helper()

	switch enc {
	case "br":
		body, err := brrr.Decompress(data)
		if err != nil {
			t.Fatalf("brotli decompress: %v", err)
		}
		return body
	case "gzip":
		reader, err := gzip.NewReader(bytes.NewReader(data))
		if err != nil {
			t.Fatalf("gzip reader: %v", err)
		}
		defer reader.Close()

		body, err := io.ReadAll(reader)
		if err != nil {
			t.Fatalf("gzip read: %v", err)
		}
		return body
	default:
		return data
	}
}
