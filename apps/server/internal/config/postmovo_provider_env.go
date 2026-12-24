package config

import (
	"log"
	"strings"

	"github.com/openpost/backend/internal/platform"
)

// networkVariables names the environment variables of one network's app, one
// line per value, so a self-hosted .env needs no JSON (PostMovo fork). X,
// LinkedIn, Threads and Mastodon have upstream's variables of the same form.
type networkVariables struct {
	app    platform.AppConfig
	prefix string
	fields []string
}

var (
	oauthFields = []string{"CLIENT_ID", "CLIENT_SECRET"}

	networkAppVariables = []networkVariables{
		{platform.AppConfig{Provider: "facebook"}, "FACEBOOK", oauthFields},
		{platform.AppConfig{Provider: "instagram"}, "INSTAGRAM", oauthFields},
		{platform.AppConfig{Provider: "instagram", ConnectionMode: platform.ConnectionModeInstagramLogin}, "INSTAGRAM_LOGIN", oauthFields},
		{platform.AppConfig{Provider: "tiktok"}, "TIKTOK", oauthFields},
		{platform.AppConfig{Provider: "youtube"}, "YOUTUBE", oauthFields},
		{platform.AppConfig{Provider: "googlebusiness"}, "GOOGLE_BUSINESS", oauthFields},
		{platform.AppConfig{Provider: "pinterest"}, "PINTEREST", oauthFields},
		{platform.AppConfig{Provider: "tumblr"}, "TUMBLR", oauthFields},
		{platform.AppConfig{Provider: "twitch"}, "TWITCH", oauthFields},
		{platform.AppConfig{Provider: "kick"}, "KICK", oauthFields},
		{platform.AppConfig{Provider: "dribbble"}, "DRIBBBLE", oauthFields},
		{platform.AppConfig{Provider: "slack"}, "SLACK", oauthFields},
		{platform.AppConfig{Provider: "discord", ConnectionMode: platform.ConnectionModeBot}, "DISCORD", []string{"CLIENT_ID", "CLIENT_SECRET", "BOT_TOKEN"}},
		{platform.AppConfig{Provider: "telegram"}, "TELEGRAM", []string{"BOT_TOKEN", "BOT_USERNAME", "WEBHOOK_SECRET"}},
	}
)

// networkAppsFromVariables returns the apps whose values are all set. An app
// with a value missing would stop the server from starting, so it stays off
// and the log says what is missing.
func networkAppsFromVariables(frontendURL string) []platform.AppConfig {
	var apps []platform.AppConfig
	for _, network := range networkAppVariables {
		app := network.app
		targets := map[string]*string{
			"CLIENT_ID": &app.ClientID, "CLIENT_SECRET": &app.ClientSecret,
			"BOT_TOKEN": &app.BotToken, "BOT_USERNAME": &app.BotUsername, "WEBHOOK_SECRET": &app.WebhookSecret,
		}
		var missing []string
		for _, field := range network.fields {
			name := network.prefix + "_" + field
			if *targets[field] = strings.TrimSpace(getEnvDefault(name, "")); *targets[field] == "" {
				missing = append(missing, name)
			}
		}
		switch {
		case len(missing) == len(network.fields):
		case len(missing) > 0:
			log.Printf("WARNING: %s stays off: set %s too", network.prefix, strings.Join(missing, " and "))
		case app.Provider == "telegram" && !strings.HasPrefix(frontendURL, "https://"):
			log.Printf("WARNING: TELEGRAM stays off: Telegram needs an https address in OPENPOST_APP_URL")
		default:
			apps = append(apps, app)
		}
	}
	return apps
}
