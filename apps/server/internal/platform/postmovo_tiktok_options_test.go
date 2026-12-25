package platform

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTikTokListsTheAudiencesOfTheAccount(t *testing.T) {
	original := httpClient
	t.Cleanup(func() { httpClient = original })
	httpClient = &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		require.Equal(t, "https://open.tiktokapis.com/v2/post/publish/creator_info/query/", req.URL.String())
		require.Equal(t, "Bearer token", req.Header.Get("Authorization"))
		return jsonResponse(req, `{"data":{"privacy_level_options":["PUBLIC_TO_EVERYONE","SELF_ONLY"]},"error":{"code":"ok"}}`), nil
	})}
	var adapter DestinationOptionsProvider = &TikTokAdapter{}
	groups, err := adapter.ListDestinationOptions(t.Context(), "token", DestinationOptionsInput{})
	require.NoError(t, err)
	var audiences []string
	for _, option := range groups["tiktok_privacy_levels"] {
		audiences = append(audiences, option.Value)
	}
	require.Equal(t, []string{"PUBLIC_TO_EVERYONE", "SELF_ONLY"}, audiences)
}
