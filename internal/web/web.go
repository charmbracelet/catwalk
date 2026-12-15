// Package web provides the embedded catalog landing page.
package web

import (
	"embed"
	"fmt"
	"io/fs"
	"log"
	"mime"
	"net/http"
	"path"
	"strings"

	"charm.land/catwalk/v3/internal/httpx"
	"github.com/charmbracelet/x/etag"
)

//go:embed all:dist
var distFS embed.FS

// asset is a file from the embedded catalog, prepared for serving.
type asset struct {
	contentType string
	etag        string
	variants    *httpx.Variants
}

const fallbackHTML = `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Catwalk</title>
</head>
<body>
<p>Catalog UI is not built. Run <code>npm --prefix web run build</code>.</p>
</body>
</html>
`

// Handler returns an HTTP handler that serves the embedded catalog UI.
func Handler() http.Handler {
	root, err := fs.Sub(distFS, "dist")
	if err != nil {
		return http.HandlerFunc(fallback)
	}

	if _, err = fs.Stat(root, "index.html"); err != nil {
		return http.HandlerFunc(fallback)
	}

	index, err := buildIndex(root)
	if err != nil {
		log.Printf("web: unable to precompress assets, serving them as-is: %v", err)
		return http.FileServerFS(root)
	}

	return newHandler(root, index)
}

// buildIndex reads every embedded asset, computes its validator, and
// precompresses the text assets so requests never pay for compression.
func buildIndex(root fs.FS) (map[string]asset, error) {
	index := make(map[string]asset)
	err := fs.WalkDir(root, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
			return nil
		}

		data, err := fs.ReadFile(root, name)
		if err != nil {
			return fmt.Errorf("unable to read %s: %w", name, err)
		}

		item := asset{
			contentType: contentType(name),
			etag:        etag.Of(data),
		}
		if compressible(name) {
			item.variants, err = httpx.NewVariants(data, 9)
			if err != nil {
				return fmt.Errorf("unable to precompress %s: %w", name, err)
			}
		}

		index[name] = item
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("web: unable to build asset index: %w", err)
	}
	return index, nil
}

func newHandler(root fs.FS, index map[string]asset) http.Handler {
	files := http.FileServerFS(root)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if name == "" || name == "." {
			name = "index.html"
		}
		if isHidden(name) {
			http.NotFound(w, r)
			return
		}

		item, ok := index[name]
		if !ok {
			serveUnknown(w, r, root, files)
			return
		}

		cacheControl := cacheControl(name)
		if item.variants != nil && r.Header.Get("Range") == "" {
			item.variants.Serve(w, r, item.contentType, cacheControl)
			return
		}

		h := w.Header()
		h.Set("Content-Type", item.contentType)
		h.Set("Cache-Control", cacheControl)
		h.Set("ETag", fmt.Sprintf("%q", item.etag))
		if item.variants != nil {
			h.Set("Vary", "Accept-Encoding")
		}
		files.ServeHTTP(w, r)
	})
}

// serveUnknown delegates paths that are not indexed files to the embedded file
// server, but refuses directory listings.
func serveUnknown(w http.ResponseWriter, r *http.Request, root fs.FS, files http.Handler) {
	name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
	if name != "" {
		info, err := fs.Stat(root, name)
		if err == nil && info.IsDir() {
			http.NotFound(w, r)
			return
		}
	}
	files.ServeHTTP(w, r)
}

// cacheControl returns the caching policy for a served file.
func cacheControl(name string) string {
	switch {
	case strings.HasPrefix(name, "assets/"):
		// Vite includes a content hash in the filename, so the contents for a
		// given URL never change.
		return "public, max-age=31536000, immutable"
	case name == "index.html":
		return "no-cache"
	case name == "robots.txt", name == "sitemap.xml":
		return "public, max-age=3600"
	default:
		return "public, max-age=86400"
	}
}

func contentType(name string) string {
	if ct := mime.TypeByExtension(path.Ext(name)); ct != "" {
		return ct
	}
	return "application/octet-stream"
}

// compressible reports whether the file extension benefits from compression.
func compressible(name string) bool {
	switch strings.ToLower(path.Ext(name)) {
	case ".css", ".html", ".js", ".json", ".map", ".mjs", ".svg", ".txt", ".wasm", ".xml":
		return true
	default:
		return false
	}
}

// isHidden reports whether any path segment starts with a dot.
func isHidden(name string) bool {
	for segment := range strings.SplitSeq(name, "/") {
		if strings.HasPrefix(segment, ".") {
			return true
		}
	}
	return false
}

func fallback(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" && r.URL.Path != "/index.html" && !strings.HasPrefix(r.URL.Path, "/assets/") {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	_, _ = w.Write([]byte(fallbackHTML))
}
