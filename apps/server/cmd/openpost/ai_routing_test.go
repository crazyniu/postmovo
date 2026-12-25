package main

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/openpost/backend/internal/ai"
	"github.com/openpost/backend/internal/config"
	"github.com/openpost/backend/internal/jobregistry"
	"github.com/openpost/backend/internal/services/imagecaption"
	"github.com/stretchr/testify/require"
)

func TestPublicationBuilderDeadlineFitsItsSequentialRequests(t *testing.T) {
	// Director, writer, and one rewrite after the creative critique.
	require.GreaterOrEqual(t, publicationBuilderTimeout, 3*contentAIRequestTimeout)
	require.Less(t, publicationBuilderTimeout, jobregistry.Timeout(jobregistry.TypePublicationBuild))
}

func TestOpenRouterDecisionConfigRespectsEnablementRoutingAndGateway(t *testing.T) {
	cfg := &config.Config{
		AIAPIKey:             "or-key",
		PublicURL:            "https://app.postmovo.com",
		DecisionAIEnabled:    true,
		DecisionModel:        "typesafe/jev-1.13",
		DecisionAIRequireZDR: true,
	}
	decisionCfg, ok := openRouterDecisionConfig(cfg)
	require.True(t, ok)
	require.Equal(t, "typesafe", decisionCfg.Provider)
	require.True(t, decisionCfg.RequireZDR)
	require.False(t, decisionCfg.CompatibleEndpoint)

	cfg.DecisionAIProvider = "azure/eu"
	decisionCfg, ok = openRouterDecisionConfig(cfg)
	require.True(t, ok)
	require.Equal(t, "azure/eu", decisionCfg.Provider)

	cfg.AIBaseURL = "https://gateway.example.test/v1"
	decisionCfg, ok = openRouterDecisionConfig(cfg)
	require.True(t, ok)
	require.True(t, decisionCfg.CompatibleEndpoint)
	require.Empty(t, decisionCfg.Provider)

	cfg.DecisionAIEnabled = false
	_, ok = openRouterDecisionConfig(cfg)
	require.False(t, ok)
}

type httpClientFunc func(*http.Request) (*http.Response, error)

func (f httpClientFunc) Do(request *http.Request) (*http.Response, error) { return f(request) }

func TestOpenAIKeyDescribesImagesAndTurnsNothingElseOn(t *testing.T) {
	t.Setenv("OPENPOST_AI_API_KEY", "")
	t.Setenv("OPENROUTER_API_KEY", "")
	t.Setenv("OPENPOST_IMAGE_CAPTION_MODEL", "")
	t.Setenv("OPENPOST_IMAGE_CAPTION_PROVIDER", "azure/eu")
	t.Setenv(config.PostmovoOpenAIAPIKeyEnv, " sk-images \n")
	cfg := config.Load()
	require.Empty(t, cfg.AIAPIKey, "the post builder needs the general key")
	_, decides := openRouterDecisionConfig(cfg)
	require.False(t, decides)

	client, model, ok := imageCaptionConfig(cfg)
	require.True(t, ok)
	var sent map[string]any
	client.HTTPClient = httpClientFunc(func(request *http.Request) (*http.Response, error) {
		require.Equal(t, "https://api.openai.com/v1/chat/completions", request.URL.String())
		require.Equal(t, "Bearer sk-images", request.Header.Get("Authorization"))
		require.NoError(t, json.NewDecoder(request.Body).Decode(&sent))
		// Shape of the answer: https://developers.openai.com/api/reference/resources/chat
		return &http.Response{
			StatusCode: http.StatusOK, Header: http.Header{"Content-Type": {"application/json"}}, Request: request,
			Body: io.NopCloser(strings.NewReader(`{"id":"chatcmpl-1","object":"chat.completion","model":"gpt-6-luna","choices":[{"index":0,"message":{"role":"assistant","content":"A red bicycle leans on a wall."},"finish_reason":"stop"}],"usage":{"prompt_tokens":300,"completion_tokens":9,"total_tokens":309}}`)),
		}, nil
	})
	generator, err := ai.NewOpenRouter(client)
	require.NoError(t, err)
	captioner, err := imagecaption.New(generator, model)
	require.NoError(t, err)
	result, err := captioner.Caption(t.Context(), imagecaption.Input{Image: []byte{0xff, 0xd8, 0xff}, MIMEType: "image/jpeg"})
	require.NoError(t, err)
	require.Equal(t, "A red bicycle leans on a wall.", result.AltText)
	require.Equal(t, "gpt-6-luna", sent["model"], "OpenAI knows its models without the vendor's name")
	require.Equal(t, "none", sent["reasoning_effort"])
	require.NotContains(t, sent, "provider", "OpenAI refuses OpenRouter's routing field")
}

func TestImageDescriptionsAreOffWithoutAKey(t *testing.T) {
	captioner, err := newImageCaptioner(&config.Config{ImageCaptionModel: "openai/gpt-6-luna"})
	require.NoError(t, err)
	require.Nil(t, captioner)
}
