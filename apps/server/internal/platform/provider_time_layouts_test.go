package platform

import (
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// Mastodon status timestamps include fractional seconds, which time.RFC3339
// rejects. The imported post must keep its publishing time.
func TestNativePostTimeSurvivesProviderLayout(t *testing.T) {
	original := httpClient
	t.Cleanup(func() { httpClient = original })
	httpClient = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		require.Contains(t, r.URL.Path, "/api/v1/accounts/me/statuses")
		return jsonResponse(r, `[{"id":"1","created_at":"2026-10-20T09:00:00.000Z","content":"<p>hello</p>","url":"https://social.example/@me/1","account":{"id":"me"}}]`), nil
	})}
	reader, ok := NewNativePostReader("mastodon", "https://social.example")
	require.True(t, ok)
	page, err := reader.ListNativePosts(t.Context(), "token", NativePostRequest{AccountID: "me", InstanceURL: "https://social.example", PageSize: 10})
	require.NoError(t, err)
	require.Len(t, page.Items, 1, "a fractional status timestamp must not skip the post")
	require.True(t, page.Items[0].PublishedAt.Equal(time.Date(2026, 10, 20, 9, 0, 0, 0, time.UTC)))
}

func TestGoogleOAuthReauthenticationSubtype(t *testing.T) {
	for _, status := range []int{http.StatusBadRequest, http.StatusOK} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			stubGoogleBusinessClient(t, func(req *http.Request) (*http.Response, error) {
				resp := jsonResponse(req, `{"error":"invalid_grant","error_subtype":"invalid_rapt","error_description":"private provider detail"}`)
				resp.StatusCode = status
				return resp, nil
			})
			_, err := exchangeGoogleOAuthToken(t.Context(), map[string]string{"grant_type": "refresh_token"}, "refresh")
			var providerErr *HTTPError
			require.True(t, errors.As(err, &providerErr))
			require.Equal(t, "google:invalid_rapt", providerErr.Code)
			require.Equal(t, http.StatusUnauthorized, providerErr.StatusCode)
			require.NotContains(t, err.Error(), "private provider detail")
		})
	}
}
