package httpx

import (
	"bytes"
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/molecule-man/go-brrr"
)

func TestNegotiate(t *testing.T) {
	tests := []struct {
		name   string
		header string
		want   Encoding
		ok     bool
	}{
		{"empty header", "", Identity, true},
		{"brotli only", "br", Brotli, true},
		{"gzip only", "gzip", Gzip, true},
		{"browser list", "gzip, deflate, br, zstd", Brotli, true},
		{"lower brotli quality", "gzip;q=1, br;q=0.5", Gzip, true},
		{"equal quality prefers brotli", "gzip;q=0.5, br;q=0.5", Brotli, true},
		{"compression disabled", "br;q=0, gzip;q=0", Identity, true},
		{"wildcard", "*", Brotli, true},
		{"wildcard with explicit gzip", "gzip, *;q=0.5", Gzip, true},
		{"case and spaces", " GZIP ; q=0.8 , BR ; q=0.9", Brotli, true},
		{"malformed quality", "br;q=oops", Brotli, true},
		{"identity preferred", "identity;q=0.5, br;q=0", Identity, true},
		{"everything rejected", "identity;q=0, br;q=0, gzip;q=0", Identity, false},
		{"identity rejected only", "identity;q=0", Identity, false},
		{"wildcard rejected", "*;q=0", Identity, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			if tt.header != "" {
				req.Header.Set("Accept-Encoding", tt.header)
			}
			got, ok := Negotiate(req)
			if got != tt.want || ok != tt.ok {
				t.Errorf("Negotiate(%q) = %q, %v, want %q, %v", tt.header, got, ok, tt.want, tt.ok)
			}
		})
	}
}

func TestVariantsRoundTrip(t *testing.T) {
	src := []byte(strings.Repeat(`{"id":"example","pricing":{"input":1}}`, 200))

	variants, err := NewVariants(src, 9)
	if err != nil {
		t.Fatalf("NewVariants: %v", err)
	}

	if len(variants.brotli.body) >= len(src) {
		t.Errorf("brotli body is not smaller: %d >= %d", len(variants.brotli.body), len(src))
	}
	if len(variants.gzip.body) >= len(src) {
		t.Errorf("gzip body is not smaller: %d >= %d", len(variants.gzip.body), len(src))
	}

	decoded, err := brrr.Decompress(variants.brotli.body)
	if err != nil {
		t.Fatalf("brotli decompress: %v", err)
	}
	if !bytes.Equal(decoded, src) {
		t.Error("brotli round trip mismatch")
	}

	reader, err := gzip.NewReader(bytes.NewReader(variants.gzip.body))
	if err != nil {
		t.Fatalf("gzip reader: %v", err)
	}
	defer reader.Close()

	decoded, err = io.ReadAll(reader)
	if err != nil {
		t.Fatalf("gzip read: %v", err)
	}
	if !bytes.Equal(decoded, src) {
		t.Error("gzip round trip mismatch")
	}

	if variants.identity.etag == variants.gzip.etag || variants.gzip.etag == variants.brotli.etag {
		t.Error("each representation must have its own validator")
	}
}

func TestServeNegotiates(t *testing.T) {
	src := []byte(`{"providers":[]}`)
	variants, err := NewVariants(src, 9)
	if err != nil {
		t.Fatalf("NewVariants: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Accept-Encoding", "br")
	rec := httptest.NewRecorder()
	variants.Serve(rec, req, "application/json", "no-cache")

	res := rec.Result()
	defer res.Body.Close()

	if got := res.Header.Get("Content-Encoding"); got != "br" {
		t.Errorf("Content-Encoding = %q, want br", got)
	}
	if got := res.Header.Get("Vary"); got != "Accept-Encoding" {
		t.Errorf("Vary = %q, want Accept-Encoding", got)
	}
	if got := res.Header.Get("Cache-Control"); got != "no-cache" {
		t.Errorf("Cache-Control = %q, want no-cache", got)
	}
	if got, want := res.Header.Get("Content-Length"), strconv.Itoa(len(rec.Body.Bytes())); got != want {
		t.Errorf("Content-Length = %q, want %s", got, want)
	}

	body, err := brrr.Decompress(rec.Body.Bytes())
	if err != nil {
		t.Fatalf("brotli decompress: %v", err)
	}
	if !bytes.Equal(body, src) {
		t.Errorf("body = %q, want %q", body, src)
	}
}

func TestServeRejectsUnacceptableEncoding(t *testing.T) {
	variants, err := NewVariants([]byte(`{"providers":[]}`), 9)
	if err != nil {
		t.Fatalf("NewVariants: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Accept-Encoding", "identity;q=0, br;q=0, gzip;q=0")
	rec := httptest.NewRecorder()
	variants.Serve(rec, req, "application/json", "no-cache")

	if rec.Code != http.StatusNotAcceptable {
		t.Fatalf("status = %d, want 406", rec.Code)
	}
	if got := rec.Header().Get("Vary"); got != "Accept-Encoding" {
		t.Errorf("Vary = %q, want Accept-Encoding", got)
	}
	if got := rec.Header().Get("Content-Encoding"); got != "" {
		t.Errorf("Content-Encoding = %q, want none", got)
	}
}

func TestServeRevalidates(t *testing.T) {
	variants, err := NewVariants([]byte(`{"providers":[]}`), 9)
	if err != nil {
		t.Fatalf("NewVariants: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Accept-Encoding", "br")
	rec := httptest.NewRecorder()
	variants.Serve(rec, req, "application/json", "no-cache")
	tag := rec.Header().Get("ETag")
	if tag == "" {
		t.Fatal("missing ETag")
	}

	req = httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Accept-Encoding", "br")
	req.Header.Set("If-None-Match", tag)
	rec = httptest.NewRecorder()
	variants.Serve(rec, req, "application/json", "no-cache")

	if rec.Code != http.StatusNotModified {
		t.Fatalf("status = %d, want 304", rec.Code)
	}
	if rec.Body.Len() != 0 {
		t.Errorf("304 body = %q, want empty", rec.Body.String())
	}
	if got := rec.Header().Get("Cache-Control"); got != "no-cache" {
		t.Errorf("304 Cache-Control = %q, want no-cache", got)
	}
	if got := rec.Header().Get("Vary"); got != "Accept-Encoding" {
		t.Errorf("304 Vary = %q, want Accept-Encoding", got)
	}
}

func TestServeHead(t *testing.T) {
	src := []byte(strings.Repeat("x", 1024))
	variants, err := NewVariants(src, 9)
	if err != nil {
		t.Fatalf("NewVariants: %v", err)
	}

	req := httptest.NewRequest(http.MethodHead, "/", nil)
	rec := httptest.NewRecorder()
	variants.Serve(rec, req, "text/plain; charset=utf-8", "no-cache")

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", rec.Code)
	}
	if rec.Body.Len() != 0 {
		t.Errorf("HEAD body length = %d, want 0", rec.Body.Len())
	}
	if got, want := rec.Header().Get("Content-Length"), strconv.Itoa(len(src)); got != want {
		t.Errorf("Content-Length = %q, want %s", got, want)
	}
}

func TestIfNoneMatch(t *testing.T) {
	tests := []struct {
		name   string
		header string
		want   bool
	}{
		{"empty", "", false},
		{"exact", `"abc"`, true},
		{"list", `"other", "abc"`, true},
		{"weak", `W/"abc"`, true},
		{"wildcard", "*", true},
		{"mismatch", `"other"`, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			if tt.header != "" {
				req.Header.Set("If-None-Match", tt.header)
			}
			if got := ifNoneMatch(req, "abc"); got != tt.want {
				t.Errorf("ifNoneMatch(%q) = %v, want %v", tt.header, got, tt.want)
			}
		})
	}
}
