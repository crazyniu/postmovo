package config

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/platform"
)

func networkApps(cfg *Config, provider string) []platform.AppConfig {
	var apps []platform.AppConfig
	for _, app := range cfg.ProviderApps {
		if app.Provider == provider {
			apps = append(apps, app)
		}
	}
	return apps
}

func TestEveryNetworkTakesItsKeysOneLineEach(t *testing.T) {
	t.Setenv("OPENPOST_APP_URL", "https://social.example.com")
	for _, network := range networkAppVariables {
		for _, field := range network.fields {
			t.Setenv(network.prefix+"_"+field, network.prefix+"-"+field)
		}
	}
	cfg := Load()

	require.Equal(t, []platform.AppConfig{{
		Provider: "youtube", ConnectionMode: platform.ConnectionModeOAuth,
		ClientID: "YOUTUBE-CLIENT_ID", ClientSecret: "YOUTUBE-CLIENT_SECRET",
		RedirectURI: "https://social.example.com/api/v1/accounts/youtube/callback",
	}}, networkApps(cfg, "youtube"))
	require.Len(t, networkApps(cfg, "instagram"), 2)
	require.Len(t, networkApps(cfg, "discord"), 2, "incoming webhooks stay beside the bot")
	telegram := networkApps(cfg, "telegram")
	require.Len(t, telegram, 1)
	require.Equal(t, "TELEGRAM-WEBHOOK_SECRET", telegram[0].WebhookSecret)
	for _, app := range cfg.ProviderApps {
		require.NoError(t, platform.ValidateAppConfig(app))
	}
}

func TestANetworkWithAMissingValueStaysOff(t *testing.T) {
	t.Setenv("OPENPOST_APP_URL", "http://localhost:8080")
	t.Setenv("PINTEREST_CLIENT_ID", "id")
	t.Setenv("DISCORD_BOT_TOKEN", "token")
	for _, field := range []string{"BOT_TOKEN", "BOT_USERNAME", "WEBHOOK_SECRET"} {
		t.Setenv("TELEGRAM_"+field, "value") // Telegram cannot reach an address without https.
	}
	cfg := Load()

	require.Empty(t, networkApps(cfg, "pinterest"))
	require.Empty(t, networkApps(cfg, "telegram"))
	require.Len(t, networkApps(cfg, "discord"), 1)
	require.Empty(t, networkApps(cfg, "youtube"))
}

func TestTheAppRegistryWinsOverSingleVariables(t *testing.T) {
	t.Setenv("YOUTUBE_CLIENT_ID", "from-line")
	t.Setenv("YOUTUBE_CLIENT_SECRET", "secret")
	t.Setenv("OPENPOST_PROVIDER_APPS", `[{"provider":"youtube","client_id":"from-registry","client_secret":"secret"}]`)
	apps := networkApps(Load(), "youtube")
	require.Len(t, apps, 1)
	require.Equal(t, "from-registry", apps[0].ClientID)
}
