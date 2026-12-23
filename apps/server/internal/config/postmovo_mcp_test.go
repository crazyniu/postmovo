package config

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMCPURLIsAnOriginOfItsOwn(t *testing.T) {
	t.Setenv("OPENPOST_PUBLIC_URL", "https://app.example.test")
	require.Empty(t, Load().PostmovoMCPURL, "the endpoint stays at the app's /mcp without the setting")

	t.Setenv(PostmovoMCPURLEnv, " https://MCP.example.test/ ")
	cfg := Load()
	require.Equal(t, "https://mcp.example.test", cfg.PostmovoMCPURL)
	require.NoError(t, cfg.validateSecurityRuntime())

	for _, invalid := range []string{"mcp.example.test", "ftp://mcp.example.test", "https://mcp.example.test/mcp", "https://mcp.example.test?a=b"} {
		cfg.PostmovoMCPURL = invalid
		require.EqualError(t, cfg.validateSecurityRuntime(), "POSTMOVO_MCP_URL must be an absolute http(s) origin", invalid)
	}
	cfg.LinkSharedHost = "go.example.test"
	for _, taken := range []string{"https://app.example.test", "https://go.example.test"} {
		cfg.PostmovoMCPURL = taken
		require.EqualError(t, cfg.validateSecurityRuntime(), "POSTMOVO_MCP_URL must name a host that nothing else uses", taken)
	}
}
