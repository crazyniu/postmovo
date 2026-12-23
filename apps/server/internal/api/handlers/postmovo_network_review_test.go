package handlers

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/config"
)

// A network that still reviews PostMovo's app stays closed to customers and
// open to the workspaces the operator named.
func TestNetworksInReviewOpenOnlyForNamedWorkspaces(t *testing.T) {
	t.Parallel()
	handler := NewOAuthHandler(newOAuthWorkspaceDB(t), nil, nil, testAuthenticator{}, false, "")
	start := func(network string) error {
		return handler.ensureCanStartAccountConnection(t.Context(), "ws-1", "user-1", network)
	}
	listed := func(workspaceID string) map[string]string {
		statuses := map[string]string{}
		for _, info := range handler.closeNetworksInReview([]ProviderInfo{
			{Platform: "instagram", Status: providerStatusAvailable, Configured: true, ConfiguredConnectionModes: []string{"oauth"}},
			{Platform: "bluesky", Status: providerStatusAvailable, Configured: true},
		}, workspaceID) {
			statuses[info.Platform] = info.Status
			require.Equal(t, info.Status == providerStatusAvailable, info.Configured)
		}
		return statuses
	}
	require.NoError(t, start("instagram"), "nothing is closed by default")

	handler.SetNetworkReview(config.PostmovoNetworkReview{Networks: []string{"instagram"}, Workspaces: []string{"reviewer"}})
	require.ErrorContains(t, start("instagram"), "Instagram is not open for new connections yet.")
	require.NoError(t, start("bluesky"))
	require.Equal(t, map[string]string{"instagram": providerStatusPlanned, "bluesky": providerStatusAvailable}, listed("ws-1"))
	require.Equal(t, map[string]string{"instagram": providerStatusAvailable, "bluesky": providerStatusAvailable}, listed("reviewer"))

	handler.SetNetworkReview(config.PostmovoNetworkReview{Networks: []string{"instagram"}, Workspaces: []string{"ws-1"}})
	require.NoError(t, start("instagram"))
}
