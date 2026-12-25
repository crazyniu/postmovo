package handlers

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/models"
)

// A post that waited for its channel gets the next free time once the channel
// works again: not while it is broken, and not out of a paused queue.
func TestAPostThatWaitedForAReconnectionGoesOn(t *testing.T) {
	t.Parallel()
	srv := newMCPTestServer(t)
	seedQueueChannels(t, srv)
	ctx := t.Context()
	postID, revision := queueTestPost(t, srv, "waits-for-a-channel", "account-1")
	mcpRequireToolSuccess(t, srv, "waits-queue", "add_post_to_queue", map[string]any{"post_id": postID, "expected_revision": revision})
	_, err := srv.db.NewUpdate().Model((*models.Rendition)(nil)).
		Set("schedule_override = ?, reconnect_wait_at = ?", time.Now().UTC().Add(-time.Hour).Truncate(time.Second), time.Now().UTC()).
		Where("publication_id = ?", postID).Exec(ctx)
	require.NoError(t, err)
	_, err = srv.db.NewUpdate().TableExpr("jobs").Set("status = 'completed'").Where("payload::jsonb->>'publication_id' = ?", postID).Exec(ctx)
	require.NoError(t, err)
	channel := func(failure string) {
		t.Helper()
		_, err := srv.db.NewUpdate().Model((*models.SocialAccount)(nil)).Set("preflight_failure = ?", failure).Where("id = 'account-1'").Exec(ctx)
		require.NoError(t, err)
	}
	stillWaits := func(why string) {
		t.Helper()
		require.NoError(t, srv.handler.publicationHandler().ReleaseReconnected(ctx))
		require.Empty(t, pendingRunAts(t, srv, postID), why)
	}

	channel("authentication")
	stillWaits("the channel is broken")
	channel("")
	pause := models.ChannelQueuePause{SocialAccountID: "account-1", WorkspaceID: "ws-1", PausedByID: "user-1", PausedAt: time.Now().UTC()}
	_, err = srv.db.NewInsert().Model(&pause).Exec(ctx)
	require.NoError(t, err)
	stillWaits("its queue is paused")
	_, err = srv.db.NewDelete().Model(&pause).WherePK().Exec(ctx)
	require.NoError(t, err)

	require.NoError(t, srv.handler.publicationHandler().ReleaseReconnected(ctx))
	slot := nextDaily(time.Now().UTC(), 9)
	require.Equal(t, []time.Time{slot}, utcTimes(pendingRunAts(t, srv, postID)))
	waiting, err := srv.db.NewSelect().Model((*models.Rendition)(nil)).Where("reconnect_wait_at IS NOT NULL").Exists(ctx)
	require.NoError(t, err)
	require.False(t, waiting)
}
