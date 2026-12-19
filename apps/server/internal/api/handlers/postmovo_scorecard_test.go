package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/entitlements"
)

func TestScorecardCountsStreakGoalAndCommentScore(t *testing.T) {
	t.Parallel()
	srv := newWorkspaceTestServer(t, entitlements.NewSelfHostedService())
	seedWorkspaceUserAndMember(t, srv.db, "user-1", "user@example.com", models.WorkspaceRoleAdmin)
	ctx := t.Context()
	accounts := []models.SocialAccount{
		{ID: "channel-1", WorkspaceID: "ws-1", Platform: "youtube", AccountID: "yt-1", Slug: "yt-1", AccessTokenEnc: []byte("token"), IsActive: true},
		{ID: "channel-2", WorkspaceID: "ws-1", Platform: "tiktok", AccountID: "tt-1", Slug: "tt-1", AccessTokenEnc: []byte("token"), IsActive: true},
	}
	_, err := srv.db.NewInsert().Model(&accounts).Exec(ctx)
	require.NoError(t, err)
	goals := []models.ChannelPostingGoal{
		{SocialAccountID: "channel-1", WorkspaceID: "ws-1", WeeklyPosts: 4, UpdatedByID: "user-1"},
		{SocialAccountID: "channel-2", WorkspaceID: "ws-1", WeeklyPosts: 2, UpdatedByID: "user-1"},
	}
	_, err = srv.db.NewInsert().Model(&goals).Exec(ctx)
	require.NoError(t, err)

	// Wednesday 20:00 in Taipei; its week starts Monday, December 14.
	taipei, err := time.LoadLocation("Asia/Taipei")
	require.NoError(t, err)
	now := time.Date(2026, 12, 16, 20, 0, 0, 0, taipei)
	monday := time.Date(2026, 12, 14, 0, 0, 0, 0, taipei)
	// Sent this week, last week and the week before; none three weeks ago, one four weeks ago.
	// This week's post went out Monday 02:00 in Taipei, still Sunday in UTC.
	sentAt := []time.Time{monday.Add(2 * time.Hour), monday.Add(-time.Hour), monday.AddDate(0, 0, -10), monday.AddDate(0, 0, -26)}
	for index, at := range sentAt {
		id := fmt.Sprintf("sent-%d", index)
		_, err := srv.db.NewInsert().Model(&models.Publication{ID: id, WorkspaceID: "ws-1", CreatedByID: "user-1", SourceContent: "Sent", Status: models.PublicationStatusPublished, ScheduledAt: at, ActualRunAt: at}).Exec(ctx)
		require.NoError(t, err)
		_, err = srv.db.NewInsert().Model(&models.Rendition{ID: "r-" + id, PublicationID: id, SocialAccountID: "channel-1", TargetKey: "a", Platform: "youtube", Profile: "video", Status: models.RenditionStatusPublished}).Exec(ctx)
		require.NoError(t, err)
	}

	comment := func(id string, received time.Time, ours bool, replied, read time.Duration) models.EngagementItem {
		item := models.EngagementItem{ID: id, WorkspaceID: "ws-1", SocialAccountID: "channel-1", Platform: "youtube", RemoteID: id, Kind: "comment", Body: "Hi", IsOurs: ours, RemoteCreatedAt: received, LastSeenAt: received}
		if replied > 0 {
			item.RepliedAt = received.Add(replied)
		}
		if read > 0 {
			item.ReadAt = received.Add(read)
		}
		return item
	}
	items := []models.EngagementItem{
		comment("replied", now.Add(-5*time.Hour), false, 2*time.Hour, 0),
		comment("marked", now.Add(-50*time.Hour), false, 0, time.Hour),
		comment("open-1", now.Add(-3*24*time.Hour), false, 0, 0),
		comment("open-2", now.Add(-20*24*time.Hour), false, 0, 0),
		comment("our-reply", now.Add(-4*time.Hour), true, 0, 0),
		comment("earlier", now.Add(-40*24*time.Hour), false, 0, 0),
	}
	_, err = srv.db.NewInsert().Model(&items).Exec(ctx)
	require.NoError(t, err)

	handler := NewScorecardHandler(srv.db, testAuthenticator{})
	handler.now = now.UTC
	handler.RegisterRoutes(srv.api)

	res := srv.getJSON(t, "/api/v1/scorecard?workspace_id=ws-1&time_zone=Asia/Taipei&week_starts_on=1", "web-token").Result()
	defer func() { require.NoError(t, res.Body.Close()) }()
	require.Equal(t, http.StatusOK, res.StatusCode)
	var card GetScorecardOutput
	require.NoError(t, json.NewDecoder(res.Body).Decode(&card.Body))

	require.Equal(t, 3, card.Body.Streak.Weeks)
	require.True(t, card.Body.Streak.OnTrack)
	require.Equal(t, 1, card.Body.Streak.ThisWeek)
	require.Equal(t, []ScorecardWeek{
		{WeekStart: "2026-11-16", Sent: 1}, {WeekStart: "2026-11-23", Sent: 0}, {WeekStart: "2026-11-30", Sent: 1},
		{WeekStart: "2026-12-07", Sent: 1}, {WeekStart: "2026-12-14", Sent: 1},
	}, card.Body.Streak.History)

	require.Equal(t, &ScorecardGoal{Goal: 6, Sent: 1, Percent: 16}, card.Body.PostingGoal)

	score := card.Body.CommentScore
	require.NotNil(t, score)
	require.Equal(t, 4, score.Comments, "our own replies do not count")
	require.Equal(t, 2, score.Answered)
	require.Equal(t, 50, score.ResponseRate)
	require.Equal(t, 120, *score.MedianResponseMinutes)
	require.Equal(t, 1, score.ActiveDays)
	// Half of 50% answered, a quarter of full speed, a quarter of 1 in 7 days.
	require.Equal(t, 54, score.Score)
	// The 30 days before had one unanswered comment: 4.
	require.Equal(t, 50, *score.Delta)

	// Weeks starting on Sunday move the Sunday post into this week.
	sunday := srv.getJSON(t, "/api/v1/scorecard?workspace_id=ws-1&time_zone=Asia/Taipei&week_starts_on=0", "web-token").Result()
	defer func() { require.NoError(t, sunday.Body.Close()) }()
	var sundayCard GetScorecardOutput
	require.NoError(t, json.NewDecoder(sunday.Body).Decode(&sundayCard.Body))
	require.Equal(t, 2, sundayCard.Body.Streak.ThisWeek)
	require.Equal(t, "2026-12-13", sundayCard.Body.Streak.History[4].WeekStart)

	bad := srv.getJSON(t, "/api/v1/scorecard?workspace_id=ws-1&time_zone=Mars/Base", "web-token").Result()
	defer func() { require.NoError(t, bad.Body.Close()) }()
	require.Equal(t, http.StatusBadRequest, bad.StatusCode)
}
