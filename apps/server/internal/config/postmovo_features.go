package config

import (
	"fmt"
	"slices"
	"strings"
)

// PostMovo keeps every OpenPost feature in the code but sells a Buffer-sized
// product. Features outside that scope appear for nobody in the app, and only
// the instance admin can call their API, which the separate admin console uses.
// They can be released later by editing one setting instead of restoring code.

// AdminOnlyFeaturesEnv names the managed setting that lists the features the
// app does not offer. Set it to "none" to show every feature; an empty
// value means unset, which keeps the default list.
const AdminOnlyFeaturesEnv = "OPENPOST_ADMIN_ONLY_FEATURES"

const adminOnlyFeaturesNone = "none"

// AdminOnlyFeature identifies one customer-facing feature area that can be
// limited to the instance admin.
type AdminOnlyFeature struct {
	ID    string
	Label string
}

// AdminOnlyFeatureCatalog lists every feature area the setting accepts.
var AdminOnlyFeatureCatalog = []AdminOnlyFeature{
	{ID: "studio", Label: "Studio: image and video editors, quick cut, recorder, templates, prompts and voice profiles"},
	{ID: "automations", Label: "Automations: workflows and automatic reposts"},
	{ID: "messages", Label: "Direct messages in the inbox"},
	{ID: "grow", Label: "Grow: engagement automation"},
	{ID: "links", Label: "Tracked links"},
	{ID: "media_library", Label: "Media library page"},
	{ID: "creative_tools", Label: "Composer creative tools: memes, screenshot templates, camera and AI images"},
	{ID: "stock_media", Label: "Free stock photos and videos in the media picker"},
	{ID: "brand_kit", Label: "Workspace brand kit"},
	{ID: "app_branding", Label: "Organization app branding"},
	{ID: "sso", Label: "Organization single sign-on"},
	{ID: "audit_log", Label: "Organization audit log"},
	{ID: "public_profiles", Label: "Public profiles"},
	{ID: "social_sets", Label: "Channel groups: Settings › Channel groups and the composer's groups menu"},
	{ID: "extra_networks", Label: "Networks beyond Buffer's, Discord and Telegram, such as Slack, Pixelfed, PeerTube, Lemmy and PieFed"},
	{ID: "organization_settings", Label: "Settings Buffer does not offer: the workspace posting schedule (channels keep their own), organization People and Ownership, AI labels for new comments"},
	{ID: "instance_settings", Label: "Settings › Instance: overview, configuration, AI prompts, users and the instance audit log, which the admin console shows"},
}

// DefaultAdminOnlyFeatures is the PostMovo product scope: everything Buffer
// does not offer, less what customers of Buffer and its peers expect anyway
// (the media library, short links and channel groups, released 2026-12-20, and
// the networks beyond Buffer's, released 2026-12-23).
var DefaultAdminOnlyFeatures = []string{
	"studio",
	"automations",
	"messages",
	"grow",
	"creative_tools",
	"brand_kit",
	"app_branding",
	"sso",
	"audit_log",
	"public_profiles",
	"organization_settings",
	"instance_settings",
}

// retiredAdminOnlyFeatures were areas once and no longer exist. A saved list
// that still names one stays valid; the name is dropped.
var retiredAdminOnlyFeatures = []string{"themes"}

func loadAdminOnlyFeatures() []string {
	if !isEnvSet(AdminOnlyFeaturesEnv) {
		return slices.Clone(DefaultAdminOnlyFeatures)
	}
	return parseAdminOnlyFeatures(getEnvDefault(AdminOnlyFeaturesEnv, ""))
}

// stockMediaFeature is the media picker's stock photo and video source.
const stockMediaFeature = "stock_media"

// linksFeature is the tracked links page and the link tracking controls.
const linksFeature = "links"

// EffectiveAdminOnlyFeatures is the admin-only list plus what this instance
// cannot serve. Stock media needs a provider key; without one its source in
// the media picker only shows an error, so customers do not get it. Tracked
// links need a host to serve them from: a shared one, or the CNAME target
// customers point their own domain at.
func (c *Config) EffectiveAdminOnlyFeatures() []string {
	features := slices.Clone(c.AdminOnlyFeatures)
	configured := c.PexelsAPIKey != "" || c.UnsplashAccessKey != "" || c.PixabayAPIKey != ""
	if !configured && !slices.Contains(features, stockMediaFeature) {
		features = append(features, stockMediaFeature)
	}
	if c.LinkSharedHost == "" && c.LinkCNAME == "" && !slices.Contains(features, linksFeature) {
		features = append(features, linksFeature)
	}
	return features
}

func parseAdminOnlyFeatures(raw string) []string {
	features := parseStringList(raw)
	if len(features) == 1 && strings.EqualFold(features[0], adminOnlyFeaturesNone) {
		return []string{}
	}
	return slices.DeleteFunc(features, func(feature string) bool {
		return slices.Contains(retiredAdminOnlyFeatures, feature)
	})
}

func adminOnlyFeaturesBinding() managedSettingBinding {
	return managedSettingBinding{
		get: func(c *Config) string {
			if len(c.AdminOnlyFeatures) == 0 {
				return adminOnlyFeaturesNone
			}
			return strings.Join(c.AdminOnlyFeatures, ", ")
		},
		set: func(c *Config, value string) { c.AdminOnlyFeatures = parseAdminOnlyFeatures(value) },
	}
}

func validateAdminOnlyFeatures(features []string) error {
	unknown := make([]string, 0)
	for _, feature := range features {
		if !slices.ContainsFunc(AdminOnlyFeatureCatalog, func(f AdminOnlyFeature) bool { return f.ID == feature }) {
			unknown = append(unknown, feature)
		}
	}
	if len(unknown) > 0 {
		return fmt.Errorf("%s contains unknown features: %s", AdminOnlyFeaturesEnv, strings.Join(unknown, ", "))
	}
	return nil
}

func adminOnlyFeaturesDescription() string {
	ids := make([]string, 0, len(AdminOnlyFeatureCatalog))
	for _, feature := range AdminOnlyFeatureCatalog {
		ids = append(ids, feature.ID)
	}
	return "Features the app does not offer. Nobody sees their navigation or their pages, and only the instance admin can use their API. Enter none to show every feature. Accepted: " + strings.Join(ids, ", ") + "."
}
