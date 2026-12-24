package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/publicationauth"
)

// plannedChannels checks the waiting job as the worker does before it sends
// anything, and returns the channels it sends to.
func plannedChannels(t *testing.T, db *bun.DB, postID string) []string {
	t.Helper()
	var jobs []models.Job
	require.NoError(t, db.NewSelect().Model(&jobs).
		Where("payload::jsonb->>'publication_id' = ? AND status = 'pending'", postID).Scan(t.Context()))
	require.Len(t, jobs, 1)
	var plan struct {
		BatchID string    `json:"authorization_batch_id"`
		At      time.Time `json:"authorization_scheduled_at"`
	}
	require.NoError(t, json.Unmarshal([]byte(jobs[0].Payload), &plan))
	receipts, err := publicationauth.ValidateBatch(t.Context(), db, publicationauth.ValidateInput{
		BatchID: plan.BatchID, PublicationID: postID, JobID: jobs[0].ID, Action: publicationauth.ActionPublish, ScheduledAt: plan.At,
	})
	require.NoError(t, err)
	channels := make([]string, 0, len(receipts))
	for _, receipt := range receipts {
		channels = append(channels, receipt.SocialAccountID)
	}
	return channels
}

func (test *youTubeApproval) planFits() []string {
	test.Helper()
	return plannedChannels(test.T, test.srv.db, test.postID)
}

func (test *youTubeApproval) takeOut(channel string) {
	test.Helper()
	query := fmt.Sprintf("?confirm=true&expected_revision=%d", test.post().Revision)
	response := test.request(programToken, http.MethodDelete, "/renditions/"+channel+query, nil)
	require.Equal(test, http.StatusOK, response.Code, response.Body.String())
}

func TestAPlannedPostGoesOutAfterOneChannelChanged(t *testing.T) {
	t.Parallel()
	test := newYouTubeApproval(t)
	test.do(programToken, http.MethodPost, "/schedule", nil)
	test.do(personToken, http.MethodPost, approveVideo, nil)
	require.ElementsMatch(t, []string{"account-1", "account-yt"}, test.planFits())

	test.do(programToken, http.MethodPut, "/renditions", map[string]any{"renditions": []map[string]any{
		{"social_account_id": "account-1", "body": "Another text for X"},
	}})
	require.ElementsMatch(t, []string{"account-1", "account-yt"}, test.planFits())
	require.False(t, test.waits(), "the video itself did not change")

	test.do(programToken, http.MethodPut, "/renditions", map[string]any{"renditions": []map[string]any{
		{"social_account_id": "account-yt", "title": "Another title", "settings": map[string]any{"privacy": "private", "category_id": "22"}},
	}})
	require.ElementsMatch(t, []string{"account-1", "account-yt"}, test.planFits())
	require.True(t, test.waits(), "a new version of the video needs a new approval")

	test.takeOut("account-yt")
	require.Equal(t, []string{"account-1"}, test.planFits())
	require.True(t, test.at.Equal(pendingRunAts(t, test.srv, test.postID)[0]), "it keeps its time")

	// With no channel left there is nothing to send.
	test.takeOut("account-1")
	require.Empty(t, pendingRunAts(t, test.srv, test.postID))
	require.Equal(t, models.PublicationStatusDraft, test.post().Status)
}

func TestAPostIsOutOnceItsLastWaitingChannelIsTakenOut(t *testing.T) {
	t.Parallel()
	test := newYouTubeApproval(t)
	test.do(programToken, http.MethodPost, "/schedule", nil)
	_, err := test.srv.db.NewUpdate().Model((*models.Rendition)(nil)).Set("status = ?", models.RenditionStatusPublished).
		Where("publication_id = ? AND social_account_id = 'account-1'", test.postID).Exec(t.Context())
	require.NoError(t, err)

	test.takeOut("account-yt")
	require.Empty(t, pendingRunAts(t, test.srv, test.postID))
	require.Equal(t, models.PublicationStatusPublished, test.post().Status)
}
