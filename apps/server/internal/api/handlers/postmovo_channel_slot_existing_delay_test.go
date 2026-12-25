package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humaecho"
	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/models"
)

func TestQueueUsesPersistedDelayOfExistingPosts(t *testing.T) {
	for _, tc := range []struct {
		name                               string
		oldDelay, workspaceDelay, newDelay int
		explicit                           bool
		gap                                time.Duration
		shouldSkip                         bool
	}{
		{"inherited neighbor ten minutes and explicit zero", 10, 10, 0, true, 5 * time.Minute, true},
		{"inherited neighbor zero and explicit ten", 0, 0, 10, true, 15 * time.Minute, false},
		{"workspace changed after neighbor was scheduled", 10, 0, 0, false, 5 * time.Minute, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := t.Context()
			srv := newMCPTestServer(t)
			_, err := srv.db.NewUpdate().Model((*models.Workspace)(nil)).Set("timezone = ?", "UTC").Set("random_delay_minutes = ?", tc.oldDelay).Where("id = ?", "ws-1").Exec(ctx)
			require.NoError(t, err)
			now := time.Now().UTC()
			first := now.Add(3 * time.Hour).Truncate(time.Minute)
			middle, later := first.Add(tc.gap), first.Add(45*time.Minute)
			for i, at := range []time.Time{first, middle, later} {
				_, err := srv.db.NewInsert().Model(&models.PostingSchedule{
					ID: []string{"first", "middle", "later"}[i], WorkspaceID: "ws-1", SocialAccountID: "account-1", DayOfWeek: int(at.Weekday()), UTCHour: at.Hour(), UTCMinute: at.Minute(), IsActive: true, CreatedAt: now,
				}).Exec(ctx)
				require.NoError(t, err)
			}
			existing, revision := queueTestPost(t, srv, "old-inherited", "account-1")
			mcpRequireToolSuccess(t, srv, "queue-old", "add_post_to_queue", map[string]any{"post_id": existing, "expected_revision": revision})
			var old models.Publication
			require.NoError(t, srv.db.NewSelect().Model(&old).Where("id = ?", existing).Scan(ctx))
			require.False(t, old.RandomDelayExplicit)
			require.Equal(t, tc.oldDelay, old.RandomDelayMinutes, "effective inherited delay is persisted when scheduling")
			require.True(t, queuedDestinationTimes(t, srv, existing)["account-1"].Equal(first))
			_, err = srv.db.NewUpdate().Model((*models.Workspace)(nil)).Set("random_delay_minutes = ?", tc.workspaceDelay).Where("id = ?", "ws-1").Exec(ctx)
			require.NoError(t, err)
			args := map[string]any{"workspace_id": "ws-1", "content_profile": "short_text", "source_text": "New draft", "social_account_ids": []string{"account-1"}, "variants": []any{map[string]any{"social_account_id": "account-1", "body": "New draft"}}}
			if tc.explicit {
				args["random_delay_minutes"] = tc.newDelay
			}
			created := mcpRequireToolSuccess(t, srv, "new-draft", "create_post", args)
			post := created["structuredContent"].(map[string]any)["post"].(map[string]any)
			postID, rev := post["id"].(string), int(post["revision"].(float64))
			var draft models.Publication
			require.NoError(t, srv.db.NewSelect().Model(&draft).Where("id = ?", postID).Scan(ctx))
			require.Equal(t, tc.explicit, draft.RandomDelayExplicit)
			require.Equal(t, tc.newDelay, draft.RandomDelayMinutes)

			api := humaecho.NewV4WithGroup(srv.echo, srv.echo.Group("/api/v1"), huma.DefaultConfig("Test", "1.0.0"))
			NewPostingScheduleHandler(srv.db, testAuthenticator{}).RegisterChannelFreeSlots(api)
			query := url.Values{"workspace_id": {"ws-1"}, "from": {now.Format(time.RFC3339)}, "to": {now.AddDate(0, 0, 2).Format(time.RFC3339)}, "account_ids": {"account-1"}, "publication_id": {postID}, "per_channel": {"1"}}
			req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/api/v1/posting-schedules/channel-free-slots?"+query.Encode(), nil)
			req.Header.Set("Authorization", "Bearer web-token")
			rec := httptest.NewRecorder()
			srv.echo.ServeHTTP(rec, req)
			require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
			var out struct {
				Items []ChannelFreeSlot `json:"items"`
			}
			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &out))
			require.Len(t, out.Items, 1)
			want := middle
			if tc.shouldSkip {
				want = later
			}
			mcpRequireToolSuccess(t, srv, "queue-new", "add_post_to_queue", map[string]any{"post_id": postID, "expected_revision": rev})
			actual := queuedDestinationTimes(t, srv, postID)["account-1"]
			t.Logf("existing persisted delay=%d, new delay=%d, middle=%s, expected=%s, free=%s, queued=%s", old.RandomDelayMinutes, tc.newDelay, middle, want, out.Items[0].At, actual)
			require.Equal(t, want.Format(time.RFC3339), out.Items[0].At, "HTTP free-slot suggestion must respect both independent delay windows")
			require.True(t, want.Equal(actual), "queue uses the intended slot: got %s, want %s", actual, want)
		})
	}
}

// The same plan may reserve multiple slots. Its in-memory reservations have
// not been persisted yet, but must still block their full delay windows.
func TestQueueSlotReservationKeepsNewDelay(t *testing.T) {
	srv := newMCPTestServer(t)
	ctx := t.Context()
	now := time.Now().UTC()
	reserved := now.Add(3 * time.Hour).Truncate(time.Minute)
	middle, later := reserved.Add(15*time.Minute), reserved.Add(45*time.Minute)
	for i, at := range []time.Time{middle, later} {
		_, err := srv.db.NewInsert().Model(&models.PostingSchedule{
			ID: []string{"middle-reserved", "later-reserved"}[i], WorkspaceID: "ws-1", SocialAccountID: "account-1", DayOfWeek: int(at.Weekday()), UTCHour: at.Hour(), UTCMinute: at.Minute(), IsActive: true, CreatedAt: now,
		}).Exec(ctx)
		require.NoError(t, err)
	}
	_, got, _, err := loadChannelNextSlot(ctx, srv.db, "ws-1", "account-1", now, time.UTC, 10, []time.Time{reserved})
	require.NoError(t, err)
	require.True(t, got.Equal(later), "reservation with two ten-minute windows must skip the 15-minute gap: %s", got)
}
