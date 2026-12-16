// Package httpx provides HTTP helpers for serving precompressed responses
// with content negotiation.
package httpx

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/charmbracelet/x/etag"
	"github.com/molecule-man/go-brrr"
)

// Encoding is a content encoding supported by the server.
type Encoding string

// Supported content encodings.
const (
	Identity Encoding = ""
	Gzip     Encoding = "gzip"
	Brotli   Encoding = "br"
)

// Negotiate returns the best content encoding for the request, preferring
// brotli over gzip when both are acceptable. It reports false when the request
// rejects every supported encoding.
func Negotiate(r *http.Request) (Encoding, bool) {
	header := r.Header.Get("Accept-Encoding")
	if header == "" {
		return Identity, true
	}

	brotliQ, gzipQ, identityQ, wildcardQ := -1.0, -1.0, -1.0, -1.0
	for part := range strings.SplitSeq(header, ",") {
		name, params, _ := strings.Cut(part, ";")
		name = strings.ToLower(strings.TrimSpace(name))
		q := quality(params)
		switch name {
		case string(Brotli):
			brotliQ = q
		case string(Gzip), "x-gzip":
			gzipQ = q
		case "identity":
			identityQ = q
		case "*":
			wildcardQ = q
		}
	}
	if brotliQ < 0 {
		brotliQ = wildcardQ
	}
	if gzipQ < 0 {
		gzipQ = wildcardQ
	}
	if identityQ < 0 {
		if wildcardQ < 0 {
			// Identity is acceptable unless explicitly excluded.
			identityQ = 1
		} else {
			identityQ = wildcardQ
		}
	}

	switch {
	case brotliQ > 0 && brotliQ >= gzipQ:
		return Brotli, true
	case gzipQ > 0:
		return Gzip, true
	case identityQ > 0:
		return Identity, true
	default:
		return Identity, false
	}
}

// quality parses the q parameter from an Accept-Encoding entry and defaults
// to 1 when it is absent or malformed.
func quality(params string) float64 {
	for param := range strings.SplitSeq(params, ";") {
		key, value, ok := strings.Cut(param, "=")
		if !ok || !strings.EqualFold(strings.TrimSpace(key), "q") {
			continue
		}
		q, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
		if err != nil {
			return 1
		}
		return q
	}
	return 1
}

// Variants holds one response body per supported content encoding, along with
// a validator for each representation.
type Variants struct {
	identity variant
	gzip     variant
	brotli   variant
}

type variant struct {
	encoding Encoding
	body     []byte
	etag     string
}

// NewVariants prepares identity, gzip, and brotli versions of src. The brotli
// quality must be between 0 (fastest) and 11 (best compression). Preparing the
// variants upfront keeps compression off the request path.
func NewVariants(src []byte, quality int) (*Variants, error) {
	gzipped, err := gzipBytes(src)
	if err != nil {
		return nil, err
	}

	compressed, err := brrr.Compress(src, quality)
	if err != nil {
		return nil, fmt.Errorf("httpx: unable to compress with brotli: %w", err)
	}

	return &Variants{
		identity: representation(Identity, src),
		gzip:     representation(Gzip, gzipped),
		brotli:   representation(Brotli, compressed),
	}, nil
}

func representation(enc Encoding, body []byte) variant {
	return variant{encoding: enc, body: body, etag: etag.Of(body)}
}

func gzipBytes(src []byte) ([]byte, error) {
	var buf bytes.Buffer
	w, err := gzip.NewWriterLevel(&buf, gzip.BestCompression)
	if err != nil {
		return nil, fmt.Errorf("httpx: unable to create gzip writer: %w", err)
	}
	if _, err := w.Write(src); err != nil {
		return nil, fmt.Errorf("httpx: unable to compress with gzip: %w", err)
	}
	if err := w.Close(); err != nil {
		return nil, fmt.Errorf("httpx: unable to finish gzip stream: %w", err)
	}
	return buf.Bytes(), nil
}

// Serve writes the negotiated representation of v. It applies cache headers
// and handles conditional requests. Callers are responsible for rejecting
// unsupported methods.
func (v *Variants) Serve(w http.ResponseWriter, r *http.Request, contentType, cacheControl string) {
	enc, ok := Negotiate(r)
	if !ok {
		w.Header().Set("Vary", "Accept-Encoding")
		http.Error(w, "No acceptable content encoding", http.StatusNotAcceptable)
		return
	}

	rep := v.pick(enc)

	h := w.Header()
	h.Set("Content-Type", contentType)
	if cacheControl != "" {
		h.Set("Cache-Control", cacheControl)
	}
	h.Set("Vary", "Accept-Encoding")
	h.Set("ETag", strconv.Quote(rep.etag))
	if rep.encoding != Identity {
		h.Set("Content-Encoding", string(rep.encoding))
	}

	if ifNoneMatch(r, rep.etag) {
		w.WriteHeader(http.StatusNotModified)
		return
	}

	h.Set("Content-Length", strconv.Itoa(len(rep.body)))
	if r.Method == http.MethodHead {
		return
	}

	if _, err := w.Write(rep.body); err != nil {
		log.Printf("httpx: unable to write response: %v", err)
	}
}

func (v *Variants) pick(enc Encoding) variant {
	switch enc {
	case Brotli:
		return v.brotli
	case Gzip:
		return v.gzip
	case Identity:
		return v.identity
	default:
		return v.identity
	}
}

// ifNoneMatch reports whether the request's If-None-Match header matches tag.
func ifNoneMatch(r *http.Request, tag string) bool {
	header := r.Header.Get("If-None-Match")
	if header == "" {
		return false
	}
	for candidate := range strings.SplitSeq(header, ",") {
		candidate = strings.TrimSpace(candidate)
		if candidate == "*" {
			return true
		}
		candidate = strings.TrimPrefix(candidate, "W/")
		if strings.Trim(candidate, `"`) == tag {
			return true
		}
	}
	return false
}
