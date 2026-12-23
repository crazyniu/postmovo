package config

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAdminOnlyFeaturesDefaultToTheBufferScope(t *testing.T) {
	cfg := Load()
	require.Equal(t, []string{
		"automations", "messages", "grow", "creative_tools",
		"brand_kit", "app_branding", "sso", "audit_log",
		"organization_settings",
	}, cfg.AdminOnlyFeatures)
	require.NoError(t, cfg.ValidateManagedSettings())
}

func TestAdminOnlyFeaturesNoneShowsEverything(t *testing.T) {
	t.Setenv(AdminOnlyFeaturesEnv, "none")
	cfg := Load()
	require.Empty(t, cfg.AdminOnlyFeatures)
	require.NoError(t, cfg.ValidateManagedSettings())
}

func TestStockMediaIsAdminOnlyUntilAProviderKeyIsSet(t *testing.T) {
	t.Setenv(AdminOnlyFeaturesEnv, "media_library")
	for _, name := range []string{"OPENPOST_PEXELS_API_KEY", "OPENPOST_UNSPLASH_ACCESS_KEY", "OPENPOST_PIXABAY_API_KEY"} {
		t.Setenv(name, "")
	}
	t.Setenv("OPENPOST_LINK_SHARED_HOST", "go.example.com")
	cfg := Load()
	require.Equal(t, []string{"media_library", "stock_media"}, cfg.EffectiveAdminOnlyFeatures())
	require.Equal(t, []string{"media_library"}, cfg.AdminOnlyFeatures)

	t.Setenv("OPENPOST_PEXELS_API_KEY", "key")
	require.Equal(t, []string{"media_library"}, Load().EffectiveAdminOnlyFeatures())
}

func TestLinksAreAdminOnlyUntilALinkHostIsSet(t *testing.T) {
	t.Setenv(AdminOnlyFeaturesEnv, "media_library")
	t.Setenv("OPENPOST_PEXELS_API_KEY", "key")
	t.Setenv("OPENPOST_LINK_SHARED_HOST", "")
	t.Setenv("OPENPOST_LINK_CNAME", "")
	require.Equal(t, []string{"media_library", "links"}, Load().EffectiveAdminOnlyFeatures())

	t.Setenv("OPENPOST_LINK_CNAME", "links.example.com")
	require.Equal(t, []string{"media_library"}, Load().EffectiveAdminOnlyFeatures())
}

func TestAdminOnlyFeaturesReadAList(t *testing.T) {
	t.Setenv(AdminOnlyFeaturesEnv, "media_library, links")
	require.Equal(t, []string{"media_library", "links"}, Load().AdminOnlyFeatures)
}

func TestAdminOnlyFeaturesDropAreasThatNoLongerExist(t *testing.T) {
	t.Setenv(AdminOnlyFeaturesEnv, "media_library, themes, studio, public_profiles, instance_settings, links")
	cfg := Load()
	require.Equal(t, []string{"media_library", "links"}, cfg.AdminOnlyFeatures)
	require.NoError(t, cfg.ValidateManagedSettings())
}

func TestAdminOnlyFeaturesRejectUnknownFeatures(t *testing.T) {
	t.Setenv(AdminOnlyFeaturesEnv, "media_library,calendar")
	err := Load().ValidateManagedSettings()
	require.ErrorContains(t, err, "unknown features: calendar")
}
