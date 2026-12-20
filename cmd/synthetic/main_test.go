package main

import (
	"reflect"
	"testing"

	"charm.land/catwalk/v3/pkg/catwalk"
)

func TestDefaultMaxTokens(t *testing.T) {
	tests := []struct {
		name          string
		maxOutput     int64
		contextWindow int64
		want          int64
	}{
		{"declared max is used as is", 65536, 524288, 65536},
		{"no declared max falls back to a tenth of the context", 0, 262144, 26214},
		{"declared max filling the context falls back", 524288, 524288, 52428},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := defaultMaxTokens(tt.maxOutput, tt.contextWindow); got != tt.want {
				t.Errorf("defaultMaxTokens(%d, %d) = %d, want %d", tt.maxOutput, tt.contextWindow, got, tt.want)
			}
		})
	}
}

func TestDefaultEffortLevel(t *testing.T) {
	tests := []struct {
		name    string
		efforts []string
		want    string
	}{
		{"medium is preferred", []string{"low", "medium", "high"}, "medium"},
		{"high replaces a missing medium", []string{"low", "high", "max"}, "high"},
		{"high wins over none", []string{"none", "low", "high", "xhigh", "max"}, "high"},
		{"the strongest level is the last resort", []string{"minimal", "low"}, "low"},
		{"no levels at all stays empty", nil, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := defaultEffortLevel(tt.efforts); got != tt.want {
				t.Errorf("defaultEffortLevel(%v) = %q, want %q", tt.efforts, got, tt.want)
			}
		})
	}
}

func TestGetReasoning(t *testing.T) {
	t.Run("published efforts are copied", func(t *testing.T) {
		model := Model{
			SupportedFeatures:   []string{"tools", "reasoning"},
			ReasoningParameters: ReasoningParameters{Efforts: []string{"low", "high", "max"}},
		}
		want := catwalk.Reasoning{
			Thinking:           catwalk.ThinkingToggleable,
			EffortLevels:       catwalk.NewEffortLevels("low", "high", "max"),
			DefaultEffortLevel: "high",
		}
		if got := getReasoning(model); !reflect.DeepEqual(got, want) {
			t.Errorf("getReasoning() = %+v, want %+v", got, want)
		}
	})

	t.Run("missing efforts keep binary thinking", func(t *testing.T) {
		model := Model{SupportedFeatures: []string{"tools", "reasoning"}}
		want := catwalk.Reasoning{Thinking: catwalk.ThinkingToggleable}
		if got := getReasoning(model); !reflect.DeepEqual(got, want) {
			t.Errorf("getReasoning() = %+v, want %+v", got, want)
		}
	})

	t.Run("models without reasoning never think", func(t *testing.T) {
		model := Model{SupportedFeatures: []string{"tools"}}
		want := catwalk.Reasoning{Thinking: catwalk.ThinkingNever}
		if got := getReasoning(model); !reflect.DeepEqual(got, want) {
			t.Errorf("getReasoning() = %+v, want %+v", got, want)
		}
	})
}

func TestGetModelName(t *testing.T) {
	tests := []struct {
		name  string
		model Model
		want  string
	}{
		{
			"the display name beats a mangled identifier",
			Model{ID: "hf:openai/gpt-oss-120b", Name: "openai/gpt-oss-120b", DisplayName: "GPT-OSS-120B"},
			"GPT-OSS-120B",
		},
		{
			"aliases keep their identifier",
			Model{ID: "syn:large:text", Name: "syn:large:text", DisplayName: "DeepSeek V4.1 Flash 10/17"},
			"syn:large:text",
		},
		{
			"a missing display name falls back to the identifier",
			Model{ID: "hf:zai-org/GLM-5.3", Name: "zai-org/GLM-5.3"},
			"GLM 5.3",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := getModelName(tt.model); got != tt.want {
				t.Errorf("getModelName(%+v) = %q, want %q", tt.model, got, tt.want)
			}
		})
	}
}

func TestSkipReason(t *testing.T) {
	included := Model{
		ContextLength:     524288,
		InputModalities:   []string{"text", "image"},
		OutputModalities:  []string{"text"},
		SupportedFeatures: []string{"tools", "reasoning"},
	}

	tests := []struct {
		name  string
		model Model
		want  string
	}{
		{"a text model with tools is included", included, ""},
		{
			"a small context window is left out",
			func() Model {
				m := included
				m.ContextLength = 19999
				return m
			}(),
			"context window too small",
		},
		{
			"image-only input is left out",
			func() Model {
				m := included
				m.InputModalities = []string{"image"}
				return m
			}(),
			"not a text to text model",
		},
		{
			"a model that cannot answer in text is left out",
			func() Model {
				m := included
				m.OutputModalities = []string{"image"}
				return m
			}(),
			"not a text to text model",
		},
		{
			"a model without tool support is left out",
			func() Model {
				m := included
				m.SupportedFeatures = []string{"reasoning"}
				return m
			}(),
			"no tool support",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := skipReason(tt.model); got != tt.want {
				t.Errorf("skipReason(%+v) = %q, want %q", tt.model, got, tt.want)
			}
		})
	}
}

func TestBuildModel(t *testing.T) {
	model := Model{
		ID:              "hf:zai-org/GLM-5.3",
		Name:            "zai-org/GLM-5.3",
		DisplayName:     "GLM 5.3",
		InputModalities: []string{"text", "image"},
		ContextLength:   524288,
		MaxOutputLength: 65536,
		Pricing: Pricing{
			Prompt:          "$0.0000014",
			Completion:      "$0.0000044",
			InputCacheReads: "$0.00000026",
		},
		ReasoningParameters: ReasoningParameters{Efforts: []string{"low", "high", "max"}},
		SupportedFeatures:   []string{"tools", "reasoning"},
	}

	got := buildModel(model)
	want := catwalk.Model{
		ID:   "hf:zai-org/GLM-5.3",
		Name: "GLM 5.3",
		Pricing: catwalk.Pricing{
			Input:    1.4,
			Output:   4.4,
			CacheHit: 0.26,
		},
		ContextWindow:    524288,
		DefaultMaxTokens: 65536,
		Reasoning: catwalk.Reasoning{
			Thinking:           catwalk.ThinkingToggleable,
			EffortLevels:       catwalk.NewEffortLevels("low", "high", "max"),
			DefaultEffortLevel: "high",
		},
		Capabilities: catwalk.Capabilities{Vision: true},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("buildModel() = %+v, want %+v", got, want)
	}
}

func TestParsePrice(t *testing.T) {
	tests := []struct {
		in   string
		want float64
	}{
		{"$0.0000014", 0.0000014},
		{"0", 0},
		{"", 0},
		{"not a price", 0},
	}
	for _, tt := range tests {
		if got := parsePrice(tt.in); got != tt.want {
			t.Errorf("parsePrice(%q) = %v, want %v", tt.in, got, tt.want)
		}
	}
}
