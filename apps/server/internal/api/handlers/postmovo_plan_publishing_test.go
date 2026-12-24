package handlers

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humaecho"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/engagement"
	"github.com/openpost/backend/internal/services/postmovoplans"
)

// newPostWherePlansAreSold has a draft for X and YouTube whose organization has
// no plan yet.
func newPostWherePlansAreSold(t *testing.T) (*youTubeApproval, *postmovoplans.Service) {
	t.Helper()
	test := newYouTubeApproval(t)
	plans := postmovoplans.NewService(test.srv.db)
	plans.Sell(time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC))
	test.srv.handler.entitlement = plans
	handler := test.srv.handler.publicationHandler()
	handler.auth = personAndProgram()
	test.api = echo.New()
	handler.RegisterRoutes(humaecho.NewV4WithGroup(test.api, test.api.Group("/api/v1"), huma.DefaultConfig("Test", "1.0.0")))
	return test, plans
}

func startTrial(t *testing.T, plans *postmovoplans.Service) {
	t.Helper()
	require.NoError(t, plans.ApplySubscription(t.Context(), "organization-1", postmovoplans.Subscription{
		Store: postmovoplans.StorePaddle, ID: "sub", Status: postmovoplans.StatusTrialing, UpdatedAt: time.Now(), RenewsAt: time.Now().AddDate(0, 0, 14),
	}, postmovoplans.Essentials, "monthly"))
}

// A post of an organization that has not picked a plan is prepared like any
// other. Whatever sends it, a person or a program, now or later, asks for the
// plan and changes nothing.
func TestNothingGoesOutWithoutAPlan(t *testing.T) {
	t.Parallel()
	test, plans := newPostWherePlansAreSold(t)

	test.do(personToken, http.MethodPut, "", map[string]any{"title": "A better title"})
	refused := func(token, action string) {
		t.Helper()
		response := test.request(token, http.MethodPost, action, map[string]any{"expected_revision": test.post().Revision})
		require.Equal(t, http.StatusPaymentRequired, response.Code, response.Body.String())
		require.Contains(t, response.Body.String(), `"code":"plan_required"`)
		require.Contains(t, response.Body.String(), "Choose a plan to publish and schedule posts.")
		require.Empty(t, pendingRunAts(t, test.srv, test.postID))
	}
	for _, token := range []string{personToken, programToken} {
		refused(token, "/schedule")
		refused(token, "/publish-now")
	}
	require.Equal(t, models.PublicationStatusDraft, test.post().Status)
	tool := mcpCallToolResult(t, test.srv, "no-plan", mcpToolPublishPubNow, map[string]any{"post_id": test.postID, "expected_revision": test.post().Revision, "confirm": true})
	require.Contains(t, fmt.Sprint(tool), problemPlanRequired)
	require.Contains(t, fmt.Sprint(tool), "Choose a plan to publish and schedule posts. Plans and billing: https://app.openpost.test/settings?tab=plans")

	// A whole selection is refused at once, not post by post.
	for action, body := range map[string]map[string]any{
		"preview": {"publication_ids": []string{test.postID}, "start_date": "2030-01-01", "end_date": "2030-01-31", "hour": 9, "minute": 0, "interval_days": 1, "use_slots": false},
		"confirm": {"batch_id": "batch-without-a-plan", "items": []map[string]any{{"publication_id": test.postID, "expected_revision": test.post().Revision, "scheduled_at": "2030-01-01T09:00:00Z", "preserved": false}}},
	} {
		body["workspace_id"] = "ws-1"
		response := jsonRequest(t, test.api, http.MethodPost, "/api/v1/publications/batch-schedule/"+action, body, personToken)
		require.Equal(t, http.StatusPaymentRequired, response.Code, response.Body.String())
		require.Contains(t, response.Body.String(), `"code":"plan_required"`)
	}

	// A post that failed while there was a plan is not sent again without one.
	fail := func(status string) {
		t.Helper()
		_, err := test.srv.db.NewUpdate().Model((*models.Rendition)(nil)).Set("status = ?", status).Where("publication_id = ?", test.postID).Exec(t.Context())
		require.NoError(t, err)
		_, err = test.srv.db.NewUpdate().Model((*models.Publication)(nil)).Set("status = ?", status).Where("id = ?", test.postID).Exec(t.Context())
		require.NoError(t, err)
	}
	fail(models.PublicationStatusFailed)
	refused(personToken, "/retry-failed")
	refused(personToken, "/renditions/account-1/retry")
	fail(models.PublicationStatusDraft)

	// The trial begins with the plan and the card, and the post goes on.
	startTrial(t, plans)
	test.do(programToken, http.MethodPost, "/schedule", nil)
	require.Len(t, pendingRunAts(t, test.srv, test.postID), 1)
}

func TestTheAnswerToAReplyWithoutAPlanAsksForOne(t *testing.T) {
	var problem *ErrorModel
	for name, answer := range map[string]error{
		"app and API": commentActionError(&postmovoplans.PlanRequiredError{}, "failed to queue the reply"),
		"no refusal":  commentActionError(engagement.ErrNotFound, "failed to queue the reply"),
	} {
		require.ErrorAs(t, answer, &problem, name)
		if name == "no refusal" {
			require.Equal(t, http.StatusInternalServerError, problem.Status)
			continue
		}
		require.Equal(t, http.StatusPaymentRequired, problem.Status)
		require.Equal(t, problemPlanRequired, problem.Code)
	}
	require.Equal(t, problemPlanRequired, mcpCommentActionError(&postmovoplans.PlanRequiredError{}).Kind)
	require.Equal(t, problemXLinksRequired, mcpCommentActionError(&postmovoplans.XPostsError{Links: true}).Kind)
}
