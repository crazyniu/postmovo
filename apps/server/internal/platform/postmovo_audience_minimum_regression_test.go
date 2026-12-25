package platform

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

// Graph API's IG user insights documents code 3006 ("Not enough users").
// A private or small audience is not a failed sign-in or network outage.
func TestAudienceNotEnoughUsersIsNotANetworkFailure(t *testing.T) {
	for _, tc := range []struct {
		name    string
		partial bool
	}{
		{"no demographic data", false},
		{"one available breakdown survives", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := stubDeleteTransport(t, func(req *http.Request) (int, string) {
				if tc.partial && req.URL.Query().Get("breakdown") == "gender" {
					return http.StatusOK, `{"data":[{"name":"follower_demographics","total_value":{"breakdowns":[{"dimension_keys":["gender"],"results":[{"dimension_values":["F"],"value":120}]}]}}]}`
				}
				return http.StatusBadRequest, `{"error":{"message":"Not enough users","type":"OAuthException","code":3006}}`
			})
			got, err := NewInstagramAdapter("", "", "").FetchAudience(t.Context(), "token", AccountAnalyticsRequest{AccountID: "42", GrantedScopes: []string{"instagram_manage_insights"}})
			require.NoError(t, err)
			require.Len(t, *calls, 4)
			if tc.partial {
				require.Equal(t, Audience{Breakdowns: []AudienceBreakdown{{By: "gender", Shares: []AudienceShare{{Value: "female", Followers: 120, Percent: 100}}}}}, got)
			} else {
				require.Equal(t, Audience{Breakdowns: []AudienceBreakdown{}}, got)
			}
		})
	}
}
