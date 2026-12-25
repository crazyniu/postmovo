package publisher

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/deliveryfailure"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/publishrecovery"
)

func breakAccountOne(t *testing.T, srv *publisherLifecycleTestServer) {
	t.Helper()
	_, err := srv.db.NewUpdate().Model((*models.SocialAccount)(nil)).
		Set("preflight_failure = ?", deliveryfailure.KindAuthExpired).Where("id = 'account-1'").Exec(t.Context())
	require.NoError(t, err)
	_, err = srv.db.NewUpdate().Model((*models.Rendition)(nil)).
		Set("status = ?", models.RenditionStatusScheduled).Where("id = 'rendition-1'").Exec(t.Context())
	require.NoError(t, err)
}

func (srv *publisherLifecycleTestServer) onlyRendition(t *testing.T) models.Rendition {
	t.Helper()
	var rendition models.Rendition
	require.NoError(t, srv.db.NewSelect().Model(&rendition).Where("id = 'rendition-1'").Scan(t.Context()))
	return rendition
}

// A planned post is not lost with its channel's sign-in: it stays scheduled for
// a week after its time, and then says what happened.
func TestAPlannedPostWaitsForItsChannelToBeReconnected(t *testing.T) {
	t.Parallel()
	adapter := &fakePublisherAdapter{externalID: "sent"}
	srv := newPublisherLifecycleTestServer(t, adapter)
	srv.runAt = time.Now().UTC().Add(time.Hour).Truncate(time.Microsecond)
	breakAccountOne(t, srv)

	require.NoError(t, srv.publishPublication(t))
	require.Zero(t, adapter.publishCalls)
	held := srv.onlyRendition(t)
	require.Equal(t, models.RenditionStatusScheduled, held.Status)
	require.Empty(t, held.ErrorKind)
	require.False(t, held.ReconnectWaitAt.IsZero())

	late := func(by time.Duration) {
		t.Helper()
		_, err := srv.db.NewUpdate().Model((*models.Publication)(nil)).
			Set("scheduled_at = ?", time.Now().UTC().Add(-by)).Where("id = 'publication-1'").Exec(t.Context())
		require.NoError(t, err)
		require.NoError(t, srv.service.FailNotReconnected(t.Context()))
	}
	late(6 * 24 * time.Hour)
	require.Equal(t, models.RenditionStatusScheduled, srv.onlyRendition(t).Status)
	late(8 * 24 * time.Hour)
	failed := srv.onlyRendition(t)
	require.Equal(t, models.RenditionStatusFailed, failed.Status)
	require.Equal(t, FailureReconnectRequired, failed.ErrorKind)
	var post models.Publication
	require.NoError(t, srv.db.NewSelect().Model(&post).Where("id = 'publication-1'").Scan(t.Context()))
	require.Equal(t, models.PublicationStatusFailed, post.Status)
}

func TestAPostSharedNowDoesNotWaitForAReconnection(t *testing.T) {
	t.Parallel()
	adapter := &fakePublisherAdapter{externalID: "sent"}
	srv := newPublisherLifecycleTestServer(t, adapter)
	breakAccountOne(t, srv)
	require.NoError(t, srv.publishPublication(t))
	require.Equal(t, 1, adapter.publishCalls)
	require.True(t, srv.onlyRendition(t).ReconnectWaitAt.IsZero())
}

func waitedTooLong(t *testing.T, srv *publisherLifecycleTestServer) {
	t.Helper()
	breakAccountOne(t, srv)
	long := time.Now().UTC().Add(-8 * 24 * time.Hour)
	_, err := srv.db.NewUpdate().Model((*models.Publication)(nil)).
		Set("status = ?, scheduled_at = ?", models.PublicationStatusScheduled, long).Where("id = 'publication-1'").Exec(t.Context())
	require.NoError(t, err)
	_, err = srv.db.NewUpdate().Model((*models.Rendition)(nil)).
		Set("reconnect_wait_at = ?", long).Where("id = 'rendition-1'").Exec(t.Context())
	require.NoError(t, err)
}

func TestAPostOfAReconnectedChannelStaysInItsPausedQueue(t *testing.T) {
	t.Parallel()
	srv := newPublisherLifecycleTestServer(t, &fakePublisherAdapter{})
	waitedTooLong(t, srv)
	pauseAccountOne(t, srv)
	_, err := srv.db.NewUpdate().Model((*models.SocialAccount)(nil)).Set("preflight_failure = ''").Where("id = 'account-1'").Exec(t.Context())
	require.NoError(t, err)
	require.NoError(t, srv.service.FailNotReconnected(t.Context()))
	require.Equal(t, models.RenditionStatusScheduled, srv.onlyRendition(t).Status)
}

func TestAPostMovedWhileItsWaitEndsStaysScheduled(t *testing.T) {
	t.Parallel()
	srv := newPublisherLifecycleTestServer(t, &fakePublisherAdapter{})
	waitedTooLong(t, srv)
	move, err := srv.db.BeginTx(t.Context(), nil)
	require.NoError(t, err)
	defer func() { _ = move.Rollback() }()
	require.NoError(t, publishrecovery.LockPublicationRow(t.Context(), move, "publication-1"))

	ended := make(chan error, 1)
	go func() { ended <- srv.service.FailNotReconnected(t.Context()) }()
	require.Eventually(t, func() bool {
		var waiting int
		err := srv.db.NewRaw("SELECT count(*) FROM pg_stat_activity WHERE datname = current_database() AND wait_event_type = 'Lock' AND query LIKE '%FOR NO KEY UPDATE%'").Scan(t.Context(), &waiting)
		return err == nil && waiting > 0
	}, 5*time.Second, 20*time.Millisecond, "it has found the late post and waits for it")

	_, err = move.NewUpdate().Model((*models.Publication)(nil)).Set("scheduled_at = ?", time.Now().UTC().Add(24*time.Hour)).Where("id = 'publication-1'").Exec(t.Context())
	require.NoError(t, err)
	require.NoError(t, move.Commit())
	require.NoError(t, <-ended)
	require.Equal(t, models.RenditionStatusScheduled, srv.onlyRendition(t).Status)
}
