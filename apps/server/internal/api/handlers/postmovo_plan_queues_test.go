package handlers

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/postmovoplans"
	"github.com/openpost/backend/internal/services/publicationauth"
)

// A post whose time came while nothing paid for its channel gets the next free
// time once a plan does.
func TestAPostThatWaitedForAPlanGoesOn(t *testing.T) {
	t.Parallel()
	srv := newMCPTestServer(t)
	seedQueueChannels(t, srv)
	ctx := t.Context()
	postID, revision := queueTestPost(t, srv, "waits-for-a-plan", "account-1")
	mcpRequireToolSuccess(t, srv, "waits-queue", "add_post_to_queue", map[string]any{"post_id": postID, "expected_revision": revision})
	_, err := srv.db.NewUpdate().Model((*models.Rendition)(nil)).
		Set("schedule_override = ?", time.Now().UTC().Add(-time.Hour).Truncate(time.Second)).Where("publication_id = ?", postID).Exec(ctx)
	require.NoError(t, err)
	_, err = srv.db.NewUpdate().TableExpr("jobs").Set("status = 'completed'").Where("payload::jsonb->>'publication_id' = ?", postID).Exec(ctx)
	require.NoError(t, err)
	_, err = srv.db.NewInsert().Model(&models.ChannelQueuePause{SocialAccountID: "account-1", WorkspaceID: "ws-1", PausedAt: time.Now().UTC()}).Exec(ctx)
	require.NoError(t, err)

	plans := postmovoplans.NewService(srv.db)
	srv.handler.entitlement = plans
	refused := func(message, code string) {
		t.Helper()
		_, err := srv.handler.publicationHandler().resumeQueue(ctx, "user-1", "account-1")
		var problem *ErrorModel
		require.ErrorAs(t, err, &problem)
		require.Equal(t, http.StatusPaymentRequired, problem.Status)
		require.Equal(t, code, problem.Code)
		require.Equal(t, message, problem.Detail)
		require.Empty(t, pendingRunAts(t, srv, postID))
	}
	refused("Your plan locks this channel. Choose a larger one to use it again.", problemPaymentRequired)
	plans.Sell(time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC))
	refused("Choose a plan to publish and schedule posts.", problemPlanRequired)

	startTrial(t, plans)
	require.NoError(t, srv.handler.publicationHandler().ResumeForPlan(ctx, "account-1"))
	slot := nextDaily(time.Now().UTC(), 9)
	require.Equal(t, []time.Time{slot}, utcTimes(pendingRunAts(t, srv, postID)))
	paused, err := srv.db.NewSelect().Model((*models.ChannelQueuePause)(nil)).Exists(ctx)
	require.NoError(t, err)
	require.False(t, paused)
	var receipt models.PublicationAuthorization
	require.NoError(t, srv.db.NewSelect().Model(&receipt).Where("publication_id = ?", postID).Order("confirmed_at DESC", "created_at DESC").Limit(1).Scan(ctx))
	require.Equal(t, publicationauth.OriginWorker, receipt.ActorOrigin, "no person did it")
	require.Equal(t, "user-1", receipt.ActorUserID)
}
