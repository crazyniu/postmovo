package platform

import (
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTikTokNamesAPostOnlyOnceItIsPublic(t *testing.T) {
	originalClient := httpClient
	defer func() { httpClient = originalClient }()
	const submission = "v_pub_url~v2-1.7511111111111111111"
	for _, test := range []struct {
		name, id, answer, want string
		status, calls          int
		notPublic              bool
	}{
		{name: "public video", id: "7522222222222222222", want: "7522222222222222222"},
		{name: "became public", id: submission, status: http.StatusOK, calls: 1, want: "7522222222222222222",
			answer: `{"data":{"status":"PUBLISH_COMPLETE","publicaly_available_post_id":[7522222222222222222]},"error":{"code":"ok"}}`}, //nolint:misspell
		{name: "only me", id: submission, status: http.StatusOK, calls: 1, notPublic: true,
			answer: `{"data":{"status":"PUBLISH_COMPLETE","publicly_available_post_id":[]},"error":{"code":"ok"}}`},
		{name: "forgotten submission", id: submission, status: http.StatusBadRequest, calls: 1, notPublic: true,
			answer: `{"data":{},"error":{"code":"invalid_publish_id","message":"gone"}}`},
	} {
		t.Run(test.name, func(t *testing.T) {
			calls := 0
			httpClient = &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				calls++
				require.Equal(t, "https://open.tiktokapis.com/v2/post/publish/status/fetch/", req.URL.String())
				body, err := io.ReadAll(req.Body)
				require.NoError(t, err)
				require.JSONEq(t, `{"publish_id":"`+submission+`"}`, string(body))
				return jsonResponseWithStatus(req, test.status, test.answer), nil
			})}
			id, err := NewTikTokAdapter("key", "secret", "https://app.example/callback").ResolvePublicID(t.Context(), "access", test.id)
			require.Equal(t, test.want, id)
			require.Equal(t, test.calls, calls)
			if !test.notPublic {
				require.NoError(t, err)
				return
			}
			var reason *AnalyticsError
			require.ErrorAs(t, err, &reason)
			require.Equal(t, AnalyticsCodeNotPublic, reason.Code)
		})
	}
}

func TestTikTokBeingBusyIsNoReasonToCallAPostPrivate(t *testing.T) {
	originalClient := httpClient
	defer func() { httpClient = originalClient }()
	httpClient = &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		return jsonResponseWithStatus(req, http.StatusTooManyRequests, `{"error":{"code":"rate_limit_exceeded"}}`), nil
	})}
	_, err := NewTikTokAdapter("key", "secret", "https://app.example/callback").ResolvePublicID(t.Context(), "access", "v_pub_url~v2-1.75")
	var busy *HTTPError
	require.ErrorAs(t, err, &busy)
	require.Equal(t, http.StatusTooManyRequests, busy.StatusCode)
}
