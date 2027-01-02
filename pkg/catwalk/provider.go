package catwalk

import "strings"

// Type represents the API endpoint format a provider (or model) speaks.
type Type string

// All the supported API endpoint types.
const (
	// TypeCompletions is the OpenAI Chat Completions endpoint
	// (POST /chat/completions).
	TypeCompletions Type = "completions"
	// TypeResponses is the OpenAI Responses endpoint (POST /responses).
	TypeResponses Type = "responses"
	// TypeMessages is the Anthropic Messages endpoint (POST /messages).
	TypeMessages Type = "messages"
)

// RequestEncoding represents the encoding applied to request bodies sent to
// a provider.
type RequestEncoding string

// All the supported request encodings.
const (
	// RequestEncodingNone means request bodies are sent uncompressed. This
	// is the default when the field is unset.
	RequestEncodingNone RequestEncoding = "none"
	// RequestEncodingBrotli means request bodies are compressed with Brotli.
	RequestEncodingBrotli RequestEncoding = "brotli"
	// RequestEncodingGzip means request bodies are compressed with gzip.
	RequestEncodingGzip RequestEncoding = "gzip"
)

// InferenceProvider represents the inference provider identifier.
type InferenceProvider string

// All the inference providers supported by the system.
const (
	InferenceProviderHyper                  InferenceProvider = "hyper"
	InferenceProviderOpenAI                 InferenceProvider = "openai"
	InferenceProviderAnthropic              InferenceProvider = "anthropic"
	InferenceProviderSynthetic              InferenceProvider = "synthetic"
	InferenceProviderGemini                 InferenceProvider = "gemini"
	InferenceProviderAzure                  InferenceProvider = "azure"
	InferenceProviderBedrock                InferenceProvider = "bedrock"
	InferenceProviderBedrockEurope          InferenceProvider = "bedrock-europe"
	InferenceProviderVertexAI               InferenceProvider = "vertexai"
	InferenceProviderXAI                    InferenceProvider = "xai"
	InferenceProviderXiaomiMimo             InferenceProvider = "xiaomi-mimo"
	InferenceProviderZAI                    InferenceProvider = "zai"
	InferenceProviderDeepSeek               InferenceProvider = "deepseek"
	InferenceProviderZhipu                  InferenceProvider = "zhipu"
	InferenceProviderZhipuCoding            InferenceProvider = "zhipu-coding"
	InferenceProviderGROQ                   InferenceProvider = "groq"
	InferenceProviderOpenRouter             InferenceProvider = "openrouter"
	InferenceProviderCerebras               InferenceProvider = "cerebras"
	InferenceProviderVenice                 InferenceProvider = "venice"
	InferenceProviderChutes                 InferenceProvider = "chutes"
	InferenceProviderHuggingFace            InferenceProvider = "huggingface"
	InferenceAIHubMix                       InferenceProvider = "aihubmix"
	InferenceKimiCoding                     InferenceProvider = "kimi-coding"
	InferenceProviderCopilot                InferenceProvider = "copilot"
	InferenceProviderCortecs                InferenceProvider = "cortecs"
	InferenceProviderVercel                 InferenceProvider = "vercel"
	InferenceProviderMiniMax                InferenceProvider = "minimax"
	InferenceProviderMiniMaxChina           InferenceProvider = "minimax-china"
	InferenceProviderIoNet                  InferenceProvider = "ionet"
	InferenceProviderQiniuCloud             InferenceProvider = "qiniucloud"
	InferenceProviderAvian                  InferenceProvider = "avian"
	InferenceProviderNebius                 InferenceProvider = "nebius"
	InferenceProviderNeuralwatt             InferenceProvider = "neuralwatt"
	InferenceProviderOpenCodeZen            InferenceProvider = "opencode-zen"
	InferenceProviderOpenCodeGo             InferenceProvider = "opencode-go"
	InferenceProviderAlibabaSingapore       InferenceProvider = "alibaba-singapore"
	InferenceProviderAlibabaUS              InferenceProvider = "alibaba-us"
	InferenceProviderQwenCloudTokenPlan     InferenceProvider = "qwencloud-token-plan"
	InferenceProviderQwenCloudPaygSingapore InferenceProvider = "qwencloud-payg-singapore"
	InferenceProviderQwenCloudPaygUS        InferenceProvider = "qwencloud-payg-us"
	InferenceProviderQianwenTokenPlan       InferenceProvider = "qianwen-token-plan"
	InferenceProviderQianwenPaygChina       InferenceProvider = "qianwen-payg-china"
	InferenceProviderFireworks              InferenceProvider = "fireworks"
	InferenceProviderBaseten                InferenceProvider = "baseten"
	InferenceProviderBroadNet               InferenceProvider = "broadnet"
	InferenceProviderBroadNetPlan           InferenceProvider = "broadnet-plan"
	InferenceProviderMoonshot               InferenceProvider = "moonshot"
	InferenceProviderAtlasCloud             InferenceProvider = "atlascloud"
	InferenceProviderCoralBricks            InferenceProvider = "coralbricks"
	InferenceProviderScaleway               InferenceProvider = "scaleway"
	InferenceProviderPareto                 InferenceProvider = "pareto"
	InferenceProviderAMDTokenLab            InferenceProvider = "amd-tokenlab"
	InferenceProviderMistral                InferenceProvider = "mistral"
	InferenceProviderFastino                InferenceProvider = "fastino"
)

// Provider represents an AI provider configuration.
type Provider struct {
	Name                  string            `json:"name"`
	ID                    InferenceProvider `json:"id"`
	APIKey                string            `json:"api_key,omitempty"`
	APIEndpoint           string            `json:"api_endpoint,omitempty"`
	Type                  Type              `json:"type,omitempty"`
	DefaultLargeModelID   string            `json:"default_large_model_id,omitempty"`
	DefaultSmallModelID   string            `json:"default_small_model_id,omitempty"`
	Models                []Model           `json:"models,omitempty"`
	DefaultHeaders        map[string]string `json:"default_headers,omitempty"`
	SessionAffinityHeader string            `json:"session_affinity_header,omitempty"`
	RequestEncoding       RequestEncoding   `json:"request_encoding,omitempty"`
}

// ModelOptions stores extra options for models.
type ModelOptions struct {
	Temperature      *float64       `json:"temperature,omitempty"`
	TopP             *float64       `json:"top_p,omitempty"`
	TopK             *int64         `json:"top_k,omitempty"`
	FrequencyPenalty *float64       `json:"frequency_penalty,omitempty"`
	PresencePenalty  *float64       `json:"presence_penalty,omitempty"`
	ProviderOptions  map[string]any `json:"provider_options,omitempty"`
}

// Pricing stores the pricing of a model in US dollars per 1M tokens.
type Pricing struct {
	Input       float64 `json:"input"`
	Output      float64 `json:"output"`
	CacheCreate float64 `json:"cache_create,omitempty"`
	CacheHit    float64 `json:"cache_hit,omitempty"`
}

// Capabilities describes the capabilities of a model. Each capability is
// always serialized, even when false, so consumers can distinguish between
// "unknown" (field absent) and "explicitly unsupported".
type Capabilities struct {
	Vision bool `json:"vision"`
	Audio  bool `json:"audio"`
}

// Thinking describes when a model reasons.
type Thinking string

// All the supported thinking modes.
const (
	// ThinkingAlways means the model always thinks and reasoning cannot be
	// turned off.
	ThinkingAlways Thinking = "always"
	// ThinkingNever means the model cannot think.
	ThinkingNever Thinking = "never"
	// ThinkingToggleable means thinking can be turned on and off, and
	// optionally configured with an effort level.
	ThinkingToggleable Thinking = "toggleable"
)

// EffortLevel is a selectable reasoning effort level.
type EffortLevel struct {
	Value   string `json:"value"`
	Display string `json:"display"`
}

// Reasoning describes how reasoning is configured for a model.
type Reasoning struct {
	Thinking Thinking `json:"thinking"`
	// EffortLevels are the selectable effort levels. Only set for models with
	// toggleable thinking that support effort levels.
	EffortLevels []EffortLevel `json:"effort_levels,omitempty"`
	// DefaultEffortLevel is the effort level used when none is selected. Only
	// set when EffortLevels is not empty.
	DefaultEffortLevel string `json:"default_effort_level,omitempty"`
}

// NewEffortLevels builds effort levels from their values, deriving the
// display name of each level.
func NewEffortLevels(values ...string) []EffortLevel {
	levels := make([]EffortLevel, 0, len(values))
	for _, value := range values {
		levels = append(levels, EffortLevel{Value: value, Display: effortLevelDisplay(value)})
	}
	return levels
}

func effortLevelDisplay(value string) string {
	switch value {
	case "":
		return ""
	case "xhigh":
		return "X-High"
	default:
		return strings.ToUpper(value[:1]) + value[1:]
	}
}

// Model represents an AI model configuration.
type Model struct {
	ID               string       `json:"id"`
	Type             Type         `json:"type,omitempty"`
	Name             string       `json:"name"`
	Pricing          Pricing      `json:"pricing"`
	ContextWindow    int64        `json:"context_window"`
	DefaultMaxTokens int64        `json:"default_max_tokens"`
	Reasoning        Reasoning    `json:"reasoning"`
	Capabilities     Capabilities `json:"capabilities"`
	MaxAttachments   int          `json:"max_attachments,omitempty"`
	Options          ModelOptions `json:"options,omitzero"`
}

// EffectiveType returns the endpoint type for this model, falling back to the
// provider's Type when the model does not override it.
func (m Model) EffectiveType(providerType Type) Type {
	if m.Type != "" {
		return m.Type
	}
	return providerType
}

// CanReason reports whether the model supports reasoning at all.
func (m Model) CanReason() bool {
	return m.Reasoning.Thinking != "" && m.Reasoning.Thinking != ThinkingNever
}

// ReasoningEffortLevels returns the selectable reasoning effort values of the
// model, or nil when it does not support effort levels.
func (m Model) ReasoningEffortLevels() []string {
	values := make([]string, 0, len(m.Reasoning.EffortLevels))
	for _, level := range m.Reasoning.EffortLevels {
		values = append(values, level.Value)
	}
	return values
}

// KnownProviders returns all the known inference providers.
func KnownProviders() []InferenceProvider {
	return []InferenceProvider{
		InferenceProviderHyper,
		InferenceProviderOpenAI,
		InferenceProviderSynthetic,
		InferenceProviderAnthropic,
		InferenceProviderGemini,
		InferenceProviderAzure,
		InferenceProviderBedrock,
		InferenceProviderBedrockEurope,
		InferenceProviderVertexAI,
		InferenceProviderXAI,
		InferenceProviderZAI,
		InferenceProviderDeepSeek,
		InferenceProviderZhipu,
		InferenceProviderZhipuCoding,
		InferenceProviderGROQ,
		InferenceProviderOpenRouter,
		InferenceProviderCerebras,
		InferenceProviderVenice,
		InferenceProviderChutes,
		InferenceProviderHuggingFace,
		InferenceAIHubMix,
		InferenceKimiCoding,
		InferenceProviderCopilot,
		InferenceProviderCortecs,
		InferenceProviderVercel,
		InferenceProviderMiniMax,
		InferenceProviderMiniMaxChina,
		InferenceProviderIoNet,
		InferenceProviderQiniuCloud,
		InferenceProviderAvian,
		InferenceProviderNebius,
		InferenceProviderNeuralwatt,
		InferenceProviderOpenCodeZen,
		InferenceProviderOpenCodeGo,
		InferenceProviderAlibabaSingapore,
		InferenceProviderAlibabaUS,
		InferenceProviderQwenCloudTokenPlan,
		InferenceProviderQwenCloudPaygSingapore,
		InferenceProviderQwenCloudPaygUS,
		InferenceProviderQianwenTokenPlan,
		InferenceProviderQianwenPaygChina,
		InferenceProviderFireworks,
		InferenceProviderBaseten,
		InferenceProviderBroadNet,
		InferenceProviderBroadNetPlan,
		InferenceProviderMoonshot,
		InferenceProviderAtlasCloud,
		InferenceProviderCoralBricks,
		InferenceProviderScaleway,
		InferenceProviderPareto,
		InferenceProviderAMDTokenLab,
		InferenceProviderXiaomiMimo,
		InferenceProviderMistral,
		InferenceProviderFastino,
	}
}

// KnownProviderTypes returns all the known API endpoint types.
func KnownProviderTypes() []Type {
	return []Type{
		TypeCompletions,
		TypeResponses,
		TypeMessages,
	}
}

// KnownRequestEncodings returns all the known request encodings.
func KnownRequestEncodings() []RequestEncoding {
	return []RequestEncoding{
		RequestEncodingNone,
		RequestEncodingBrotli,
		RequestEncodingGzip,
	}
}
