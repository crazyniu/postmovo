package mcpoauth

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRegisteredClientReturnsOnlyWhereItRegistered(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	service := NewService(nil, nil, "client-key")
	clientID, err := service.RegisterClient(" Cursor ", []string{"cursor://anysphere.cursor-mcp/oauth/callback", "https://www.cursor.com/agents/mcp/oauth/callback", "http://localhost:8787/callback"})
	require.NoError(t, err)

	for redirectURI, local := range map[string]bool{
		"cursor://anysphere.cursor-mcp/oauth/callback":     true,
		"https://www.cursor.com/agents/mcp/oauth/callback": false,
		"http://localhost:50123/callback":                  true,
	} {
		preview, err := service.PreviewClient(ctx, clientID, redirectURI, "mcp:full")
		require.NoError(t, err, redirectURI)
		require.Equal(t, "Cursor", preview.Name)
		require.Equal(t, local, preview.Local, redirectURI)
	}
	for _, redirectURI := range []string{"https://www.cursor.com/other", "https://evil.example/callback", "http://127.0.0.1:8787/callback"} {
		_, err := service.PreviewClient(ctx, clientID, redirectURI, "mcp:full")
		require.ErrorIs(t, err, ErrInvalidClient, redirectURI)
	}
}

func TestRegisteredClientIDCannotBeWrittenByHand(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	service := NewService(nil, nil, "client-key")
	clientID, err := service.RegisterClient("Tool", []string{"https://tool.example/callback"})
	require.NoError(t, err)
	foreign, err := NewService(nil, nil, "another-key").RegisterClient("Tool", []string{"https://tool.example/callback"})
	require.NoError(t, err)
	unsigned, signature, _ := strings.Cut(clientID, ".")
	for _, forged := range []string{foreign, unsigned, unsigned + ".", unsigned + "A." + signature, clientID + "x", registeredClientPrefix, registeredClientPrefix + "."} {
		_, err := service.PreviewClient(ctx, forged, "https://tool.example/callback", "mcp:full")
		require.ErrorIs(t, err, ErrInvalidClient, forged)
	}
}

func TestRegisteredClientNeedsShortNamesAndRealAddresses(t *testing.T) {
	t.Parallel()
	service := NewService(nil, nil, "client-key")
	for name, redirectURIs := range map[string][]string{
		"no address":             nil,
		"address on the network": {"http://10.0.0.8/callback"},
		"one bad address":        {"https://tool.example/callback", "javascript:alert(1)"},
		"too long for a link":    {"https://tool.example/" + strings.Repeat("x", maxRegisteredClientBytes)},
		strings.Repeat("n", 121): {"https://tool.example/callback"},
	} {
		_, err := service.RegisterClient(name, redirectURIs)
		require.ErrorIs(t, err, ErrInvalidClient, name)
	}

	// A tool without a name is named by where it returns to.
	clientID, err := service.RegisterClient("", []string{"https://tool.example/callback"})
	require.NoError(t, err)
	preview, err := service.PreviewClient(context.Background(), clientID, "https://tool.example/callback", "mcp:full")
	require.NoError(t, err)
	require.Equal(t, "tool.example", preview.Name)
}
