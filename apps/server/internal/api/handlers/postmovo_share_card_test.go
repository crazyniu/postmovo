package handlers

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestShareCardRendersForAnyNetworkAndChecksAccess(t *testing.T) {
	srv := newMCPTestServer(t)
	h := srv.handler.publicationHandler()
	// The fixture channel is not one the publishing text cards support.
	var platform string
	require.NoError(t, srv.db.NewRaw("SELECT platform FROM social_accounts WHERE id = 'account-1'").Scan(t.Context(), &platform))
	require.NotEqual(t, "instagram", platform)

	input := &ShareCardInput{}
	input.Body.SocialAccountID = "account-1"
	input.Body.Text = "My numbers, last 30 days\n\n12 posts"
	out, err := h.shareCardForUser(t.Context(), "user-1", input)
	require.NoError(t, err)
	require.True(t, strings.HasPrefix(out.Body.DataURL, "data:image/jpeg;base64,"))
	require.Equal(t, 1350, out.Body.Height)
	input.Body.Format = "square"
	out, err = h.shareCardForUser(t.Context(), "user-1", input)
	require.NoError(t, err)
	require.Equal(t, out.Body.Width, out.Body.Height)

	_, err = h.shareCardForUser(t.Context(), "user-without-access", input)
	require.Error(t, err)
}
