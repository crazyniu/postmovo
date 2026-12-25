package main

import (
	"log"
	"strings"
	"time"

	"github.com/openpost/backend/internal/ai"
	"github.com/openpost/backend/internal/config"
	"github.com/openpost/backend/internal/services/imagecaption"
)

const (
	contentAIRequestTimeout = 150 * time.Second
	contentAIMaxRetries     = 12
	// A four-option build runs the director, the writer and, after a creative
	// critique, one rewrite in sequence. Each request may take the full request
	// timeout, and the build must still finish inside its 10-minute job.
	publicationBuilderTimeout = 8 * time.Minute

	openAIBaseURL = "https://api.openai.com/v1"
)

func openRouterConfig(cfg *config.Config) ai.OpenRouterConfig {
	return ai.OpenRouterConfig{
		APIKey:             cfg.AIAPIKey,
		BaseURL:            cfg.AIBaseURL,
		CompatibleEndpoint: strings.TrimSpace(cfg.AIBaseURL) != "",
		HTTPReferer:        cfg.PublicURL,
		XTitle:             "PostMovo",
	}
}

// imageCaptionConfig returns the client and the model that describe images. A
// key of OpenAI itself comes first and works without the general AI key. It
// returns ok=false when there is neither.
func imageCaptionConfig(cfg *config.Config) (client ai.OpenRouterConfig, model string, ok bool) {
	if cfg.PostmovoOpenAIAPIKey != "" {
		return ai.OpenRouterConfig{
			APIKey: cfg.PostmovoOpenAIAPIKey, BaseURL: openAIBaseURL, CompatibleEndpoint: true,
		}, strings.TrimPrefix(cfg.ImageCaptionModel, "openai/"), true
	}
	client = openRouterConfig(cfg)
	client.Provider = cfg.ImageCaptionProvider
	client.RequireZDR = cfg.ImageCaptionRequireZDR
	return client, cfg.ImageCaptionModel, cfg.AIAPIKey != ""
}

// newImageCaptioner returns nil when no key is configured.
func newImageCaptioner(cfg *config.Config) (imagecaption.Captioner, error) {
	clientConfig, model, ok := imageCaptionConfig(cfg)
	if !ok {
		return nil, nil
	}
	generator, err := ai.NewOpenRouter(clientConfig)
	if err != nil {
		return nil, err
	}
	captioner, err := imagecaption.New(generator, model)
	if err != nil {
		return nil, err
	}
	log.Printf(
		"Automatic image captioning enabled with model %s provider %s zero_data_retention=%t",
		model, clientConfig.Provider, clientConfig.RequireZDR,
	)
	return captioner, nil
}

func contentAIConfig(cfg *config.Config) ai.OpenRouterConfig {
	client := openRouterConfig(cfg)
	client.Timeout = contentAIRequestTimeout
	client.MaxRetries = contentAIMaxRetries
	client.Provider = cfg.ContentAIProvider
	client.RequireZDR = cfg.ContentAIRequireZDR
	return client
}

// openRouterDecisionConfig builds the dedicated decision-model client config.
// It returns ok=false when decisions are disabled, no AI key is configured, or
// no decision model is set.
func openRouterDecisionConfig(cfg *config.Config) (ai.OpenRouterConfig, bool) {
	if strings.TrimSpace(cfg.AIAPIKey) == "" || !cfg.DecisionAIEnabled || cfg.DecisionModel == "" {
		return ai.OpenRouterConfig{}, false
	}
	client := openRouterConfig(cfg)
	client.Timeout = contentAIRequestTimeout
	client.Provider = cfg.EffectiveDecisionProvider()
	client.RequireZDR = cfg.EffectiveDecisionRequireZDR()
	return client, true
}
