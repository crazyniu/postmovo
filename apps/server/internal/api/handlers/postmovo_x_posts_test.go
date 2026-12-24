package handlers

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

// A post whose part for X the plan has no room for is refused before anything
// of it goes out to the other networks.
func TestAPostWaitsUntilXHasRoomForIt(t *testing.T) {
	t.Parallel()
	test, plans := newPostWherePlansAreSold(t)
	startTrial(t, plans)
	test.do(personToken, http.MethodPut, "", map[string]any{"source_text": "The launch video: https://example.com/launch"})
	for _, action := range []string{"/schedule", "/publish-now"} {
		response := test.request(personToken, http.MethodPost, action, map[string]any{"expected_revision": test.post().Revision})
		require.Equal(t, http.StatusPaymentRequired, response.Code, response.Body.String())
		require.Contains(t, response.Body.String(), `"code":"x_links_required"`)
		require.Contains(t, response.Body.String(), "https://example.com/launch")
		require.Empty(t, pendingRunAts(t, test.srv, test.postID))
	}
	_, err := plans.AddXLinks(t.Context(), "organization-1", "txn_1", 1)
	require.NoError(t, err)
	test.do(personToken, http.MethodPost, "/schedule", nil)
	require.Len(t, pendingRunAts(t, test.srv, test.postID), 1)
}
