package capabilities

import (
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/providerlimits"
)

// PostMovo fork: Tumblr, Twitch, Kick, Dribbble and Whop.

func postmovoNetworkCapabilities(text MediaConstraint, defaultQueued func(Capability) Capability) []Capability {
	pictures := []string{"image/jpeg", "image/png", "image/webp", "image/gif"}
	return []Capability{
		defaultQueued(Capability{Provider: ProviderTumblr, Profile: models.ContentProfileShortText, Label: "Tumblr post", TextLimit: providerlimits.TumblrTextLimit, Media: text, MediaShapes: []string{MediaShapeText, MediaShapeLink}, Settings: tumblrSettings()}),
		defaultQueued(Capability{Provider: ProviderTumblr, Profile: models.ContentProfileImagePost, Label: "Tumblr photo post", TextLimit: providerlimits.TumblrTextLimit, Media: MediaConstraint{MinCount: 1, MaxCount: providerlimits.TumblrMaxImages, AllowedMIMEs: pictures}, Settings: tumblrSettings()}),
		defaultQueued(Capability{Provider: ProviderTumblr, Profile: models.ContentProfileShortVideo, Label: "Tumblr video post", TextLimit: providerlimits.TumblrTextLimit, Media: MediaConstraint{MinCount: 1, MaxCount: 1, AllowedMIMEs: []string{"video/mp4"}}, Settings: tumblrSettings()}),
		defaultQueued(Capability{Provider: ProviderTwitch, Profile: models.ContentProfileShortText, Label: "Twitch chat message", TextLimit: providerlimits.TwitchTextLimit, Media: text, MediaShapes: []string{MediaShapeText, MediaShapeLink}, Settings: twitchSettings()}),
		defaultQueued(Capability{Provider: ProviderKick, Profile: models.ContentProfileShortText, Label: "Kick chat message", TextLimit: providerlimits.KickTextLimit, Media: text, MediaShapes: []string{MediaShapeText, MediaShapeLink}}),
		defaultQueued(Capability{Provider: ProviderDribbble, Profile: models.ContentProfileImagePost, Label: "Dribbble shot", TextLimit: providerlimits.DribbbleTextLimit, TitleRequired: true, Media: MediaConstraint{MinCount: 1, MaxCount: 1, AllowedMIMEs: []string{"image/jpeg", "image/png", "image/gif"}, AspectRatios: []string{"4:3"}, MinWidth: 400, MinHeight: 300}, Settings: dribbbleSettings()}),
		defaultQueued(Capability{Provider: ProviderWhop, Profile: models.ContentProfileShortText, Label: "Whop forum post", TextLimit: providerlimits.WhopTextLimit, Media: text, MediaShapes: []string{MediaShapeText, MediaShapeLink}, Settings: whopSettings()}),
		defaultQueued(Capability{Provider: ProviderWhop, Profile: models.ContentProfileImagePost, Label: "Whop forum post with pictures", TextLimit: providerlimits.WhopTextLimit, Media: MediaConstraint{MinCount: 1, MaxCount: providerlimits.WhopMaxImages, AllowedMIMEs: pictures}, Settings: whopSettings()}),
	}
}

func tumblrSettings() []SettingDefinition {
	return []SettingDefinition{
		{Key: "blog", Label: "Blog", Type: "select", Control: "remote_picker", OptionsSource: "tumblr_blogs", Help: "Your main blog when empty."},
		{Key: "title", Label: "Title", Type: "text"},
		{Key: "tags", Label: "Tags", Type: "tags"},
		{Key: "status", Label: "Publish as", Type: "select", Default: "published", Options: []string{"published", "queue", "draft", "private"}},
		{Key: "source_url", Label: "Source link", Type: "url"},
	}
}

func twitchSettings() []SettingDefinition {
	return []SettingDefinition{
		{Key: "message_type", Label: "Send as", Type: "select", Default: "message", Options: []string{"message", "announcement"}, Help: "An announcement is highlighted in chat and can't be deleted from PostMovo."},
		{Key: "announcement_color", Label: "Announcement color", Type: "select", Default: "primary", Options: []string{"primary", "blue", "green", "orange", "purple"}},
	}
}

func dribbbleSettings() []SettingDefinition {
	title := articleTitleSetting("Title")
	title.Constraints = SettingConstraint{MaxLength: providerlimits.DribbbleMaxTitle}
	settings := []SettingDefinition{
		title,
		{Key: "tags", Label: "Tags", Type: "tags", Constraints: SettingConstraint{MaxItems: providerlimits.DribbbleMaxTags}},
		{Key: "low_profile", Label: "Low profile", Type: "boolean", Help: "Keeps the shot out of your followers' feeds."},
	}
	// A shot always needs its title, so the field stays while the draft still
	// has no picture, a link or the wrong media.
	for index := range settings {
		settings[index].MediaShapes = []string{MediaShapeText, MediaShapeLink, MediaShapeSingleImage, MediaShapeMultipleImage, MediaShapeVideo, MediaShapeMixedMedia}
	}
	return settings
}

func whopSettings() []SettingDefinition {
	return []SettingDefinition{
		{Key: "forum", Label: "Forum", Type: "select", Control: "remote_picker", OptionsSource: "whop_forums", Required: true},
		{Key: "title", Label: "Title", Type: "text"},
		{Key: "pinned", Label: "Pin to the top", Type: "boolean"},
	}
}
