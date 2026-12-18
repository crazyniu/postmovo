package handlers

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestChannelFreeSlotsSkipTakenAndPastSlots(t *testing.T) {
	t.Parallel()
	srv := newMCPTestServer(t)
	seedQueueChannels(t, srv)
	postID, revision := queueTestPost(t, srv, "slots-create", "account-1")
	mcpRequireToolSuccess(t, srv, "slots-queue", "add_post_to_queue", map[string]any{"post_id": postID, "expected_revision": revision})
	taken := queuedDestinationTimes(t, srv, postID)["account-1"]

	now := time.Now()
	h := NewPostingScheduleHandler(srv.db, testAuthenticator{})
	items, err := h.channelFreeSlots(t.Context(), "ws-1", now.Add(-48*time.Hour), now.Add(72*time.Hour), now)
	require.NoError(t, err)

	var own []time.Time
	for _, item := range items {
		at, err := time.Parse(time.RFC3339, item.At)
		require.NoError(t, err)
		require.True(t, at.After(now), "past slots are never free: %s", at)
		if item.SocialAccountID == "account-1" {
			own = append(own, at)
		}
	}
	// account-1 posts daily at 09:00 UTC; the queued post took the first.
	require.Len(t, own, 2, "three days hold three 09:00 slots, one taken: %v", own)
	require.True(t, own[0].Equal(taken.AddDate(0, 0, 1)), "the next free slot follows the taken one: %s", own[0])
	for _, at := range own {
		require.False(t, at.Equal(taken), "a queued post's slot is not free")
		require.Equal(t, 9, at.UTC().Hour())
	}
}
