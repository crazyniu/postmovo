package handlers

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/entitlements"
)

// seedQueueChannels gives ws-1 a second channel and daily slots: account-1
// owns 09:00, and the workspace default (used by account-2) is 15:00.
func seedQueueChannels(t *testing.T, srv *mcpTestServer) {
	t.Helper()
	_, err := srv.db.NewInsert().Model(&models.SocialAccount{
		ID: "account-2", WorkspaceID: "ws-1", Platform: "x", AccountID: "x-2",
		AccountUsername: "queue", Slug: "x-queue", AccessTokenEnc: []byte("token"), IsActive: true,
		CreatedAt: time.Date(2026, 6, 30, 15, 0, 0, 0, time.UTC),
	}).Exec(t.Context())
	require.NoError(t, err)
	ensurePermissiveProviderReadinessFixture(t, srv.db)
	slots := make([]models.PostingSchedule, 0, 14)
	for day := range 7 {
		slots = append(slots,
			models.PostingSchedule{ID: "own-" + string(rune('a'+day)), WorkspaceID: "ws-1", SocialAccountID: "account-1", UTCHour: 9, DayOfWeek: day, IsActive: true},
			models.PostingSchedule{ID: "default-" + string(rune('a'+day)), WorkspaceID: "ws-1", UTCHour: 15, DayOfWeek: day, IsActive: true},
		)
	}
	_, err = srv.db.NewInsert().Model(&slots).Exec(t.Context())
	require.NoError(t, err)
}

func queueTestPost(t *testing.T, srv *mcpTestServer, id string, accounts ...string) (string, int) {
	t.Helper()
	variants := make([]any, 0, len(accounts))
	for _, account := range accounts {
		variants = append(variants, map[string]any{"social_account_id": account, "body": "Queued update"})
	}
	created := mcpRequireToolSuccess(t, srv, id, "create_post", map[string]any{
		"workspace_id": "ws-1", "content_profile": "short_text", "source_text": "Queued update",
		"social_account_ids": accounts, "variants": variants,
	})
	post := created["structuredContent"].(map[string]any)["post"].(map[string]any)
	return post["id"].(string), int(post["revision"].(float64))
}

func nextDaily(now time.Time, hour int) time.Time {
	at := time.Date(now.Year(), now.Month(), now.Day(), hour, 0, 0, 0, time.UTC)
	if !at.After(now) {
		at = at.AddDate(0, 0, 1)
	}
	return at
}

type queuedDestinationRow struct {
	SocialAccountID string    `bun:"social_account_id"`
	At              time.Time `bun:"at"`
}

func queuedDestinationTimes(t *testing.T, srv *mcpTestServer, publicationID string) map[string]time.Time {
	t.Helper()
	var rows []queuedDestinationRow
	require.NoError(t, srv.db.NewSelect().TableExpr("renditions AS r").
		Join("JOIN publications AS p ON p.id = r.publication_id").
		ColumnExpr("r.social_account_id, COALESCE(r.schedule_override, p.scheduled_at) AS at").
		Where("p.id = ?", publicationID).Scan(t.Context(), &rows))
	out := map[string]time.Time{}
	for _, row := range rows {
		out[row.SocialAccountID] = row.At.UTC()
	}
	return out
}

func TestQueueGivesEachChannelItsOwnNextSlot(t *testing.T) {
	t.Parallel()
	srv := newMCPTestServer(t)
	seedQueueChannels(t, srv)
	now := time.Now().UTC()
	own, fallback := nextDaily(now, 9), nextDaily(now, 15)

	postID, revision := queueTestPost(t, srv, "queue-create", "account-1", "account-2")
	queued := mcpRequireToolSuccess(t, srv, "queue", "add_post_to_queue", map[string]any{"post_id": postID, "expected_revision": revision})
	post := queued["structuredContent"].(map[string]any)["post"].(map[string]any)
	require.Equal(t, "scheduled", post["status"])
	require.NotEmpty(t, queued["structuredContent"].(map[string]any)["job_id"])

	times := queuedDestinationTimes(t, srv, postID)
	require.Len(t, times, 2)
	require.True(t, times["account-1"].Equal(own), "account-1 uses its own slot: %s", times["account-1"])
	require.True(t, times["account-2"].Equal(fallback), "account-2 uses the workspace default slot: %s", times["account-2"])

	// Each destination runs at its own time.
	var runAts []time.Time
	require.NoError(t, srv.db.NewSelect().TableExpr("jobs").ColumnExpr("run_at").
		Where("payload::jsonb->>'publication_id' = ?", postID).Where("status = ?", "pending").
		Order("run_at ASC").Scan(t.Context(), &runAts))
	require.Len(t, runAts, 2)
	require.True(t, runAts[0].Equal(times["account-1"]) || runAts[0].Equal(times["account-2"]))
	require.False(t, runAts[0].Equal(runAts[1]))

	// The next post in account-1 skips the taken slot, and only drafts queue.
	nextID, nextRevision := queueTestPost(t, srv, "queue-next", "account-1")
	mcpRequireToolSuccess(t, srv, "queue-next-add", "add_post_to_queue", map[string]any{"post_id": nextID, "expected_revision": nextRevision})
	require.True(t, queuedDestinationTimes(t, srv, nextID)["account-1"].Equal(own.AddDate(0, 0, 1)))

	again := mcpCallToolResult(t, srv, "queue-again", "add_post_to_queue", map[string]any{"post_id": postID, "expected_revision": int(post["revision"].(float64))})
	require.Equal(t, true, again["result"].(map[string]any)["isError"], again)

	suggested := mcpRequireToolSuccess(t, srv, "slot", "suggest_next_slot", map[string]any{"workspace_id": "ws-1", "account_id": "account-1"})
	slotTime, err := time.Parse(time.RFC3339, suggested["structuredContent"].(map[string]any)["suggestion"].(map[string]any)["slot_time_utc"].(string))
	require.NoError(t, err)
	require.True(t, slotTime.Equal(own.AddDate(0, 0, 2)), "suggest_next_slot follows the channel's queue: %s", slotTime)
}

func TestChannelSlotsStayOutOfTheWorkspaceSchedule(t *testing.T) {
	t.Parallel()
	srv := newWorkspaceTestServer(t, entitlements.NewSelfHostedService())
	seedWorkspaceUserAndMember(t, srv.db, "user-1", "user@example.com", models.WorkspaceRoleAdmin)
	_, err := srv.db.NewInsert().Model(&models.SocialAccount{
		ID: "channel-1", WorkspaceID: "ws-1", Platform: "x", AccountID: "x-queue", Slug: "x-queue", AccessTokenEnc: []byte("token"), IsActive: true,
	}).Exec(t.Context())
	require.NoError(t, err)
	handler := NewPostingScheduleHandler(srv.db, testAuthenticator{})
	handler.ListSchedules(srv.api)
	handler.CreateSchedule(srv.api)
	handler.SuggestSchedule(srv.api)

	created := srv.postJSON(t, "/api/v1/posting-schedules", map[string]any{"workspace_id": "ws-1", "social_account_id": "channel-1", "utc_hour": 9, "utc_minute": 0, "day_of_week": 1}, "web-token")
	require.Equal(t, http.StatusOK, created.Code, created.Body.String())
	foreign := srv.postJSON(t, "/api/v1/posting-schedules", map[string]any{"workspace_id": "ws-1", "social_account_id": "account-other-workspace", "utc_hour": 9, "utc_minute": 0, "day_of_week": 1}, "web-token")
	require.Equal(t, http.StatusBadRequest, foreign.Code, foreign.Body.String())

	// Replacing the workspace schedule leaves the channel's slot alone.
	replaced := srv.postJSON(t, "/api/v1/posting-schedules/suggest", map[string]any{"workspace_id": "ws-1", "posts_per_day": 1, "replace": true}, "web-token")
	require.Equal(t, http.StatusOK, replaced.Code, replaced.Body.String())

	workspace := srv.getJSON(t, "/api/v1/posting-schedules?workspace_id=ws-1", "web-token")
	require.Equal(t, http.StatusOK, workspace.Code, workspace.Body.String())
	require.NotContains(t, workspace.Body.String(), "channel-1")
	require.Contains(t, workspace.Body.String(), `"utc_hour":10`)
	channel := srv.getJSON(t, "/api/v1/posting-schedules?workspace_id=ws-1&social_account_id=channel-1", "web-token")
	require.Equal(t, http.StatusOK, channel.Code, channel.Body.String())
	require.Contains(t, channel.Body.String(), `"social_account_id":"channel-1"`)
	require.NotContains(t, channel.Body.String(), `"utc_hour":10`)
}
