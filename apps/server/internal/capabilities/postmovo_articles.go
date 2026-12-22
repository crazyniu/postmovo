package capabilities

import "github.com/openpost/backend/internal/providerlimits"

// PostMovo fork: settings of the networks that publish articles or emails
// instead of short posts.

func articleTitleSetting(label string) SettingDefinition {
	return SettingDefinition{Key: "title", Label: label, Type: "text", Required: true}
}

func wordpressSettings() []SettingDefinition {
	return []SettingDefinition{
		articleTitleSetting("Title"),
		{Key: "status", Label: "Publish as", Type: "select", Default: "publish", Options: []string{"publish", "draft", "pending", "private"}},
		{Key: "category", Label: "Category", Type: "select", Control: "remote_picker", OptionsSource: "wordpress_categories"},
		{Key: "tags", Label: "Tags", Type: "tags"},
		{Key: "excerpt", Label: "Excerpt", Type: "textarea"},
		{Key: "slug", Label: "Slug", Type: "text"},
		{Key: "featured_image", Label: "Use the first picture as the featured image", Type: "boolean", Default: true, MediaShapes: []string{MediaShapeSingleImage, MediaShapeMultipleImage}},
	}
}

func devtoSettings() []SettingDefinition {
	return []SettingDefinition{
		articleTitleSetting("Title"),
		{Key: "status", Label: "Publish as", Type: "select", Default: "publish", Options: []string{"publish", "draft"}},
		{Key: "tags", Label: "Tags", Type: "tags", Constraints: SettingConstraint{MaxItems: providerlimits.DevToMaxTags}},
		{Key: "description", Label: "Description", Type: "text"},
		{Key: "cover_url", Label: "Cover image link", Type: "url"},
		{Key: "canonical_url", Label: "Canonical link", Type: "url", Help: "The original address, if the article appeared elsewhere first."},
		{Key: "series", Label: "Series", Type: "text"},
	}
}

func hashnodeSettings() []SettingDefinition {
	return []SettingDefinition{
		{Key: "publication", Label: "Blog", Type: "select", Control: "remote_picker", OptionsSource: "hashnode_publications", Required: true},
		articleTitleSetting("Title"),
		{Key: "tags", Label: "Tags", Type: "tags", Constraints: SettingConstraint{MaxItems: providerlimits.HashnodeMaxTags}},
		{Key: "canonical_url", Label: "Canonical link", Type: "url", Help: "The original address, if the article appeared elsewhere first."},
	}
}

func listmonkSettings() []SettingDefinition {
	return []SettingDefinition{
		{Key: "list", Label: "List", Type: "select", Control: "remote_picker", OptionsSource: "listmonk_lists", Required: true, Help: "Everyone on this list receives the email."},
		articleTitleSetting("Subject"),
		{Key: "template", Label: "Template", Type: "select", Control: "remote_picker", OptionsSource: "listmonk_templates"},
	}
}
