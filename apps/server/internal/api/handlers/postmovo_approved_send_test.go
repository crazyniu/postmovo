package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/publicationauth"
)

func (f *reviewInboxFixture) decide(t *testing.T, review PublicationReviewResponse) *httptest.ResponseRecorder {
	t.Helper()
	path := "/api/v1/publications/" + review.PublicationID + "/reviews/" + review.ID
	return publicationApplicationRequest(t.Context(), t, f.client, http.MethodPut, path,
		map[string]any{"expected_epoch": review.Epoch, "decision": "approved", "feedback": ""})
}

// approve is the decision of client-1, an Approver who cannot edit posts.
func (f *reviewInboxFixture) approve(t *testing.T, review PublicationReviewResponse) PublicationReviewResponse {
	t.Helper()
	response := f.decide(t, review)
	require.Equal(t, http.StatusOK, response.Code, response.Body.String())
	var approved PublicationReviewResponse
	require.NoError(t, json.Unmarshal(response.Body.Bytes(), &approved))
	return approved
}

func (f *reviewInboxFixture) post(t *testing.T, postID string) PublicationResponse {
	t.Helper()
	post, err := f.h.publicationApplication().Get(t.Context(), "user-1", postID)
	require.NoError(t, err)
	return post
}

// authorNotices maps the titles of what the author was told to the texts.
func (f *reviewInboxFixture) authorNotices(t *testing.T) map[string]string {
	t.Helper()
	var notices []models.UserNotification
	require.NoError(t, f.srv.db.NewSelect().Model(&notices).Where("user_id = ?", "user-1").Scan(t.Context()))
	texts := map[string]string{}
	for _, notice := range notices {
		texts[notice.Title] = notice.Body
	}
	require.Len(t, texts, len(notices))
	return texts
}

func (f *reviewInboxFixture) connect(t *testing.T, channelID string, connected bool) {
	t.Helper()
	_, err := f.srv.db.NewUpdate().Model((*models.SocialAccount)(nil)).Set("is_active = ?", connected).Where("id = ?", channelID).Exec(t.Context())
	require.NoError(t, err)
}

func TestApprovingSchedulesThePost(t *testing.T) {
	f := newReviewInboxFixture(t)
	post := f.createPost(t, "Ready to go out")
	review := f.sendReview(t, post.ID, "client-1")

	approved := f.approve(t, review)

	require.Empty(t, approved.Problem)
	scheduled := f.post(t, post.ID)
	require.Equal(t, models.PublicationStatusScheduled, scheduled.Status)
	require.Equal(t, "approved", scheduled.ReviewState)
	require.Equal(t, scheduled.ScheduledAt, approved.ScheduledAt)
	require.Equal(t, post.ScheduledAt, scheduled.ScheduledAt, "it keeps the time the author chose")
	require.Equal(t, []string{"account-1"}, plannedChannels(t, f.srv.db, post.ID))
	require.NoError(t, publicationauth.RequireReview(t.Context(), f.srv.db, post.ID))
	require.Equal(t, map[string]string{"Post approved": "It's scheduled and goes out by itself."}, f.authorNotices(t))

	require.Equal(t, approved.ScheduledAt, f.approve(t, review).ScheduledAt, "the same answer when the approval is sent twice")
	require.Equal(t, []string{"account-1"}, plannedChannels(t, f.srv.db, post.ID))
}

func TestApprovingQueuesAPostWithoutATimeAhead(t *testing.T) {
	now := time.Now().UTC()
	passed, later := now.Add(-time.Hour), now.AddDate(0, 0, 3).Truncate(time.Second)
	slots := map[string]time.Time{"account-1": nextDaily(now, 9), "account-2": nextDaily(now, 15)}
	for name, test := range map[string]struct {
		at, atSecondChannel time.Time
		want                map[string]time.Time
	}{
		"no time":                       {want: slots},
		"its time passed while waiting": {at: passed, want: slots},
		"only one channel is late":      {at: passed, atSecondChannel: later, want: map[string]time.Time{"account-1": slots["account-1"], "account-2": later}},
	} {
		t.Run(name, func(t *testing.T) {
			f := newReviewInboxFixture(t)
			seedQueueChannels(t, f.srv)
			post, err := f.h.publicationApplication().Create(t.Context(), "user-1", CreatePublicationBody{WorkspaceID: "ws-1", SourceText: "For the queue", SocialAccountIDs: []string{"account-1", "account-2"}})
			require.NoError(t, err)
			_, err = f.srv.db.NewUpdate().Model((*models.Publication)(nil)).Set("scheduled_at = ?", bun.NullTime{Time: test.at}).Where("id = ?", post.ID).Exec(t.Context())
			require.NoError(t, err)
			_, err = f.srv.db.NewUpdate().Model((*models.Rendition)(nil)).Set("schedule_override = ?", bun.NullTime{Time: test.atSecondChannel}).
				Where("publication_id = ? AND social_account_id = ?", post.ID, "account-2").Exec(t.Context())
			require.NoError(t, err)

			approved := f.approve(t, f.sendReview(t, post.ID, "client-1"))

			require.Empty(t, approved.Problem)
			scheduled := f.post(t, post.ID)
			require.Equal(t, models.PublicationStatusScheduled, scheduled.Status)
			require.Equal(t, scheduled.ScheduledAt, approved.ScheduledAt)
			times := queuedDestinationTimes(t, f.srv, post.ID)
			require.Len(t, times, len(test.want))
			for channel, at := range test.want {
				require.True(t, times[channel].Equal(at), "%s goes out at %s, not at %s", channel, times[channel], at)
			}
			require.NoError(t, publicationauth.RequireReview(t.Context(), f.srv.db, post.ID), "the new time does not void the approval")
		})
	}
}

func TestAnApprovedPostThatCannotBeScheduledStaysADraft(t *testing.T) {
	f := newReviewInboxFixture(t)
	post := f.createPost(t, "Its channel is disconnected")
	review := f.sendReview(t, post.ID, "client-1")
	f.connect(t, "account-1", false)

	approved := f.approve(t, review)

	require.Equal(t, approvedPostUnready, approved.Problem)
	require.Empty(t, approved.ScheduledAt)
	draft := f.post(t, post.ID)
	require.Equal(t, models.PublicationStatusDraft, draft.Status)
	require.Equal(t, "approved", draft.ReviewState)
	require.NoError(t, publicationauth.RequireReview(t.Context(), f.srv.db, post.ID), "the approval stands")
	require.Zero(t, f.count(t, (*models.Job)(nil), "scope_id = ?", post.ID))
	require.Equal(t, map[string]string{"Post approved": "It isn't scheduled yet. Open it to schedule or publish it."}, f.authorNotices(t))

	f.connect(t, "account-1", true)
	response := publicationApplicationRequest(t.Context(), t, f.editor, http.MethodPost, "/api/v1/publications/"+post.ID+"/publish-now", map[string]any{"expected_revision": draft.Revision})
	require.Equal(t, http.StatusOK, response.Code, "it may go out at another time than the approved one: %s", response.Body.String())
}

func TestApproveAllTellsWhichPostIsNotScheduled(t *testing.T) {
	f := newReviewInboxFixture(t)
	seedQueueChannels(t, f.srv)
	first := f.sendReview(t, f.createPost(t, "First").ID, "client-1")
	second := f.sendReview(t, f.createPost(t, "Second").ID, "client-1")
	stuck, err := f.h.publicationApplication().Create(t.Context(), "user-1", CreatePublicationBody{WorkspaceID: "ws-1", SourceText: "Stuck", SocialAccountIDs: []string{"account-2"}})
	require.NoError(t, err)
	third := f.sendReview(t, stuck.ID, "client-1")
	f.connect(t, "account-2", false)

	body := f.approveAll(t, f.client, first, second, third)

	require.Equal(t, map[string]string{first.ID: "approved", second.ID: "approved", third.ID: "approved"}, outcomesByReview(body))
	problems := map[string]string{}
	for _, result := range body.Results {
		problems[result.ReviewID] = result.Review.Problem
	}
	require.Equal(t, map[string]string{first.ID: "", second.ID: "", third.ID: approvedPostUnready}, problems)
	require.Equal(t, map[string]string{
		"Acme Client approved 2 posts": "They're scheduled and go out by themselves.",
		"Post approved":                "It isn't scheduled yet. Open it to schedule or publish it.",
	}, f.authorNotices(t))
}

func TestApproveAllOfOnePostReadsLikeOneApproval(t *testing.T) {
	f := newReviewInboxFixture(t)
	review := f.sendReview(t, f.createPost(t, "Alone in the list").ID, "client-1")

	f.approveAll(t, f.client, review)

	require.Equal(t, map[string]string{"Post approved": "It's scheduled and goes out by itself."}, f.authorNotices(t))
}

func TestAServerFaultUndoesTheApproval(t *testing.T) {
	f := newReviewInboxFixture(t)
	post := f.createPost(t, "Nothing half done")
	review := f.sendReview(t, post.ID, "client-1")
	_, err := f.srv.db.ExecContext(t.Context(), "ALTER TABLE jobs ADD CONSTRAINT out_of_order CHECK (false) NOT VALID")
	require.NoError(t, err)

	response := f.decide(t, review)

	require.Equal(t, http.StatusInternalServerError, response.Code, response.Body.String())
	require.Equal(t, "pending", f.post(t, post.ID).ReviewState)
	require.Zero(t, f.count(t, (*models.PublicationReview)(nil), "decision <> ''"))
}
