package handlers

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/models"
)

func TestResumeQueueMovesOnlyOverdueDestinations(t *testing.T) {
	t.Parallel()
	srv := newMCPTestServer(t)
	seedQueueChannels(t, srv)
	handler := srv.handler.publicationHandler()
	ctx := t.Context()

	postID, revision := queueTestPost(t, srv, "pause-create", "account-1", "account-2")
	mcpRequireToolSuccess(t, srv, "pause-queue", "add_post_to_queue", map[string]any{"post_id": postID, "expected_revision": revision})
	before := queuedDestinationTimes(t, srv, postID)

	state, err := handler.pauseQueue(ctx, "user-1", "account-1")
	require.NoError(t, err)
	require.True(t, state.Paused)
	again, err := handler.pauseQueue(ctx, "user-1", "account-1")
	require.NoError(t, err)
	require.True(t, again.PausedAt.Equal(*state.PausedAt), "pausing twice keeps the first pause")

	// account-1's time passes while the queue is paused.
	past := time.Now().UTC().Add(-2 * time.Hour).Truncate(time.Second)
	_, err = srv.db.NewUpdate().Model((*models.Rendition)(nil)).Set("schedule_override = ?", past).
		Where("publication_id = ? AND social_account_id = ?", postID, "account-1").Exec(ctx)
	require.NoError(t, err)

	resumed, err := handler.resumeQueue(ctx, "user-1", "account-1")
	require.NoError(t, err)
	require.False(t, resumed.Paused)
	require.Equal(t, 1, resumed.Moved)
	require.Zero(t, resumed.NotMoved)
	count, err := srv.db.NewSelect().Model((*models.ChannelQueuePause)(nil)).Count(ctx)
	require.NoError(t, err)
	require.Zero(t, count)

	after := queuedDestinationTimes(t, srv, postID)
	require.True(t, after["account-1"].Equal(nextDaily(time.Now().UTC(), 9)), "account-1 takes its next slot: %s", after["account-1"])
	require.True(t, after["account-2"].Equal(before["account-2"]), "account-2 keeps its time: %s", after["account-2"])
	runAts := pendingRunAts(t, srv, postID)
	require.Len(t, runAts, 2)
	for _, at := range runAts {
		require.True(t, at.After(time.Now()), "every job runs in the future: %s", at)
	}

	// Resuming a queue that is not paused moves nothing.
	idle, err := handler.resumeQueue(ctx, "user-1", "account-1")
	require.NoError(t, err)
	require.Zero(t, idle.Moved)

	// AI clients pause and resume through MCP.
	paused := mcpRequireToolSuccess(t, srv, "pause-mcp", "pause_channel_queue", map[string]any{"account_id": "account-2"})
	require.Equal(t, true, paused["structuredContent"].(map[string]any)["paused"])
	resumedByMCP := mcpRequireToolSuccess(t, srv, "resume-mcp", "resume_channel_queue", map[string]any{"account_id": "account-2"})
	require.Equal(t, false, resumedByMCP["structuredContent"].(map[string]any)["paused"])
}

// partlyFailedPost queues a post on both test channels, then lets account-2
// fail and account-1 miss its time behind a paused queue: account-1 still
// waits, and its held job is done.
func partlyFailedPost(t *testing.T, srv *mcpTestServer, id string) (string, map[string]models.Rendition) {
	t.Helper()
	ctx := t.Context()
	postID, revision := queueTestPost(t, srv, id, "account-1", "account-2")
	mcpRequireToolSuccess(t, srv, id+"-queue", "add_post_to_queue", map[string]any{"post_id": postID, "expected_revision": revision})
	past := time.Now().UTC().Add(-2 * time.Hour).Truncate(time.Second)
	_, err := srv.db.NewUpdate().Model((*models.Rendition)(nil)).Set("schedule_override = ?", past).Where("publication_id = ?", postID).Exec(ctx)
	require.NoError(t, err)
	_, err = srv.db.NewUpdate().Model((*models.Rendition)(nil)).Set("status = ?", models.RenditionStatusFailed).
		Where("publication_id = ? AND social_account_id = ?", postID, "account-2").Exec(ctx)
	require.NoError(t, err)
	_, err = srv.db.NewUpdate().Model((*models.Publication)(nil)).Set("status = ?", models.PublicationStatusFailed).Where("id = ?", postID).Exec(ctx)
	require.NoError(t, err)
	_, err = srv.db.NewUpdate().TableExpr("jobs").Set("status = ?", "completed").Where("payload::jsonb->>'publication_id' = ?", postID).Exec(ctx)
	require.NoError(t, err)
	return postID, renditionsByAccount(t, srv, postID)
}

func renditionsByAccount(t *testing.T, srv *mcpTestServer, postID string) map[string]models.Rendition {
	t.Helper()
	var rows []models.Rendition
	require.NoError(t, srv.db.NewSelect().Model(&rows).Where("publication_id = ?", postID).Scan(t.Context()))
	out := make(map[string]models.Rendition, len(rows))
	for _, row := range rows {
		out[row.SocialAccountID] = row
	}
	return out
}

func TestResumeQueueMovesAPostWhoseOtherChannelFailed(t *testing.T) {
	t.Parallel()
	srv := newMCPTestServer(t)
	seedQueueChannels(t, srv)
	handler := srv.handler.publicationHandler()
	postID, before := partlyFailedPost(t, srv, "partly-failed")
	_, err := handler.pauseQueue(t.Context(), "user-1", "account-1")
	require.NoError(t, err)

	resumed, err := handler.resumeQueue(t.Context(), "user-1", "account-1")
	require.NoError(t, err)
	require.Equal(t, 1, resumed.Moved)
	require.Zero(t, resumed.NotMoved)

	after := renditionsByAccount(t, srv, postID)
	slot := nextDaily(time.Now().UTC(), 9)
	require.True(t, after["account-1"].ScheduleOverride.Equal(slot), "account-1 takes its next slot: %s", after["account-1"].ScheduleOverride)
	require.Equal(t, models.RenditionStatusFailed, after["account-2"].Status)
	require.True(t, after["account-2"].ScheduleOverride.Equal(before["account-2"].ScheduleOverride), "the failed channel is left alone")
	runAts := pendingRunAts(t, srv, postID)
	require.Len(t, runAts, 1, "only the waiting channel is queued again")
	require.True(t, runAts[0].Equal(slot))
	var receipts []models.PublicationAuthorization
	require.NoError(t, srv.db.NewSelect().Model(&receipts).
		Where("job_id IN (SELECT id FROM jobs WHERE payload::jsonb->>'publication_id' = ? AND status = 'pending')", postID).Scan(t.Context()))
	require.Len(t, receipts, 1)
	require.Equal(t, after["account-1"].ID, receipts[0].RenditionID)

	// The time it now holds is taken for the channel's next post.
	next, revision := queueTestPost(t, srv, "after-partly-failed", "account-1")
	mcpRequireToolSuccess(t, srv, "after-queue", "add_post_to_queue", map[string]any{"post_id": next, "expected_revision": revision})
	require.True(t, queuedDestinationTimes(t, srv, next)["account-1"].Equal(slot.AddDate(0, 0, 1)), "two posts never share a slot")
}

func TestRescheduleMovesAPostWhoseOtherChannelFailed(t *testing.T) {
	t.Parallel()
	srv := newMCPTestServer(t)
	seedQueueChannels(t, srv)
	handler := srv.handler.publicationHandler()
	postID, before := partlyFailedPost(t, srv, "move-partly-failed")
	var post models.Publication
	require.NoError(t, srv.db.NewSelect().Model(&post).Where("id = ?", postID).Scan(t.Context()))
	at := time.Now().UTC().Add(48 * time.Hour).Truncate(time.Second)
	move := func(accountID string, revision int) error {
		input := &RescheduleVariantInput{ID: postID, VariantID: before[accountID].ID}
		input.Body.ExpectedRevision, input.Body.ScheduledAt = revision, at
		_, err := handler.rescheduleVariant(t.Context(), "user-1", input)
		return err
	}
	require.NoError(t, move("account-1", post.Revision))
	require.Equal(t, []time.Time{at}, utcTimes(pendingRunAts(t, srv, postID)))
	// Moving it again replaces its one job.
	at = at.Add(time.Hour)
	require.NoError(t, move("account-1", post.Revision))
	require.Equal(t, []time.Time{at}, utcTimes(pendingRunAts(t, srv, postID)))
	require.Error(t, move("account-1", post.Revision+1), "a stale revision is refused")
	require.Error(t, move("account-2", post.Revision), "a failed channel is retried, not moved")
}

func utcTimes(times []time.Time) []time.Time {
	out := make([]time.Time, 0, len(times))
	for _, at := range times {
		out = append(out, at.UTC())
	}
	return out
}

// A job with a random delay may run minutes before the post's time. When the
// paused queue held it then, the post has no job left, although its time is
// still ahead.
func TestResumeQueueMovesAPostHeldBeforeItsTime(t *testing.T) {
	t.Parallel()
	srv := newMCPTestServer(t)
	seedQueueChannels(t, srv)
	handler := srv.handler.publicationHandler()
	ctx := t.Context()
	postID, revision := queueTestPost(t, srv, "held-early", "account-1")
	mcpRequireToolSuccess(t, srv, "held-early-queue", "add_post_to_queue", map[string]any{"post_id": postID, "expected_revision": revision})
	_, err := handler.pauseQueue(ctx, "user-1", "account-1")
	require.NoError(t, err)
	soon := time.Now().UTC().Add(10 * time.Minute).Truncate(time.Second)
	_, err = srv.db.NewUpdate().Model((*models.Publication)(nil)).
		Set("scheduled_at = ?", soon).Set("random_delay_minutes = 30").Set("random_delay_explicit = TRUE").
		Where("id = ?", postID).Exec(ctx)
	require.NoError(t, err)
	_, err = srv.db.NewUpdate().TableExpr("jobs").Set("status = ?", "completed").Where("scope_id = ?", postID).Exec(ctx)
	require.NoError(t, err)

	resumed, err := handler.resumeQueue(ctx, "user-1", "account-1")
	require.NoError(t, err)
	require.Equal(t, 1, resumed.Moved)
	require.Zero(t, resumed.NotMoved)
	require.Len(t, pendingRunAts(t, srv, postID), 1, "the post is queued to publish again")
	require.True(t, queuedDestinationTimes(t, srv, postID)["account-1"].After(soon))
}

// Two paused channels missed their time. Moving one leaves the other waiting
// for its queue instead of refusing the move.
func TestRescheduleMovesOneOfTwoHeldChannels(t *testing.T) {
	t.Parallel()
	srv := newMCPTestServer(t)
	seedQueueChannels(t, srv)
	handler := srv.handler.publicationHandler()
	ctx := t.Context()
	postID, revision := queueTestPost(t, srv, "both-held", "account-1", "account-2")
	mcpRequireToolSuccess(t, srv, "both-held-queue", "add_post_to_queue", map[string]any{"post_id": postID, "expected_revision": revision})
	past := time.Now().UTC().Add(-2 * time.Hour).Truncate(time.Second)
	_, err := srv.db.NewUpdate().Model((*models.Publication)(nil)).Set("scheduled_at = ?", past).Where("id = ?", postID).Exec(ctx)
	require.NoError(t, err)
	_, err = srv.db.NewUpdate().Model((*models.Rendition)(nil)).Set("schedule_override = NULL").Where("publication_id = ?", postID).Exec(ctx)
	require.NoError(t, err)
	_, err = srv.db.NewUpdate().TableExpr("jobs").Set("status = ?", "completed").Where("scope_id = ?", postID).Exec(ctx)
	require.NoError(t, err)

	var post models.Publication
	require.NoError(t, srv.db.NewSelect().Model(&post).Where("id = ?", postID).Scan(ctx))
	at := time.Now().UTC().Add(48 * time.Hour).Truncate(time.Second)
	input := &RescheduleVariantInput{ID: postID, VariantID: renditionsByAccount(t, srv, postID)["account-1"].ID}
	input.Body.ExpectedRevision, input.Body.ScheduledAt = post.Revision, at
	_, err = handler.rescheduleVariant(ctx, "user-1", input)
	require.NoError(t, err)

	times := queuedDestinationTimes(t, srv, postID)
	require.True(t, times["account-1"].Equal(at), "account-1 moved: %s", times["account-1"])
	require.True(t, times["account-2"].Equal(past), "account-2 still waits for its queue: %s", times["account-2"])
	require.Equal(t, []time.Time{at}, utcTimes(pendingRunAts(t, srv, postID)))
}
