package main

import "testing"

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
