package handlers

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/capabilities"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/postmovoplans"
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

// Somebody who cannot buy posts with a link reads it while writing, before
// Publish is pressed for every network.
func TestALinkForXIsRefusedWhileWriting(t *testing.T) {
	t.Parallel()
	test, plans := newPostWherePlansAreSold(t)
	_, err := test.srv.db.NewInsert().Model(&models.OrganizationPlan{
		OrganizationID: "organization-1", Plan: string(postmovoplans.Free),
		TrialStartedAt: time.Now(), TrialEndsAt: time.Now().AddDate(0, 0, 14), UpdatedAt: time.Now(),
	}).Exec(t.Context())
	require.NoError(t, err)
	handler := &CapabilityResolverHandler{entitlement: plans}
	write := func(network, text string) capabilities.ResolvedCapability {
		resolved := capabilities.ResolvedCapability{Compatible: true}
		handler.refuseXLink(t.Context(), models.SocialAccount{WorkspaceID: "ws-1", Platform: network},
			[]capabilities.ResolveSegment{{ID: "first", Body: "Good morning"}, {ID: "second", Body: text}}, nil, &resolved)
		return resolved
	}
	refused := write(capabilities.ProviderX, "Come by: https://example.com")
	require.False(t, refused.Compatible)
	require.Len(t, refused.Issues, 1)
	require.Equal(t, "second", refused.Issues[0].SegmentID)
	require.Contains(t, refused.Issues[0].Message, "Take the link out")
	require.True(t, write(capabilities.ProviderX, "Come by").Compatible)
	require.True(t, write(capabilities.ProviderBluesky, "Come by: https://example.com").Compatible)
}
