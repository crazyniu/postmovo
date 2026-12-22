package handlers

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/entitlements"
)

// A plan whose channels are all in use must not stop a workspace from signing
// in again to a channel whose access expired.
func TestFullPlanCanRefreshAConnectedChannel(t *testing.T) {
	t.Parallel()
	db := newOAuthWorkspaceDB(t)
	handler := NewOAuthHandler(db, nil, nil, testAuthenticator{}, false, "")
	handler.SetEntitlement(entitlements.NewStaticService(entitlements.PlanSnapshot{
		Limits: map[entitlements.LimitKey]int64{entitlements.LimitSocialAccounts: 1},
	}))
	ctx := t.Context()
	start := func(platforms ...string) error {
		return handler.ensureCanStartAccountConnection(ctx, "ws-1", "user-1", platforms...)
	}
	require.NoError(t, start("youtube"), "a free place connects any network")

	channel := &models.SocialAccount{
		ID: "channel-1", WorkspaceID: "ws-1", Platform: "youtube", AccountID: "UC1", Slug: "youtube-1", AccessTokenEnc: []byte("token"), IsActive: true,
	}
	_, err := db.NewInsert().Model(channel).Exec(ctx)
	require.NoError(t, err)

	require.NoError(t, start("youtube"), "the connected channel can be refreshed")
	require.Error(t, start("threads"), "a network without a channel would add one")
	require.Error(t, start(), "an unnamed network would add one")

	_, err = db.NewUpdate().Model(channel).Set("platform = ?", "threads").WherePK().Exec(ctx)
	require.NoError(t, err)
	require.Error(t, start("youtube"))
	require.Error(t, handler.ensureCanStartAccountConnection(ctx, "ws-1", "stranger", "threads"), "access is still checked")
}
