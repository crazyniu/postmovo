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
