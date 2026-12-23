package publisher

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/models"
)

func TestOrganizationWithADisabledOwnerPostsNothing(t *testing.T) {
	adapter := &fakePublisherAdapter{externalID: "never"}
	srv := newPublisherLifecycleTestServer(t, adapter)
	_, err := srv.db.NewInsert().Model(&models.OrganizationMember{
		OrganizationID: "org-1", UserID: "user-1", Role: models.OrganizationRoleOwner,
	}).Exec(t.Context())
	require.NoError(t, err)
	_, err = srv.db.NewUpdate().Model((*models.User)(nil)).Set("disabled_at = ?", time.Now().UTC()).Where("id = 'user-1'").Exec(t.Context())
	require.NoError(t, err)

	require.NoError(t, srv.publishPublication(t), "the post failed for good, so the job is done")
	require.Zero(t, adapter.publishCalls)
	var rendition models.Rendition
	require.NoError(t, srv.db.NewSelect().Model(&rendition).Where("id = 'rendition-1'").Scan(t.Context()))
	require.Equal(t, models.RenditionStatusFailed, rendition.Status)
	require.Equal(t, "account_disabled", rendition.ErrorCode)
	require.Equal(t, "This account is disabled, so nothing was posted.", rendition.ErrorMessage)

	var account models.SocialAccount
	require.NoError(t, srv.db.NewSelect().Model(&account).Where("id = 'account-1'").Scan(t.Context()))
	require.Empty(t, account.PreflightFailure, "the channel itself is fine")
}
