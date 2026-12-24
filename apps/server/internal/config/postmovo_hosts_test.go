package config

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMCPAndAPIHaveHostsOfTheirOwn(t *testing.T) {
	t.Setenv("OPENPOST_PUBLIC_URL", "https://app.example.test")
	cfg := Load()
	require.Empty(t, cfg.PostmovoMCPURL, "the endpoint stays at the app's /mcp without the setting")
	require.Empty(t, cfg.PostmovoAPIURL, "the API stays at the app's /api/v1 without the setting")

	t.Setenv(PostmovoMCPURLEnv, " https://MCP.example.test/ ")
	t.Setenv(PostmovoAPIURLEnv, " https://API.example.test/ ")
	cfg = Load()
	require.Equal(t, "https://mcp.example.test", cfg.PostmovoMCPURL)
	require.Equal(t, "https://api.example.test", cfg.PostmovoAPIURL)
	require.NoError(t, cfg.validateSecurityRuntime())
	cfg.LinkSharedHost = "go.example.test"

	for env, setting := range map[string]*string{PostmovoMCPURLEnv: &cfg.PostmovoMCPURL, PostmovoAPIURLEnv: &cfg.PostmovoAPIURL} {
		valid := *setting
		for _, invalid := range []string{"own.example.test", "ftp://own.example.test", "https://own.example.test/v1", "https://own.example.test?a=b"} {
			*setting = invalid
			require.EqualError(t, cfg.validateSecurityRuntime(), env+" must be an absolute http(s) origin", invalid)
		}
		for _, taken := range []string{"https://app.example.test", "https://go.example.test"} {
			*setting = taken
			require.EqualError(t, cfg.validateSecurityRuntime(), env+" must name a host that nothing else uses", taken)
		}
		*setting = valid
	}
	cfg.PostmovoAPIURL = cfg.PostmovoMCPURL
	require.EqualError(t, cfg.validateSecurityRuntime(), "POSTMOVO_API_URL must name a host that nothing else uses")
}
