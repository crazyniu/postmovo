package oauthredirect

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParseAcceptsWebsitesAndAppsOnTheComputer(t *testing.T) {
	t.Parallel()
	for raw, onComputer := range map[string]bool{
		"https://claude.ai/api/mcp/auth_callback":          false,
		"https://localhost/callback":                       true,
		"http://localhost:7777/oauth/callback":             true,
		"http://127.0.0.1:19876/mcp/oauth/callback":        true,
		"http://[::1]:8080/callback":                       true,
		"cursor://anysphere.cursor-mcp/oauth/callback":     true,
		"vscode://saoudrizwan.claude-dev/mcp-auth/cb/ab12": true,
		"warp://mcp/oauth2callback":                        true,
		"https://www.cursor.com/agents/mcp/oauth/callback": false,
	} {
		parsed, ok := Parse(" " + raw + " ")
		require.True(t, ok, raw)
		require.Equal(t, onComputer, OnComputer(parsed), raw)
	}
	for _, raw := range []string{
		"", "nope", "/callback", "https:///callback",
		"http://example.com/callback", "http://localhost.example.com/callback", "http://10.0.0.8/callback",
		"javascript:alert(1)", "javascript://localhost/%0aalert(1)", "data:text/html,x", "vscode-other://ext/callback", "file:///etc/passwd", "ftp://localhost/x",
		"https://user:secret@example.com/callback", "https://example.com/callback#token",
	} {
		_, ok := Parse(raw)
		require.False(t, ok, raw)
	}
}

func TestRegisteredMatchesLoopbackOnAnyPort(t *testing.T) {
	t.Parallel()
	registered := []string{"http://localhost/callback", "http://127.0.0.1:3000/callback?from=app", "https://example.com:8443/callback", "cursor://anysphere.cursor-mcp/oauth/callback"}
	for _, requested := range []string{
		"http://localhost/callback", "http://localhost:53682/callback", "http://LOCALHOST:53682/callback",
		"http://127.0.0.1:53682/callback?from=app", "https://example.com:8443/callback", "cursor://anysphere.cursor-mcp/oauth/callback",
	} {
		require.True(t, Registered(registered, requested), requested)
	}
	for _, requested := range []string{
		"http://localhost:53682/other", "http://localhost:53682/callback?from=app", "http://127.0.0.1:53682/callback",
		"https://localhost:53682/callback", "https://example.com:9443/callback", "https://example.com/callback",
		"http://[::1]:53682/callback", "cursor://anysphere.other/oauth/callback",
	} {
		require.False(t, Registered(registered, requested), requested)
	}
}
