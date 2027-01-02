// Package providers provides a registry of inference providers
package providers

import (
	_ "embed"
	"encoding/json"
	"log"

	"charm.land/catwalk/v3/internal/v2compat"
	"charm.land/catwalk/v3/pkg/catwalk"
)

//go:embed configs/hyper.json
var hyperConfig []byte

//go:embed configs/aihubmix.json
var aiHubMixConfig []byte

//go:embed configs/alibaba-singapore.json
var alibabaSingaporeConfig []byte

//go:embed configs/alibaba-united-states.json
var alibabaUnitedStatesConfig []byte

//go:embed configs/qwencloud-token-plan.json
var qwenCloudTokenPlanConfig []byte

//go:embed configs/qwencloud-payg-singapore.json
var qwenCloudPaygSingaporeConfig []byte

//go:embed configs/qwencloud-payg-us.json
var qwenCloudPaygUSConfig []byte

//go:embed configs/qianwen-token-plan.json
var qianwenTokenPlanConfig []byte

//go:embed configs/qianwen-payg-china.json
var qianwenPaygChinaConfig []byte

//go:embed configs/amd-tokenlab.json
var amdTokenLabConfig []byte

//go:embed configs/anthropic.json
var anthropicConfig []byte

//go:embed configs/atlascloud.json
var atlasCloudConfig []byte

//go:embed configs/baseten.json
var basetenConfig []byte

//go:embed configs/avian.json
var avianConfig []byte

//go:embed configs/azure.json
var azureConfig []byte

//go:embed configs/bedrock-united-states.json
var bedrockUnitedStatesConfig []byte

//go:embed configs/bedrock-europe.json
var bedrockEuropeConfig []byte

//go:embed configs/broadnet.json
var broadNetConfig []byte

//go:embed configs/broadnet-plan.json
var broadNetPlanConfig []byte

//go:embed configs/cerebras.json
var cerebrasConfig []byte

//go:embed configs/chutes.json
var chutesConfig []byte

//go:embed configs/coralbricks.json
var coralBricksConfig []byte

//go:embed configs/copilot.json
var copilotConfig []byte

//go:embed configs/cortecs.json
var cortecsConfig []byte

//go:embed configs/deepseek.json
var deepSeekConfig []byte

//go:embed configs/fastino.json
var fastinoConfig []byte

//go:embed configs/fireworks.json
var fireworksConfig []byte

//go:embed configs/gemini.json
var geminiConfig []byte

//go:embed configs/groq.json
var groqConfig []byte

//go:embed configs/huggingface.json
var huggingFaceConfig []byte

//go:embed configs/ionet.json
var ioNetConfig []byte

//go:embed configs/kimi.json
var kimiCodingConfig []byte

//go:embed configs/minimax.json
var miniMaxConfig []byte

//go:embed configs/moonshot.json
var moonshotConfig []byte

//go:embed configs/minimax-china.json
var miniMaxChinaConfig []byte

//go:embed configs/mistral.json
var mistralConfig []byte

//go:embed configs/nebius.json
var nebiusConfig []byte

//go:embed configs/neuralwatt.json
var neuralwattConfig []byte

//go:embed configs/openai.json
var openAIConfig []byte

//go:embed configs/opencode-go.json
var openCodeGoConfig []byte

//go:embed configs/opencode-zen.json
var openCodeZenConfig []byte

//go:embed configs/openrouter.json
var openRouterConfig []byte

//go:embed configs/pareto.json
var paretoConfig []byte

//go:embed configs/qiniucloud.json
var qiniuCloudConfig []byte

//go:embed configs/scaleway.json
var scalewayConfig []byte

//go:embed configs/synthetic.json
var syntheticConfig []byte

//go:embed configs/vercel.json
var vercelConfig []byte

//go:embed configs/venice.json
var veniceConfig []byte

//go:embed configs/vertexai.json
var vertexAIConfig []byte

//go:embed configs/xai.json
var xAIConfig []byte

//go:embed configs/xiaomi-mimo.json
var xiaomiMimoConfig []byte

//go:embed configs/zai.json
var zAIConfig []byte

//go:embed configs/zhipu.json
var zhipuConfig []byte

//go:embed configs/zhipu-coding.json
var zhipuCodingConfig []byte

// ProviderFunc is a function that returns a Provider.
type ProviderFunc func() catwalk.Provider

var providerRegistry = []ProviderFunc{
	// Let's keep the main providers at the top.
	hyperProvider,
	anthropicProvider,
	openAIProvider,
	geminiProvider,
	xAIProvider,
	zAIProvider,
	kimiCodingProvider,
	miniMaxProvider,
	miniMaxChinaProvider,
	moonshotProvider,
	syntheticProvider,

	// The remaining will be in alphabetical order.
	aiHubMixProvider,
	alibabaSingaporeProvider,
	alibabaUnitedStatesProvider,
	qwenCloudTokenPlanProvider,
	qwenCloudPaygSingaporeProvider,
	qwenCloudPaygUSProvider,
	qianwenTokenPlanProvider,
	qianwenPaygChinaProvider,
	amdTokenLabProvider,
	atlasCloudProvider,
	basetenProvider,
	avianProvider,
	azureProvider,
	bedrockUnitedStatesProvider,
	bedrockEuropeProvider,
	broadNetProvider,
	broadNetPlanProvider,
	cerebrasProvider,
	chutesProvider,
	coralBricksProvider,
	copilotProvider,
	cortecsProvider,
	deepSeekProvider,
	fastinoProvider,
	fireworksProvider,
	groqProvider,
	huggingFaceProvider,
	ioNetProvider,
	mistralProvider,
	nebiusProvider,
	neuralwattProvider,
	openCodeGoProvider,
	openCodeZenProvider,
	openRouterProvider,
	paretoProvider,
	qiniuCloudProvider,
	scalewayProvider,
	vercelProvider,
	veniceProvider,
	vertexAIProvider,
	xiaomiMimoProvider,
	zhipuProvider,
	zhipuCodingProvider,
}

// GetAll returns all registered providers.
func GetAll() []catwalk.Provider {
	providers := make([]catwalk.Provider, 0, len(providerRegistry))
	for _, providerFunc := range providerRegistry {
		providers = append(providers, providerFunc())
	}
	return providers
}

// GetAllV2 returns all registered providers in the legacy v2 schema,
// derived automatically from the v3 data.
func GetAllV2() []v2compat.Provider {
	return v2compat.FromProviders(GetAll())
}

func loadProviderFromConfig(configData []byte) catwalk.Provider {
	var p catwalk.Provider
	if err := json.Unmarshal(configData, &p); err != nil {
		log.Printf("Error loading provider config: %v", err)
		return catwalk.Provider{}
	}
	return p
}

func hyperProvider() catwalk.Provider {
	return loadProviderFromConfig(hyperConfig)
}

func aiHubMixProvider() catwalk.Provider {
	return loadProviderFromConfig(aiHubMixConfig)
}

func alibabaSingaporeProvider() catwalk.Provider {
	return loadProviderFromConfig(alibabaSingaporeConfig)
}

func alibabaUnitedStatesProvider() catwalk.Provider {
	return loadProviderFromConfig(alibabaUnitedStatesConfig)
}

func qwenCloudTokenPlanProvider() catwalk.Provider {
	return loadProviderFromConfig(qwenCloudTokenPlanConfig)
}

func qwenCloudPaygSingaporeProvider() catwalk.Provider {
	return loadProviderFromConfig(qwenCloudPaygSingaporeConfig)
}

func qwenCloudPaygUSProvider() catwalk.Provider {
	return loadProviderFromConfig(qwenCloudPaygUSConfig)
}

func qianwenTokenPlanProvider() catwalk.Provider {
	return loadProviderFromConfig(qianwenTokenPlanConfig)
}

func qianwenPaygChinaProvider() catwalk.Provider {
	return loadProviderFromConfig(qianwenPaygChinaConfig)
}

func amdTokenLabProvider() catwalk.Provider {
	return loadProviderFromConfig(amdTokenLabConfig)
}

func anthropicProvider() catwalk.Provider {
	return loadProviderFromConfig(anthropicConfig)
}

func atlasCloudProvider() catwalk.Provider {
	return loadProviderFromConfig(atlasCloudConfig)
}

func basetenProvider() catwalk.Provider {
	return loadProviderFromConfig(basetenConfig)
}

func avianProvider() catwalk.Provider {
	return loadProviderFromConfig(avianConfig)
}

func azureProvider() catwalk.Provider {
	return loadProviderFromConfig(azureConfig)
}

func bedrockUnitedStatesProvider() catwalk.Provider {
	return loadProviderFromConfig(bedrockUnitedStatesConfig)
}

func bedrockEuropeProvider() catwalk.Provider {
	return loadProviderFromConfig(bedrockEuropeConfig)
}

func broadNetProvider() catwalk.Provider {
	return loadProviderFromConfig(broadNetConfig)
}

func broadNetPlanProvider() catwalk.Provider {
	return loadProviderFromConfig(broadNetPlanConfig)
}

func cerebrasProvider() catwalk.Provider {
	return loadProviderFromConfig(cerebrasConfig)
}

func chutesProvider() catwalk.Provider {
	return loadProviderFromConfig(chutesConfig)
}

func coralBricksProvider() catwalk.Provider {
	return loadProviderFromConfig(coralBricksConfig)
}

func copilotProvider() catwalk.Provider {
	return loadProviderFromConfig(copilotConfig)
}

func cortecsProvider() catwalk.Provider {
	return loadProviderFromConfig(cortecsConfig)
}

func deepSeekProvider() catwalk.Provider {
	return loadProviderFromConfig(deepSeekConfig)
}

func fastinoProvider() catwalk.Provider {
	return loadProviderFromConfig(fastinoConfig)
}

func fireworksProvider() catwalk.Provider {
	return loadProviderFromConfig(fireworksConfig)
}

func geminiProvider() catwalk.Provider {
	return loadProviderFromConfig(geminiConfig)
}

func groqProvider() catwalk.Provider {
	return loadProviderFromConfig(groqConfig)
}

func huggingFaceProvider() catwalk.Provider {
	return loadProviderFromConfig(huggingFaceConfig)
}

func ioNetProvider() catwalk.Provider {
	return loadProviderFromConfig(ioNetConfig)
}

func kimiCodingProvider() catwalk.Provider {
	return loadProviderFromConfig(kimiCodingConfig)
}

func miniMaxProvider() catwalk.Provider {
	return loadProviderFromConfig(miniMaxConfig)
}

func miniMaxChinaProvider() catwalk.Provider {
	return loadProviderFromConfig(miniMaxChinaConfig)
}

func mistralProvider() catwalk.Provider {
	return loadProviderFromConfig(mistralConfig)
}

func moonshotProvider() catwalk.Provider {
	return loadProviderFromConfig(moonshotConfig)
}

func nebiusProvider() catwalk.Provider {
	return loadProviderFromConfig(nebiusConfig)
}

func neuralwattProvider() catwalk.Provider {
	return loadProviderFromConfig(neuralwattConfig)
}

func openAIProvider() catwalk.Provider {
	return loadProviderFromConfig(openAIConfig)
}

func openCodeGoProvider() catwalk.Provider {
	return loadProviderFromConfig(openCodeGoConfig)
}

func openCodeZenProvider() catwalk.Provider {
	return loadProviderFromConfig(openCodeZenConfig)
}

func openRouterProvider() catwalk.Provider {
	return loadProviderFromConfig(openRouterConfig)
}

func paretoProvider() catwalk.Provider {
	return loadProviderFromConfig(paretoConfig)
}

func qiniuCloudProvider() catwalk.Provider {
	return loadProviderFromConfig(qiniuCloudConfig)
}

func scalewayProvider() catwalk.Provider {
	return loadProviderFromConfig(scalewayConfig)
}

func syntheticProvider() catwalk.Provider {
	return loadProviderFromConfig(syntheticConfig)
}

func vercelProvider() catwalk.Provider {
	return loadProviderFromConfig(vercelConfig)
}

func veniceProvider() catwalk.Provider {
	return loadProviderFromConfig(veniceConfig)
}

func vertexAIProvider() catwalk.Provider {
	return loadProviderFromConfig(vertexAIConfig)
}

func xAIProvider() catwalk.Provider {
	return loadProviderFromConfig(xAIConfig)
}

func xiaomiMimoProvider() catwalk.Provider {
	return loadProviderFromConfig(xiaomiMimoConfig)
}

func zAIProvider() catwalk.Provider {
	return loadProviderFromConfig(zAIConfig)
}

func zhipuProvider() catwalk.Provider {
	return loadProviderFromConfig(zhipuConfig)
}

func zhipuCodingProvider() catwalk.Provider {
	return loadProviderFromConfig(zhipuCodingConfig)
}
