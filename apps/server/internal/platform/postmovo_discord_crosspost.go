package platform

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
)

// PostMovo fork: a message in an announcement channel reaches the servers that
// follow the channel only after Discord was asked to publish it there too.

// Crossposter passes an already published post on to the followers of its
// channel. A failure never touches the post itself.
type Crossposter interface {
	Crosspost(ctx context.Context, settings map[string]any, externalID string) error
}

// WantsCrosspost reports whether the author asked for it.
func WantsCrosspost(settings map[string]any) bool {
	return settingBool(settings, "crosspost")
}

func (d *DiscordBotAdapter) Crosspost(ctx context.Context, settings map[string]any, externalID string) error {
	endpoint := discordAPIBase + "/channels/" + url.PathEscape(settingString(settings, "channel_id")) +
		"/messages/" + url.PathEscape(externalID) + "/crosspost"
	if _, err := DoRequest(ctx, http.MethodPost, endpoint, nil, map[string]string{headerAuthorization: "Bot " + d.botToken}); err != nil {
		return fmt.Errorf("sending the discord message to followers: %w", normalizeDiscordBotTokenError(err))
	}
	return nil
}

func (c discordPermissionContext) announces(channelID string) bool {
	for _, channel := range c.channels {
		if channel.ID == channelID {
			return channel.Type == discordGuildAnnouncementChannel
		}
	}
	return false
}
