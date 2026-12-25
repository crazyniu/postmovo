package handlers

import (
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/models"
)

func pendingRunAts(t *testing.T, srv *mcpTestServer, publicationID string) []time.Time {
	t.Helper()
	var runAts []time.Time
	require.NoError(t, srv.db.NewSelect().TableExpr("jobs").ColumnExpr("run_at").
		Where("payload::jsonb->>'publication_id' = ?", publicationID).Where("status = ?", "pending").
		Order("run_at ASC").Scan(t.Context(), &runAts))
	return runAts
}

func TestRescheduleMovesOneDestination(t *testing.T) {
	t.Parallel()
	srv := newMCPTestServer(t)
	seedQueueChannels(t, srv)
	postID, revision := queueTestPost(t, srv, "move-create", "account-1", "account-2")
	queued := mcpRequireToolSuccess(t, srv, "move-queue", "add_post_to_queue", map[string]any{"post_id": postID, "expected_revision": revision})
	revision = int(queued["structuredContent"].(map[string]any)["post"].(map[string]any)["revision"].(float64))
	before := queuedDestinationTimes(t, srv, postID)

	var moved models.Rendition
	require.NoError(t, srv.db.NewSelect().Model(&moved).Where("publication_id = ? AND social_account_id = ?", postID, "account-2").Scan(t.Context()))
	handler := srv.handler.publicationHandler()
	move := func(variantID string, rev int, at time.Time) (PublicationResponse, error) {
		input := &RescheduleVariantInput{ID: postID, VariantID: variantID}
		input.Body.ExpectedRevision, input.Body.ScheduledAt = rev, at
		return handler.rescheduleVariant(t.Context(), "user-1", input)
	}

	// Moving account-2 three days later leaves account-1 where it was.
	later := before["account-2"].Add(72 * time.Hour)
	response, err := move(moved.ID, revision, later)
	require.NoError(t, err)
	after := queuedDestinationTimes(t, srv, postID)
	require.True(t, after["account-1"].Equal(before["account-1"]), "account-1 keeps its time: %s", after["account-1"])
	require.True(t, after["account-2"].Equal(later), "account-2 moved: %s", after["account-2"])
	runAts := pendingRunAts(t, srv, postID)
	require.Len(t, runAts, 2)
	require.True(t, runAts[0].Equal(before["account-1"]))
	require.True(t, runAts[1].Equal(later))

	// Moving it before account-1 makes it the post's own time.
	earlier := before["account-1"].Add(-30 * time.Minute)
	if now := time.Now(); !earlier.After(now) {
		// account-1's slot is under 30 minutes away: land between now and that slot.
		earlier = now.Add(before["account-1"].Sub(now) / 2).Truncate(time.Second)
	}
	response, err = move(moved.ID, response.Revision, earlier)
	require.NoError(t, err)
	require.True(t, queuedDestinationTimes(t, srv, postID)["account-2"].Equal(earlier))
	postAt, err := time.Parse(time.RFC3339, response.ScheduledAt)
	require.NoError(t, err)
	require.True(t, postAt.Equal(earlier), "post time follows its earliest destination: %v", response.ScheduledAt)

	// Dragged together, both land on one time in one step, which is the post's own again.
	var other models.Rendition
	require.NoError(t, srv.db.NewSelect().Model(&other).Where("publication_id = ? AND social_account_id = ?", postID, "account-1").Scan(t.Context()))
	both := &RescheduleVariantInput{ID: postID, VariantID: moved.ID}
	both.Body.ExpectedRevision, both.Body.ScheduledAt, both.Body.OtherVariantIDs = response.Revision, later, []string{other.ID}
	together, err := handler.rescheduleVariant(t.Context(), "user-1", both)
	require.NoError(t, err)
	require.Equal(t, response.Revision+1, together.Revision)
	require.Equal(t, later.UTC().Format(time.RFC3339), together.ScheduledAt)
	for account, at := range queuedDestinationTimes(t, srv, postID) {
		require.True(t, at.Equal(later), "%s: %s", account, at)
	}
	for _, at := range pendingRunAts(t, srv, postID) {
		require.True(t, at.Equal(later), "%s", at)
	}
	response = together
	both.Body.ExpectedRevision, both.Body.OtherVariantIDs = response.Revision, []string{"missing"}
	_, err = handler.rescheduleVariant(t.Context(), "user-1", both)
	require.Error(t, err, "nothing moves when one of them does not wait")

	// A stale revision, an unknown destination, a past time and a draft are refused.
	_, err = move(moved.ID, revision, later)
	require.Error(t, err)
	var status huma.StatusError
	_, err = move("missing", response.Revision, later)
	require.ErrorAs(t, err, &status)
	require.Equal(t, 404, status.GetStatus())
	_, err = move(moved.ID, response.Revision, time.Now().Add(-time.Hour))
	require.ErrorAs(t, err, &status)
	require.Equal(t, 400, status.GetStatus())
	draftID, draftRevision := queueTestPost(t, srv, "move-draft", "account-1")
	input := &RescheduleVariantInput{ID: draftID, VariantID: "any"}
	input.Body.ExpectedRevision, input.Body.ScheduledAt = draftRevision, later
	_, err = handler.rescheduleVariant(t.Context(), "user-1", input)
	require.ErrorAs(t, err, &status)
	require.Equal(t, 409, status.GetStatus())

	// A draft with a date moves on the calendar and stays a draft, with no job.
	planned := time.Now().Add(48 * time.Hour).Truncate(time.Second).UTC()
	_, err = srv.db.NewUpdate().Table("publications").Set("scheduled_at = ?", planned).Where("id = ?", draftID).Exec(t.Context())
	require.NoError(t, err)
	var draftVariant models.Rendition
	require.NoError(t, srv.db.NewSelect().Model(&draftVariant).Where("publication_id = ?", draftID).Scan(t.Context()))
	input = &RescheduleVariantInput{ID: draftID, VariantID: draftVariant.ID}
	input.Body.ExpectedRevision, input.Body.ScheduledAt = draftRevision, later
	draft, err := handler.rescheduleVariant(t.Context(), "user-1", input)
	require.NoError(t, err)
	require.Equal(t, models.PublicationStatusDraft, draft.Status)
	draftAt, err := time.Parse(time.RFC3339, draft.ScheduledAt)
	require.NoError(t, err)
	require.True(t, draftAt.Equal(later), "draft moved: %s", draft.ScheduledAt)
	require.Empty(t, pendingRunAts(t, srv, draftID))
}
