package platform

import (
	"errors"
	"io"
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSlackHidesLinkPreviewsWhenTheAuthorTurnsThemOff(t *testing.T) {
	sent := false
	slackServer(t, func(r *http.Request, body string) string {
		if r.URL.Path == "/api/chat.postMessage" {
			sent = true
			require.Contains(t, body, `"unfurl_links":false`)
			require.Contains(t, body, `"unfurl_media":false`)
			return `{"ok":true,"channel":"C1234567","ts":"1720000000.123456"}`
		}
		return `{"ok":true,"channel":"C1234567","permalink":"https://demo.slack.com/archives/C1234567/p1720000000123456"}`
	})
	_, err := (&SlackAdapter{}).Publish(t.Context(), slackTestToken, "C1234567", &PublishRequest{
		Content: "https://example.com", Settings: map[string]any{"unfurl_links": false},
	})
	require.NoError(t, err)
	require.True(t, sent)
}

func TestThreadsTopicLeavesOutWhatThreadsRefuses(t *testing.T) {
	for typed, want := range map[string]string{
		"Small business": "Small business",
		"#Launch":        "Launch",
		" R&D v1.2 ":     "RD v12",
		"&.":             "",
	} {
		payload := map[string]string{}
		require.NoError(t, applyThreadsSettings(payload, &PublishRequest{Settings: map[string]any{"topic_tag": typed}}))
		require.Equal(t, want, payload["topic_tag"], typed)
	}
}

func TestGoogleBusinessCallButtonHasNoLink(t *testing.T) {
	button, err := googleBusinessCallToActionPayload(map[string]any{"call_to_action": "call", "action_url": "tel:+15550100"})
	require.NoError(t, err)
	require.Equal(t, &googleBusinessCallToAction{ActionType: "CALL"}, button)

	for _, link := range []string{"", "tel:+15550100", "example.com"} {
		_, err = googleBusinessCallToActionPayload(map[string]any{"call_to_action": "book", "action_url": link})
		require.Error(t, err, link)
	}
}

// discordTestServer answers for a server with a text and an announcement channel.
func discordTestServer(t *testing.T, permissions string, message func(*http.Request) string) {
	t.Helper()
	original := httpClient
	t.Cleanup(func() { httpClient = original })
	httpClient = &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		switch req.URL.Path {
		case "/api/v10/guilds/100":
			return jsonResponse(req, `{"id":"100","roles":[{"id":"100","permissions":"`+permissions+`"}]}`), nil
		case "/api/v10/users/@me":
			return jsonResponse(req, `{"id":"bot-1"}`), nil
		case "/api/v10/guilds/100/members/bot-1":
			return jsonResponse(req, `{"user":{"id":"bot-1"}}`), nil
		case "/api/v10/guilds/100/channels":
			return jsonResponse(req, `[{"id":"text","guild_id":"100","name":"general","type":0},{"id":"news","guild_id":"100","name":"news","type":5}]`), nil
		case "/api/v10/oauth2/applications/@me":
			return jsonResponse(req, `{"id":"app-1","flags":0}`), nil
		}
		if message != nil {
			return jsonResponse(req, message(req)), nil
		}
		return nil, errors.New("unexpected request " + req.URL.Path)
	})}
}

func newTestDiscordBot() *DiscordBotAdapter {
	return NewDiscordBotAdapter("app", "secret", "bot-token", "https://openpost.test/callback")
}

func TestDiscordOffersOnlyWhatTheChannelAllows(t *testing.T) {
	for _, tc := range []struct {
		name, permissions, channel string
		tts, crosspost             bool
	}{
		{"text channel", "3072", "text", false, false},
		{"text channel with speech", "7168", "text", true, false},
		{"announcement channel", "3072", "news", false, true},
		{"no channel yet", "7168", "", false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			discordTestServer(t, tc.permissions, nil)
			result, err := newTestDiscordBot().ResolveAccountPublishingCapabilities(t.Context(), "discord-guild:100",
				AccountCapabilityInput{Settings: map[string]any{"channel_id": tc.channel}})
			require.NoError(t, err)
			require.Equal(t, tc.tts, result.AvailableFeatures["tts"])
			require.Equal(t, tc.crosspost, result.AvailableFeatures["crosspost"])
		})
	}
}

func TestDiscordReadsAMessageAloudOnlyWhenAsked(t *testing.T) {
	for _, tts := range []bool{true, false} {
		var sent string
		discordTestServer(t, "7168", func(req *http.Request) string {
			body, err := io.ReadAll(req.Body)
			require.NoError(t, err)
			sent = string(body)
			return `{"id":"message-1","channel_id":"text"}`
		})
		_, err := newTestDiscordBot().Publish(t.Context(), "ignored", "100",
			&PublishRequest{Content: "Hello", Settings: map[string]any{"channel_id": "text", "tts": tts}})
		require.NoError(t, err)
		require.NotEmpty(t, sent)
		if tts {
			require.Contains(t, sent, `"tts":true`)
		} else {
			require.NotContains(t, sent, "tts")
		}
	}
}

func TestDiscordSendsAMessageToFollowers(t *testing.T) {
	var asked *url.URL
	discordTestServer(t, "3072", func(req *http.Request) string {
		require.Equal(t, http.MethodPost, req.Method)
		require.Equal(t, "Bot bot-token", req.Header.Get("Authorization"))
		asked = req.URL
		return `{"id":"message-1"}`
	})
	settings := map[string]any{"channel_id": "news", "crosspost": true}
	require.True(t, WantsCrosspost(settings))
	require.False(t, WantsCrosspost(map[string]any{"channel_id": "news"}))
	require.NoError(t, newTestDiscordBot().Crosspost(t.Context(), settings, "message-1"))
	require.Equal(t, "/api/v10/channels/news/messages/message-1/crosspost", asked.Path)
}
