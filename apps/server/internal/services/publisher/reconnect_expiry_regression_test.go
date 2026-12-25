package publisher

import (
	"context"
	"testing"
	"time"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/publishrecovery"
	"github.com/stretchr/testify/require"
)

func seedExpiredWait(t *testing.T, srv *publisherLifecycleTestServer) {
	t.Helper()
	breakAccountOne(t, srv)
	_, err := srv.db.NewUpdate().Model((*models.Publication)(nil)).
		Set("status = ?, scheduled_at = ?", models.PublicationStatusScheduled, time.Now().UTC().Add(-8*24*time.Hour)).Where("id = 'publication-1'").Exec(t.Context())
	require.NoError(t, err)
	_, err = srv.db.NewUpdate().Model((*models.Rendition)(nil)).
		Set("reconnect_wait_at = ?", time.Now().UTC().Add(-8*24*time.Hour)).Where("id = 'rendition-1'").Exec(t.Context())
	require.NoError(t, err)
}

func TestReconnectExpiryDoesNotFailRecoveredChannelWhileQueuePaused(t *testing.T) {
	srv := newPublisherLifecycleTestServer(t, &fakePublisherAdapter{})
	seedExpiredWait(t, srv)
	pauseAccountOne(t, srv)
	_, err := srv.db.NewUpdate().Model((*models.SocialAccount)(nil)).
		Set("preflight_failure = ''").Where("id = 'account-1'").Exec(t.Context())
	require.NoError(t, err)
	require.NoError(t, srv.service.FailNotReconnected(t.Context()))
	require.Equal(t, models.RenditionStatusScheduled, srv.onlyRendition(t).Status)
}

func TestReconnectExpiryRechecksConcurrentReschedule(t *testing.T) {
	srv := newPublisherLifecycleTestServer(t, &fakePublisherAdapter{})
	seedExpiredWait(t, srv)
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	tx, err := srv.db.BeginTx(ctx, nil)
	require.NoError(t, err)
	defer tx.Rollback()
	require.NoError(t, publishrecovery.LockPublicationRow(ctx, tx, "publication-1"))
	done := make(chan error, 1)
	go func() { done <- srv.service.FailNotReconnected(ctx) }()
	require.Eventually(t, func() bool {
		var n int
		err := srv.db.NewRaw("SELECT count(*) FROM pg_stat_activity WHERE datname=current_database() AND pid<>pg_backend_pid() AND wait_event_type='Lock' AND query LIKE '%FOR NO KEY UPDATE%'").Scan(ctx, &n)
		return err == nil && n > 0
	}, 5*time.Second, 20*time.Millisecond, "expiry has read overdue snapshot and is waiting on publication lock")
	_, err = tx.NewUpdate().Model((*models.Publication)(nil)).Set("scheduled_at = ?", time.Now().UTC().Add(24*time.Hour)).Where("id = 'publication-1'").Exec(ctx)
	require.NoError(t, err)
	_, err = tx.NewUpdate().Model((*models.Rendition)(nil)).Set("reconnect_wait_at = NULL").Where("id = 'rendition-1'").Exec(ctx)
	require.NoError(t, err)
	require.NoError(t, tx.Commit())
	require.NoError(t, <-done)
	require.Equal(t, models.RenditionStatusScheduled, srv.onlyRendition(t).Status)
}
