package config

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAdminOnlyFeaturesDefaultToTheBufferScope(t *testing.T) {
	cfg := Load()
	require.Equal(t, []string{
		"studio", "automations", "messages", "grow", "creative_tools",
		"brand_kit", "app_branding", "sso", "audit_log", "public_profiles",
		"organization_settings", "instance_settings",
	}, cfg.AdminOnlyFeatures)
	require.NoError(t, cfg.ValidateManagedSettings())
}

func TestAdminOnlyFeaturesNoneShowsEverything(t *testing.T) {
	t.Setenv(AdminOnlyFeaturesEnv, "none")
	cfg := Load()
	require.Empty(t, cfg.AdminOnlyFeatures)
	require.NoError(t, cfg.ValidateManagedSettings())
	value, err := cfg.ManagedValue(AdminOnlyFeaturesEnv)
	require.NoError(t, err)
	require.Equal(t, "none", value)
}

func TestStockMediaIsAdminOnlyUntilAProviderKeyIsSet(t *testing.T) {
	t.Setenv(AdminOnlyFeaturesEnv, "studio")
	for _, name := range []string{"OPENPOST_PEXELS_API_KEY", "OPENPOST_UNSPLASH_ACCESS_KEY", "OPENPOST_PIXABAY_API_KEY"} {
		t.Setenv(name, "")
	}
	t.Setenv("OPENPOST_LINK_SHARED_HOST", "go.example.com")
	cfg := Load()
	require.Equal(t, []string{"studio", "stock_media"}, cfg.EffectiveAdminOnlyFeatures())
	require.Equal(t, []string{"studio"}, cfg.AdminOnlyFeatures)

	t.Setenv("OPENPOST_PEXELS_API_KEY", "key")
	require.Equal(t, []string{"studio"}, Load().EffectiveAdminOnlyFeatures())
}

func TestLinksAreAdminOnlyUntilALinkHostIsSet(t *testing.T) {
	t.Setenv(AdminOnlyFeaturesEnv, "studio")
	t.Setenv("OPENPOST_PEXELS_API_KEY", "key")
	t.Setenv("OPENPOST_LINK_SHARED_HOST", "")
	t.Setenv("OPENPOST_LINK_CNAME", "")
	require.Equal(t, []string{"studio", "links"}, Load().EffectiveAdminOnlyFeatures())

	t.Setenv("OPENPOST_LINK_CNAME", "links.example.com")
	require.Equal(t, []string{"studio"}, Load().EffectiveAdminOnlyFeatures())
}

func TestAdminOnlyFeaturesReadAList(t *testing.T) {
	t.Setenv(AdminOnlyFeaturesEnv, "studio, links")
	require.Equal(t, []string{"studio", "links"}, Load().AdminOnlyFeatures)
}

func TestAdminOnlyFeaturesDropAreasThatNoLongerExist(t *testing.T) {
	t.Setenv(AdminOnlyFeaturesEnv, "studio, themes, links")
	cfg := Load()
	require.Equal(t, []string{"studio", "links"}, cfg.AdminOnlyFeatures)
	require.NoError(t, cfg.ValidateManagedSettings())
}

func TestAdminOnlyFeaturesRejectUnknownFeatures(t *testing.T) {
	t.Setenv(AdminOnlyFeaturesEnv, "studio,calendar")
	err := Load().ValidateManagedSettings()
	require.ErrorContains(t, err, "unknown features: calendar")
}

func TestAdminOnlyFeaturesAreAnAdminManagedSetting(t *testing.T) {
	definition, ok := ManagedSettingDefinitionFor(AdminOnlyFeaturesEnv)
	require.True(t, ok)
	require.Equal(t, ManagedSettingList, definition.Kind)

	cfg := Load()
	require.NoError(t, cfg.ApplyManagedValue(AdminOnlyFeaturesEnv, "grow, sso"))
	require.Equal(t, []string{"grow", "sso"}, cfg.AdminOnlyFeatures)
	value, err := cfg.ManagedValue(AdminOnlyFeaturesEnv)
	require.NoError(t, err)
	require.Equal(t, "grow, sso", value)
}
