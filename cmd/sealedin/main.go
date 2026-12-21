// Package main provides a command to refresh SealedIn prices and context limits.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net/http"
	"os"
	"strconv"
	"time"

	"charm.land/catwalk/v3/pkg/catwalk"
)

type catalogModel struct {
	ID        string `json:"id"`
	Input     string `json:"input_usd_per_mtok"`
	Output    string `json:"output_usd_per_mtok"`
	Context   int64  `json:"max_input_tokens"`
	MaxOutput int64  `json:"max_output_tokens"`
}

type catalog struct {
	Models []catalogModel `json:"models"`
}

// refresh preserves reviewed capabilities: the public catalog does not declare
// tool calling, modalities, or reachable reasoning controls. New models require
// review instead of inheriting capabilities from their underlying model names.
func refresh(p catwalk.Provider, c catalog) (catwalk.Provider, error) {
	if len(c.Models) == 0 {
		return p, fmt.Errorf("empty SealedIn catalog")
	}
	byID := make(map[string]catalogModel, len(c.Models))
	prices := make(map[string]catwalk.Pricing, len(c.Models))
	for _, m := range c.Models {
		if m.ID == "" || m.Context <= 0 || m.MaxOutput <= 0 {
			return p, fmt.Errorf("invalid model limits or ID: %q", m.ID)
		}
		if _, ok := byID[m.ID]; ok {
			return p, fmt.Errorf("duplicate model: %s", m.ID)
		}
		in, err := strconv.ParseFloat(m.Input, 64)
		if err != nil || math.IsNaN(in) || math.IsInf(in, 0) || in < 0 {
			return p, fmt.Errorf("invalid input price: %s", m.ID)
		}
		out, err := strconv.ParseFloat(m.Output, 64)
		if err != nil || math.IsNaN(out) || math.IsInf(out, 0) || out < 0 {
			return p, fmt.Errorf("invalid output price: %s", m.ID)
		}
		byID[m.ID] = m
		prices[m.ID] = catwalk.Pricing{Input: in, Output: out}
	}
	models := append([]catwalk.Model(nil), p.Models...)
	for i := range models {
		m, ok := byID[models[i].ID]
		if !ok {
			return p, fmt.Errorf("review removal of model %s before syncing", models[i].ID)
		}
		models[i].Pricing = prices[m.ID]
		models[i].ContextWindow = m.Context
		models[i].DefaultMaxTokens = min(int64(16384), m.MaxOutput)
		delete(byID, m.ID)
	}
	for id := range byID {
		log.Printf("Skipping unreviewed SealedIn model: %s", id)
	}
	p.Models = models
	return p, nil
}

func run(ctx context.Context) error {
	const path = "internal/providers/configs/sealedin.json"
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var p catwalk.Provider
	if err := json.Unmarshal(data, &p); err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.sealedin.ai/v1/catalog", nil)
	if err != nil {
		return err
	}
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close() //nolint:errcheck
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("SealedIn catalog: HTTP %d", resp.StatusCode)
	}
	var c catalog
	if err := json.NewDecoder(resp.Body).Decode(&c); err != nil {
		return err
	}
	p, err = refresh(p, c)
	if err != nil {
		return err
	}
	data, err = json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o600)
}

func main() {
	if err := run(context.Background()); err != nil {
		log.Fatal(err)
	}
}
