package platform

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

// X answers a repeated post with HTTP 403, like a missing permission. Only the
// repeated post may ask for other words; the rest still points to the account.
func TestXTellsARepeatedPostFromAMissingPermission(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		repeated   bool
	}{
		{"repeated post", `{"detail":"You are not allowed to create a Tweet with duplicate content.","type":"about:blank","title":"Forbidden","status":403}`, true},
		{"missing permission", `{"detail":"You are not permitted to perform this action.","type":"about:blank","title":"Forbidden","status":403}`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusForbidden)
				_, _ = io.WriteString(w, tc.body)
			}))
			defer server.Close()
			adapter := NewXAdapter("", "", "")
			defer close(adapter.cleanupDone)
			adapter.apiBaseURL = server.URL

			_, err := adapter.Publish(t.Context(), "access|secret", "account", &PublishRequest{Content: "Hello"})
			var refusal *HTTPError
			require.ErrorAs(t, err, &refusal)
			require.Equal(t, http.StatusForbidden, refusal.StatusCode)
			require.Equal(t, tc.repeated, refusal.Code == "x:duplicate_content", refusal.Code)
		})
	}
}
