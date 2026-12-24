package platform

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestLemmyLimitWaitsInsteadOfRefusing(t *testing.T) {
	fake := newFakeLemmy(t)
	defer fake.Close()
	answer := `{"error":"rate_limit_error"}`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost && r.URL.Path == "/api/v3/post" {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(answer))
			return
		}
		fake.Config.Handler.ServeHTTP(w, r)
	}))
	defer server.Close()
	publish := func() *HTTPError {
		_, err := NewLemmyAdapter(server.URL).Publish(t.Context(), "lemmy-jwt", "5", &PublishRequest{
			Content:  "Body",
			Settings: map[string]any{CommunitySettingCommunity: "!selfhosted@remote.example", CommunitySettingTitle: "Title"},
		})
		var failure *HTTPError
		require.ErrorAs(t, err, &failure)
		return failure
	}

	limited := publish()
	require.Equal(t, http.StatusTooManyRequests, limited.StatusCode)
	require.Equal(t, 3*time.Minute, limited.RetryAfter)

	answer = `{"error":"invalid_post_title"}`
	refused := publish()
	require.Equal(t, http.StatusBadRequest, refused.StatusCode)
	require.Zero(t, refused.RetryAfter)
}
