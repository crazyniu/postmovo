package platform

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

// The answer is the one in Meta's Instagram insights reference, shortened.
func TestInstagramAndThreadsAudience(t *testing.T) {
	calls := stubDeleteTransport(t, func(req *http.Request) (int, string) {
		switch by := req.URL.Query().Get("breakdown"); by {
		case "gender":
			return http.StatusOK, `{"data":[{"name":"follower_demographics","period":"lifetime","total_value":{"breakdowns":[{"dimension_keys":["gender"],"results":[
				{"dimension_values":["F"],"value":100},{"dimension_values":["M"],"value":200}]}]}}]}`
		case "country":
			return http.StatusOK, `{"data":[{"name":"follower_demographics","total_value":{"breakdowns":[{"dimension_keys":["country"]}]}}]}`
		case "city":
			// Code 3006 in the error table of Meta's insights reference.
			return http.StatusBadRequest, `{"error":{"message":"Not enough users","type":"OAuthException","code":3006}}`
		default:
			return http.StatusBadRequest, `{"error":{"message":"(#100) Not enough followers","type":"OAuthException","code":100}}`
		}
	})
	want := Audience{Breakdowns: []AudienceBreakdown{{By: "gender", Shares: []AudienceShare{
		{Value: "male", Followers: 200, Percent: 66.7}, {Value: "female", Followers: 100, Percent: 33.3},
	}}}}
	input := func(scope string) AccountAnalyticsRequest {
		return AccountAnalyticsRequest{AccountID: "42", GrantedScopes: []string{scope}}
	}
	instagram := NewInstagramAdapter("", "", "")

	got, err := instagram.FetchAudience(t.Context(), "token", input("instagram_manage_insights"))
	require.NoError(t, err)
	require.Equal(t, want, got)
	require.Len(t, *calls, 4, "Meta takes one breakdown per request")
	require.Contains(t, (*calls)[0].query, "metric_type=total_value")
	got, err = NewThreadsAdapter("", "", "").FetchAudience(t.Context(), "token", input("threads_manage_insights"))
	require.NoError(t, err)
	require.Equal(t, want, got)
	require.Equal(t, "graph.threads.net/v1.0/42/threads_insights", (*calls)[4].path)

	_, err = instagram.FetchAudience(t.Context(), "token", input("instagram_basic"))
	var analytics *AnalyticsError
	require.ErrorAs(t, err, &analytics)
	require.Equal(t, AnalyticsStatusPermissionRequired, analytics.Status)
	require.Len(t, *calls, 8)
}

func TestAudienceIsNotEmptyWhenTheSignInFailed(t *testing.T) {
	stubDeleteTransport(t, func(*http.Request) (int, string) {
		return http.StatusBadRequest, `{"error":{"message":"Error validating access token","type":"OAuthException","code":190}}`
	})
	_, err := NewThreadsAdapter("", "", "").FetchAudience(t.Context(), "token", AccountAnalyticsRequest{AccountID: "42", GrantedScopes: []string{"threads_manage_insights"}})
	require.Error(t, err)
}
