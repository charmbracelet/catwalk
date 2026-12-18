// Package main is the main entry point for the HTTP server that serves
// inference providers.
package main

import (
	"cmp"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"charm.land/catwalk/v3/internal/httpx"
	"charm.land/catwalk/v3/internal/providers"
	"charm.land/catwalk/v3/internal/web"
	"charm.land/catwalk/v3/pkg/jsonfmt"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// providersCacheControl lets clients revalidate on every request while
// allowing shared caches to absorb bursts.
const providersCacheControl = "public, max-age=0, s-maxage=300, stale-while-revalidate=60"

var counter = promauto.NewCounter(prometheus.CounterOpts{
	Namespace: "catwalk",
	Subsystem: "providers",
	Name:      "requests_total",
	Help:      "Total number of requests to the providers endpoint",
})

var (
	providersV3Variants *httpx.Variants
	providersV2Variants *httpx.Variants

	deprecatedJSON []byte
)

func init() {
	data, err := jsonfmt.Marshal(providers.GetAll())
	if err != nil {
		log.Fatal("Failed to marshal providers: ", err)
	}
	providersV3Variants, err = httpx.NewVariants(data, 9)
	if err != nil {
		log.Fatal("Failed to prepare v3 providers response: ", err)
	}

	data, err = jsonfmt.Marshal(providers.GetAllV2())
	if err != nil {
		log.Fatal("Failed to marshal v2 providers: ", err)
	}
	providersV2Variants, err = httpx.NewVariants(data, 9)
	if err != nil {
		log.Fatal("Failed to prepare v2 providers response: ", err)
	}

	deprecatedJSON, err = json.Marshal(map[string]any{"error": "This endpoint was removed. Please use /v3/providers instead."})
	if err != nil {
		log.Fatal("Failed to marshal deprecated response: ", err)
	}
}

func providersHandler(variants *httpx.Variants) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !allowedMethod(w, r) {
			return
		}

		if r.Method == http.MethodGet {
			counter.Inc()
		}

		variants.Serve(w, r, "application/json", providersCacheControl)
	}
}

func providersHandlerDeprecated(w http.ResponseWriter, r *http.Request) {
	if !allowedMethod(w, r) {
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Length", strconv.Itoa(len(deprecatedJSON)))
	if r.Method == http.MethodHead {
		return
	}

	if _, err := w.Write(deprecatedJSON); err != nil {
		log.Printf("Error writing response: %v", err)
	}
}

// allowedMethod reports whether the request may proceed, rejecting other
// methods with 405 before any response headers are set.
func allowedMethod(w http.ResponseWriter, r *http.Request) bool {
	if r.Method == http.MethodGet || r.Method == http.MethodHead {
		return true
	}
	w.Header().Set("Allow", "GET, HEAD")
	http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	return false
}

func main() {
	address := cmp.Or(os.Getenv("CATWALK_PORT"), "8080")
	switch {
	case strings.HasPrefix(address, "tcp://"):
		address = ":8080"
	default:
		address = ":" + address
	}

	server := &http.Server{
		Addr:              address,
		Handler:           newMux(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20, // 1 MiB
	}

	log.Printf("Server starting on %s\n", address)
	if err := server.ListenAndServe(); err != nil {
		log.Fatal("Server failed to start: ", err)
	}
}

func newMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/v3/providers", providersHandler(providersV3Variants))
	mux.HandleFunc("/v2/providers", providersHandler(providersV2Variants))
	mux.HandleFunc("/providers", providersHandlerDeprecated)
	mux.HandleFunc("/health", health)
	mux.HandleFunc("/healthz", health)
	mux.Handle("/metrics", promhttp.Handler())
	mux.Handle("/", web.Handler())
	return mux
}

func health(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("OK"))
}
