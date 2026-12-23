package platform

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

// While TikTok audits the app, Direct Post works only in the workspaces the
// operator named. Everyone else gets inbox upload, without a provider call.
func TestTikTokDirectPostInReviewOpensOnlyForNamedWorkspaces(t *testing.T) {
	adapter := tiktokRegistryAdapter(t, RegistryOptions{TikTokDirectPostInReview: true, TikTokReviewWorkspaces: []string{"ws-review"}})
	direct := map[string]any{"content_posting_method": "DIRECT_POST"}
	resolve := func(workspaceID string, settings map[string]any) AccountCapabilityResult {
		result, err := adapter.ResolveAccountPublishingCapabilities(t.Context(), "access", AccountCapabilityInput{WorkspaceID: workspaceID, Settings: settings})
		require.NoError(t, err)
		return result
	}

	t.Run("a customer sends to the inbox", func(t *testing.T) {
		failOnTikTokProviderIO(t)
		refused := resolve("ws-customer", direct)
		require.Equal(t, tiktokDirectPostInReviewReason, refused.UnavailableReason)
		require.Equal(t, map[string][]string{"content_posting_method": {"UPLOAD"}}, refused.SettingOptions)
		require.Empty(t, resolve("ws-customer", map[string]any{"content_posting_method": "UPLOAD"}).UnavailableReason)
	})

	t.Run("a review workspace posts directly", func(t *testing.T) {
		originalClient := httpClient
		t.Cleanup(func() { httpClient = originalClient })
		httpClient = &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			return jsonResponse(req, `{"data":{"creator_nickname":"Creator","privacy_level_options":["SELF_ONLY"],"duet_disabled":true},"error":{"code":"ok"}}`), nil
		})}
		open := resolve("ws-review", direct)
		require.Empty(t, open.UnavailableReason)
		require.Equal(t, map[string][]string{"content_posting_method": {"DIRECT_POST", "UPLOAD"}}, open.SettingOptions)
		require.False(t, open.AvailableFeatures["duet"])
		require.Equal(t, tiktokInteractionOffReason, open.FeatureUnavailableReasons["duet"])
	})

	customer := adapter.AccountCapabilityKeyInput(AccountCapabilityInput{WorkspaceID: "ws-customer", Settings: direct})
	require.NotEqual(t, customer, adapter.AccountCapabilityKeyInput(AccountCapabilityInput{WorkspaceID: "ws-review", Settings: direct}))
}
