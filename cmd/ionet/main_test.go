package main

import (
	"slices"
	"testing"

	"charm.land/catwalk/v3/pkg/catwalk"
)

func TestReasoningFor(t *testing.T) {
	tests := []struct {
		name         string
		modelID      string
		supports     bool
		wantThinking catwalk.Thinking
		wantLevels   []string
		wantDefault  string
	}{
		{"no reasoning support is never toggleable", "meta-llama/Llama-3.3-70B-Instruct", false, catwalk.ThinkingNever, nil, ""},
		{"ergo", "Amazon-FMR/Ergo", true, catwalk.ThinkingToggleable, []string{"low", "medium", "high", "xhigh", "max"}, "medium"},
		{"deepseek v4 snapshot", "deepseek-ai/DeepSeek-V4-Pro-0813", true, catwalk.ThinkingToggleable, []string{"none", "low", "high", "max"}, "high"},
		{"deepseek v4", "deepseek-ai/DeepSeek-V4.1-Flash", true, catwalk.ThinkingToggleable, []string{"low", "high", "max"}, "high"},
		{"gpt-oss", "openai/gpt-oss-20b", true, catwalk.ThinkingToggleable, []string{"none", "minimal", "low", "medium", "high", "xhigh", "max"}, "medium"},
		{"glm 5.2", "zai-org/GLM-5.2", true, catwalk.ThinkingToggleable, []string{"high", "xhigh"}, "xhigh"},
		{"glm 5.3", "zai-org/GLM-5.3-Flash", true, catwalk.ThinkingToggleable, []string{"low", "high", "max"}, "high"},
		{"kimi k3", "moonshotai/Kimi-K3.1-Pro", true, catwalk.ThinkingToggleable, []string{"low", "high", "max"}, "high"},
		{"kimi k2.7 code has binary thinking only", "moonshotai/Kimi-K2.7-Code", true, catwalk.ThinkingToggleable, nil, ""},
		{"qwen 3.8", "Qwen/Qwen3.8-27B", true, catwalk.ThinkingToggleable, []string{"low", "medium", "xhigh"}, "medium"},
		{"qwen 4", "Qwen/Qwen4-35B-A3B", true, catwalk.ThinkingToggleable, []string{"none", "low", "high", "xhigh"}, "high"},
		{"inkling 2 mini", "thinkingmachines/inkling-2-mini", true, catwalk.ThinkingToggleable, []string{"low", "medium", "xhigh"}, "medium"},
		{"unknown reasoning model", "tencent/Hy4-preview", true, catwalk.ThinkingToggleable, []string{"low", "medium", "high"}, "medium"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := reasoningFor(Model{ID: tt.modelID, SupportsReasoning: tt.supports})
			if got.Thinking != tt.wantThinking {
				t.Errorf("thinking = %q, want %q", got.Thinking, tt.wantThinking)
			}
			var gotLevels []string
			for _, level := range got.EffortLevels {
				gotLevels = append(gotLevels, level.Value)
			}
			if !slices.Equal(gotLevels, tt.wantLevels) {
				t.Errorf("effort levels = %v, want %v", gotLevels, tt.wantLevels)
			}
			if got.DefaultEffortLevel != tt.wantDefault {
				t.Errorf("default effort level = %q, want %q", got.DefaultEffortLevel, tt.wantDefault)
			}
		})
	}
}

func TestDefaultMaxTokens(t *testing.T) {
	tests := []struct {
		name          string
		maxTokens     int
		contextWindow int
		want          int64
	}{
		{"declared max is used as is", 16384, 262144, 16384},
		{"no declared max falls back to a tenth of the context", 0, 262144, 26214},
		{"declared max filling the context falls back", 32768, 32768, 3276},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := defaultMaxTokens(tt.maxTokens, tt.contextWindow); got != tt.want {
				t.Errorf("defaultMaxTokens(%d, %d) = %d, want %d", tt.maxTokens, tt.contextWindow, got, tt.want)
			}
		})
	}
}
