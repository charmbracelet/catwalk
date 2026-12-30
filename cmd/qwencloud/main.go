// Package main provides a command-line tool to generate the QwenCloud and
// Qianwen provider configurations. The model metadata is shared
// across all five providers; only the endpoint, API key, model order, and
// pricing differ per provider. Token Plan providers reuse their regional
// model list and pricing.
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"charm.land/catwalk/v3/internal/gen"
	"charm.land/catwalk/v3/pkg/catwalk"
)

type region string

const (
	regionSingapore region = "singapore"
	regionUs        region = "us"
	regionChina     region = "china"
)

type price struct {
	input    float64
	output   float64
	cacheHit float64
}

func (p price) pricing() catwalk.Pricing {
	return catwalk.Pricing{Input: p.input, Output: p.output, CacheHit: p.cacheHit}
}

var prices = map[region]map[string]price{
	regionSingapore: {
		"qwen4-max":                {1.5, 4.5, 0.075},
		"qwen4-35b-a3b":            {0.06, 0.36, 0.003},
		"qwen3.8-max":              {2, 6, 0.25},
		"qwen3.8-flash":            {0.15, 0.47, 0.016},
		"qwen3.8-2.4t-a95b":        {2, 6, 0.25},
		"deepseek-v4.1-flash-1214": {0.3, 1.2, 0.006},
		"kimi-k3.1-pro-prime":      {4, 20, 0.2},
		"kimi-k3.1-pro":            {2, 10, 0.2},
		"glm-5.3-prime":            {2.8, 8.8, 0.56},
		"glm-5.3":                  {1.4, 4.4, 0.28},
	},
	regionUs: {
		"qwen4-max":                {1.413, 4.24, 0.071},
		"qwen4-35b-a3b":            {0.057, 0.339, 0.003},
		"qwen3.8-max":              {1.65, 4.951, 0.206},
		"qwen3.8-flash":            {0.113, 0.382, 0.014},
		"deepseek-v4.1-flash-1214": {0.283, 1.131, 0.006},
		"kimi-k3.1-pro":            {1.837, 9.611, 0.184},
		"glm-5.3":                  {1.131, 3.957, 0.283},
	},
	regionChina: {
		"qwen4-max":                {1.413, 4.24, 0.071},
		"qwen4-35b-a3b":            {0.057, 0.339, 0.003},
		"qwen3.8-max":              {1.65, 4.951, 0.206},
		"qwen3.8-flash":            {0.113, 0.382, 0.014},
		"qwen3.8-2.4t-a95b":        {1.65, 4.951, 0.206},
		"deepseek-v4.1-flash-1214": {0.283, 1.131, 0.006},
		"kimi-k3.1-pro-prime":      {3.674, 19.222, 0.184},
		"kimi-k3.1-pro":            {1.837, 9.611, 0.184},
		"glm-5.3-prime":            {2.262, 7.914, 0.566},
		"glm-5.3":                  {1.131, 3.957, 0.283},
	},
}

var modelOrder = map[region][]string{
	regionSingapore: {
		"qwen4-max",
		"qwen4-35b-a3b",
		"qwen3.8-max",
		"qwen3.8-flash",
		"qwen3.8-2.4t-a95b",
		"deepseek-v4.1-flash-1214",
		"kimi-k3.1-pro-prime",
		"kimi-k3.1-pro",
		"glm-5.3-prime",
		"glm-5.3",
	},
	regionUs: {
		"qwen4-max",
		"qwen4-35b-a3b",
		"qwen3.8-max",
		"qwen3.8-flash",
		"deepseek-v4.1-flash-1214",
		"kimi-k3.1-pro",
		"glm-5.3",
	},
	regionChina: {
		"qwen4-max",
		"qwen4-35b-a3b",
		"qwen3.8-max",
		"qwen3.8-flash",
		"qwen3.8-2.4t-a95b",
		"deepseek-v4.1-flash-1214",
		"kimi-k3.1-pro-prime",
		"kimi-k3.1-pro",
		"glm-5.3-prime",
		"glm-5.3",
	},
}

var tokenPlanModelOrder = []string{
	"qwen4-max",
	"qwen4-35b-a3b",
	"qwen3.8-max",
	"qwen3.8-flash",
	"deepseek-v4.1-flash-1214",
	"glm-5.3",
}

type providerSpec struct {
	name      string
	id        catwalk.InferenceProvider
	apiKey    string
	endpoint  string
	region    region
	tokenPlan bool
}

var specs = []providerSpec{
	{
		name:      "QwenCloud Token Plan",
		id:        catwalk.InferenceProviderQwenCloudTokenPlan,
		apiKey:    "$QWENCLOUD_TOKEN_PLAN_API_KEY",
		endpoint:  "https://token-plan.maas.qwencloudapi.com/compatible-mode/v1",
		region:    regionSingapore,
		tokenPlan: true,
	},
	{
		name:     "QwenCloud PAYG (Singapore)",
		id:       catwalk.InferenceProviderQwenCloudPaygSingapore,
		apiKey:   "$QWENCLOUD_PAYG_SINGAPORE_API_KEY",
		endpoint: "https://ap-southeast-1.maas.qwencloudapi.com/compatible-mode/v1",
		region:   regionSingapore,
	},
	{
		name:     "QwenCloud PAYG (US)",
		id:       catwalk.InferenceProviderQwenCloudPaygUS,
		apiKey:   "$QWENCLOUD_PAYG_US_API_KEY",
		endpoint: "https://us-east-1.maas.qwencloudapi.com/compatible-mode/v1",
		region:   regionUs,
	},
	{
		name:      "Qianwen Token Plan",
		id:        catwalk.InferenceProviderQianwenTokenPlan,
		apiKey:    "$QIANWEN_TOKEN_PLAN_API_KEY",
		endpoint:  "https://token-plan.maas.qianwenaiapi.com/compatible-mode/v1",
		region:    regionChina,
		tokenPlan: true,
	},
	{
		name:     "Qianwen PAYG (China)",
		id:       catwalk.InferenceProviderQianwenPaygChina,
		apiKey:   "$QIANWEN_PAYG_CHINA_API_KEY",
		endpoint: "https://cn-beijing.maas.qianwenaiapi.com/compatible-mode/v1",
		region:   regionChina,
	},
}

func reasoning(levels ...string) catwalk.Reasoning {
	return catwalk.Reasoning{
		Thinking:           catwalk.ThinkingToggleable,
		EffortLevels:       catwalk.NewEffortLevels(levels...),
		DefaultEffortLevel: defaultEffort(levels),
	}
}

func defaultEffort(levels []string) string {
	for _, level := range []string{"medium", "high"} {
		for _, candidate := range levels {
			if candidate == level {
				return level
			}
		}
	}
	if len(levels) > 0 {
		return levels[0]
	}
	return ""
}

func modelMetadata(id string) catwalk.Model {
	switch {
	case id == "qwen4-max" || id == "qwen4-35b-a3b":
		maxTokens := int64(128000)
		if id == "qwen4-35b-a3b" {
			maxTokens = 256000
		}
		return catwalk.Model{
			ID:               id,
			Name:             displayName(id),
			ContextWindow:    1000000,
			DefaultMaxTokens: maxTokens,
			Reasoning:        reasoning("none", "low", "high", "xhigh"),
			Capabilities:     catwalk.Capabilities{Vision: true},
		}
	case strings.HasPrefix(id, "qwen3.8-"):
		maxTokens := int64(128000)
		if id == "qwen3.8-max" {
			maxTokens = 65536
		}
		m := catwalk.Model{
			ID:               id,
			Name:             displayName(id),
			ContextWindow:    1000000,
			DefaultMaxTokens: maxTokens,
			Reasoning:        reasoning("none", "minimal", "low", "medium", "high"),
			Capabilities:     catwalk.Capabilities{Vision: true},
		}
		if id == "qwen3.8-2.4t-a95b" {
			m.Reasoning = reasoning("minimal", "low", "medium", "high")
			m.Capabilities.Vision = false
		}
		return m
	case id == "deepseek-v4.1-flash-1214":
		return catwalk.Model{
			ID:               id,
			Name:             displayName(id),
			ContextWindow:    1000000,
			DefaultMaxTokens: 384000,
			Reasoning:        reasoning("low", "high", "max"),
			Capabilities:     catwalk.Capabilities{Vision: true},
		}
	case strings.HasPrefix(id, "kimi-k3.1-pro"):
		return catwalk.Model{
			ID:               id,
			Name:             displayName(id),
			ContextWindow:    1048576,
			DefaultMaxTokens: 1048576,
			Reasoning:        reasoning("low", "high", "max"),
			Capabilities:     catwalk.Capabilities{Vision: true},
		}
	case strings.HasPrefix(id, "glm-5.3"):
		return catwalk.Model{
			ID:               id,
			Name:             displayName(id),
			ContextWindow:    1000000,
			DefaultMaxTokens: 128000,
			Reasoning:        reasoning("low", "high", "max"),
			Capabilities:     catwalk.Capabilities{Vision: false},
		}
	default:
		log.Fatalf("unknown model %q", id)
		return catwalk.Model{}
	}
}

func displayName(id string) string {
	switch id {
	case "qwen4-max":
		return "Qwen4-Max"
	case "qwen4-35b-a3b":
		return "Qwen4-35B-A3B"
	case "qwen3.8-max":
		return "Qwen3.8-Max"
	case "qwen3.8-flash":
		return "Qwen3.8-Flash"
	case "qwen3.8-2.4t-a95b":
		return "Qwen3.8-2.4T-A95B"
	case "deepseek-v4.1-flash-1214":
		return "DeepSeek-V4.1-Flash-1214"
	case "kimi-k3.1-pro":
		return "Kimi K3.1 Pro"
	case "kimi-k3.1-pro-prime":
		return "Kimi K3.1 Pro Prime"
	case "glm-5.3":
		return "GLM 5.3"
	case "glm-5.3-prime":
		return "GLM 5.3 Prime"
	default:
		log.Fatalf("unknown model %q", id)
		return ""
	}
}

func modelOrderFor(spec providerSpec) []string {
	if spec.tokenPlan {
		return tokenPlanModelOrder
	}
	return modelOrder[spec.region]
}

func buildProvider(spec providerSpec) (catwalk.Provider, error) {
	p := catwalk.Provider{
		Name:        spec.name,
		ID:          spec.id,
		APIKey:      spec.apiKey,
		APIEndpoint: spec.endpoint,
		Type:        catwalk.TypeCompletions,
	}
	for _, id := range modelOrderFor(spec) {
		m := modelMetadata(id)
		if !spec.tokenPlan {
			pricing, ok := prices[spec.region][id]
			if !ok {
				return p, fmt.Errorf("%s: no pricing for %q in region %q", spec.id, id, spec.region)
			}
			m.Pricing = pricing.pricing()
		}
		p.Models = append(p.Models, m)
	}
	if err := gen.SetDefaults(&p, []string{"qwen4-max"}, []string{"qwen4-35b-a3b"}); err != nil {
		return p, fmt.Errorf("set defaults for %s: %w", spec.id, err)
	}
	return p, nil
}

func main() {
	for _, spec := range specs {
		p, err := buildProvider(spec)
		if err != nil {
			log.Fatal(err)
		}
		data, err := json.MarshalIndent(p, "", "  ")
		if err != nil {
			log.Fatalf("Error marshaling %s provider: %v", spec.id, err)
		}
		data = append(data, '\n')
		path := filepath.Join("internal", "providers", "configs", string(spec.id)+".json")
		if err := os.WriteFile(path, data, 0o600); err != nil {
			log.Fatalf("Error writing %s provider config: %v", spec.id, err)
		}
		fmt.Printf("Generated %s\n", path)
	}
}
