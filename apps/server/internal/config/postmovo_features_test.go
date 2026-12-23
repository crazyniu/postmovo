package config

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestUnavailableFeaturesFollowTheConfiguration(t *testing.T) {
	t.Parallel()
	require.Equal(t, []string{"links", "link_domains", "stock_media"}, (&Config{}).UnavailableFeatures())
	require.Equal(t, []string{"link_domains"}, (&Config{LinkSharedHost: "go.example.com", PexelsAPIKey: "key"}).UnavailableFeatures())
	require.Empty(t, (&Config{LinkCNAME: "links.example.com", PixabayAPIKey: "key"}).UnavailableFeatures())
}
