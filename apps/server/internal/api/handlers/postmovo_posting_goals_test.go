package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/entitlements"
)

func TestPostingGoalsCountTheWeeksSentPosts(t *testing.T) {
	t.Parallel()
	srv := newWorkspaceTestServer(t, entitlements.NewSelfHostedService())
	seedWorkspaceUserAndMember(t, srv.db, "user-1", "user@example.com", models.WorkspaceRoleAdmin)
	accounts := []models.SocialAccount{
		{ID: "channel-1", WorkspaceID: "ws-1", Platform: "youtube", AccountID: "yt-1", Slug: "yt-1", AccessTokenEnc: []byte("token"), IsActive: true},
		{ID: "channel-2", WorkspaceID: "ws-1", Platform: "youtube", AccountID: "yt-2", Slug: "yt-2", AccessTokenEnc: []byte("token"), IsActive: true},
	}
	_, err := srv.db.NewInsert().Model(&accounts).Exec(t.Context())
	require.NoError(t, err)
	week := time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC)
	posts := []models.Publication{
		{ID: "sent", WorkspaceID: "ws-1", CreatedByID: "user-1", SourceContent: "Sent", Status: models.PublicationStatusPublished, ScheduledAt: week.Add(time.Hour), ActualRunAt: week.Add(2 * time.Hour)},
		{ID: "last-week", WorkspaceID: "ws-1", CreatedByID: "user-1", SourceContent: "Old", Status: models.PublicationStatusPublished, ActualRunAt: week.Add(-time.Hour)},
		{ID: "queued", WorkspaceID: "ws-1", CreatedByID: "user-1", SourceContent: "Queued", Status: models.PublicationStatusScheduled, ScheduledAt: week.Add(48 * time.Hour)},
	}
	_, err = srv.db.NewInsert().Model(&posts).Exec(t.Context())
	require.NoError(t, err)
	variants := []models.Rendition{
		{ID: "r-sent", PublicationID: "sent", SocialAccountID: "channel-1", TargetKey: "a", Platform: "youtube", Profile: "video", Status: models.RenditionStatusPublished},
		{ID: "r-old", PublicationID: "last-week", SocialAccountID: "channel-1", TargetKey: "a", Platform: "youtube", Profile: "video", Status: models.RenditionStatusPublished},
		{ID: "r-queued", PublicationID: "queued", SocialAccountID: "channel-1", TargetKey: "a", Platform: "youtube", Profile: "video", Status: models.RenditionStatusScheduled},
	}
	_, err = srv.db.NewInsert().Model(&variants).Exec(t.Context())
	require.NoError(t, err)
	NewPostingScheduleHandler(srv.db, testAuthenticator{}).RegisterPostingGoals(srv.api)

	setGoal := func(accountID string, weekly int) int {
		var payload bytes.Buffer
		require.NoError(t, json.NewEncoder(&payload).Encode(map[string]int{"weekly_posts": weekly}))
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPut, "/api/v1/accounts/"+accountID+"/posting-goal", &payload)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer web-token")
		rec := httptest.NewRecorder()
		srv.echo.ServeHTTP(rec, req)
		return rec.Code
	}
	goals := func() []PostingGoal {
		query := url.Values{"workspace_id": {"ws-1"}, "from": {week.Format(time.RFC3339)}, "before": {week.AddDate(0, 0, 7).Format(time.RFC3339)}}
		res := srv.getJSON(t, "/api/v1/posting-schedules/posting-goals?"+query.Encode(), "web-token").Result()
		defer func() { require.NoError(t, res.Body.Close()) }()
		require.Equal(t, http.StatusOK, res.StatusCode)
		var out struct {
			Items []PostingGoal `json:"items"`
		}
		require.NoError(t, json.NewDecoder(res.Body).Decode(&out))
		return out.Items
	}

	require.Empty(t, goals())
	require.Equal(t, http.StatusOK, setGoal("channel-1", 3))
	require.Equal(t, http.StatusOK, setGoal("channel-1", 4))
	// Only the post that went out this week counts; queued and older ones do not.
	require.Equal(t, []PostingGoal{{SocialAccountID: "channel-1", WeeklyPosts: 4, Sent: 1}}, goals())

	require.Equal(t, http.StatusUnprocessableEntity, setGoal("channel-1", 101))
	require.Equal(t, http.StatusNotFound, setGoal("missing", 3))
	require.Equal(t, http.StatusOK, setGoal("channel-1", 0))
	require.Empty(t, goals())
}
