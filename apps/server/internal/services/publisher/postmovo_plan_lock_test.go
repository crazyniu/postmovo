package publisher

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/postmovoplans"
)

func TestAnOrganizationWithoutAPlanPostsNothing(t *testing.T) {
	adapter := &fakePublisherAdapter{externalID: "sent"}
	srv := newPublisherLifecycleTestServer(t, adapter)
	plans := postmovoplans.NewService(srv.db)
	plans.Sell(time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC))
	srv.service.SetEntitlement(plans)

	require.NoError(t, srv.publishPublication(t), "the post failed for good, so the job is done")
	require.Zero(t, adapter.publishCalls)
	var rendition models.Rendition
	require.NoError(t, srv.db.NewSelect().Model(&rendition).Where("id = 'rendition-1'").Scan(t.Context()))
	require.Equal(t, models.RenditionStatusFailed, rendition.Status)
	require.Equal(t, FailureBillingRequired, rendition.ErrorKind)
}

// A planned post is not lost with the plan: it stays scheduled behind a queue
// that nobody paused by name.
func TestAPlannedPostWaitsForAPlan(t *testing.T) {
	t.Parallel()
	adapter := &fakePublisherAdapter{externalID: "sent"}
	srv := newPublisherLifecycleTestServer(t, adapter)
	srv.runAt = time.Now().UTC().Add(time.Hour).Truncate(time.Microsecond)
	plans := postmovoplans.NewService(srv.db)
	plans.Sell(time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC))
	srv.service.SetEntitlement(plans)
	_, err := srv.db.NewUpdate().Model((*models.Rendition)(nil)).Set("status = ?", models.RenditionStatusScheduled).Where("id = 'rendition-1'").Exec(t.Context())
	require.NoError(t, err)

	require.NoError(t, srv.publishPublication(t))
	require.Zero(t, adapter.publishCalls)
	var rendition models.Rendition
	require.NoError(t, srv.db.NewSelect().Model(&rendition).Where("id = 'rendition-1'").Scan(t.Context()))
	require.Equal(t, models.RenditionStatusScheduled, rendition.Status)
	require.Empty(t, rendition.ErrorKind)
	var pause models.ChannelQueuePause
	require.NoError(t, srv.db.NewSelect().Model(&pause).Where("social_account_id = 'account-1'").Scan(t.Context()))
	require.Equal(t, "ws-1", pause.WorkspaceID)
	require.Empty(t, pause.PausedByID)
}
