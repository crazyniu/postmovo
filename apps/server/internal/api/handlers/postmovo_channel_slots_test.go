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
	items, err := h.channelFreeSlots(t.Context(), "ws-1", freeSlotSearch{from: now.Add(-48 * time.Hour), to: now.Add(72 * time.Hour)}, now)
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

// The composer asks for the next time of the chosen channels only, and a
// queued post that looks for a new one may keep its own.
func TestChannelFreeSlotsAnswerForTheChosenChannels(t *testing.T) {
	t.Parallel()
	srv := newMCPTestServer(t)
	seedQueueChannels(t, srv)
	now := time.Now().UTC()
	postID, revision := queueTestPost(t, srv, "next-create", "account-1")
	mcpRequireToolSuccess(t, srv, "next-queue", "add_post_to_queue", map[string]any{"post_id": postID, "expected_revision": revision})

	h := NewPostingScheduleHandler(srv.db, testAuthenticator{})
	search := freeSlotSearch{from: now, to: now.AddDate(0, 0, 14), accountIDs: []string{"account-1"}, perChannel: 1}
	next, err := h.channelFreeSlots(t.Context(), "ws-1", search, now)
	require.NoError(t, err)
	require.Equal(t, []ChannelFreeSlot{{SocialAccountID: "account-1", At: nextDaily(now, 9).AddDate(0, 0, 1).Format(time.RFC3339)}}, next)

	search.exceptPost = postID
	kept, err := h.channelFreeSlots(t.Context(), "ws-1", search, now)
	require.NoError(t, err)
	require.Equal(t, []ChannelFreeSlot{{SocialAccountID: "account-1", At: nextDaily(now, 9).Format(time.RFC3339)}}, kept)
}
