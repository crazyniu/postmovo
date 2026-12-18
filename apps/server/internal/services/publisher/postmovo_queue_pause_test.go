package publisher

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/models"
)

func pauseAccountOne(t *testing.T, srv *publisherLifecycleTestServer) {
	t.Helper()
	_, err := srv.db.NewInsert().Model(&models.ChannelQueuePause{
		SocialAccountID: "account-1", WorkspaceID: "ws-1", PausedAt: time.Now().UTC().Add(-time.Second),
	}).Exec(t.Context())
	require.NoError(t, err)
}

func TestPausedQueueHoldsScheduledRunButNotShareNow(t *testing.T) {
	t.Run("scheduled run waits", func(t *testing.T) {
		adapter := &fakePublisherAdapter{externalID: "never"}
		srv := newPublisherLifecycleTestServer(t, adapter)
		srv.runAt = time.Now().UTC().Add(time.Hour).Truncate(time.Microsecond)
		pauseAccountOne(t, srv)
		require.NoError(t, srv.publishPublication(t))
		require.Zero(t, adapter.publishCalls)
		var rendition models.Rendition
		require.NoError(t, srv.db.NewSelect().Model(&rendition).Where("id = 'rendition-1'").Scan(t.Context()))
		require.Equal(t, models.RenditionStatusReady, rendition.Status, "the destination is left as it was")
	})
	t.Run("share now after pausing publishes", func(t *testing.T) {
		adapter := &fakePublisherAdapter{externalID: "shared"}
		srv := newPublisherLifecycleTestServer(t, adapter)
		pauseAccountOne(t, srv)
		require.NoError(t, srv.publishPublication(t))
		require.Equal(t, 1, adapter.publishCalls)
	})
}
