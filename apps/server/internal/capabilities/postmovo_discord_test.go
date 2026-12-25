package capabilities

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// Whether a channel allows these is known only once it is chosen, so the
// catalogue itself must not refuse them.
func TestDiscordChannelOptionsAreNotRefusedByTheCatalogue(t *testing.T) {
	capability, found := Find(ProviderDiscord, "short_text")
	require.True(t, found)
	settings := map[string]any{"channel_id": "news", "crosspost": true, "tts": true}
	for _, field := range capability.Settings {
		if field.Key == "crosspost" || field.Key == "tts" {
			require.Empty(t, validateSettingDefinition(capability, field, settings, 0), field.Key)
		}
	}
}
