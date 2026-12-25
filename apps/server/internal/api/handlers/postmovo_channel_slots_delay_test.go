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
	"github.com/openpost/backend/internal/models"
	"github.com/stretchr/testify/require"
)

// The composer uses this endpoint, rather than the Add-to-Queue command.
// Both must select a time whose possible random delay stays in the future.
func TestFreeSlotsMatchQueueWithRandomDelay(t *testing.T) {
	for _, tc := range []struct {
		name                      string
		workspaceDelay, postDelay int
		explicit                  bool
		overlap                   bool
		otherWorkspace            bool
	}{
		{"workspace delay must not start in past", 10, 0, false, false, false},
		{"explicit delay must not start in past", 0, 10, true, false, false},
		{"explicit zero remains valid", 10, 0, true, false, false},
		{"neighboring queued post with jitter", 10, 0, false, true, false},
		{"different workspace does not supply delay", 10, 0, false, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := t.Context()
			srv := newMCPTestServer(t)
			_, err := srv.db.NewUpdate().Model((*models.Workspace)(nil)).Set("timezone = ?", "UTC").Set("random_delay_minutes = ?", tc.workspaceDelay).Where("id = ?", "ws-1").Exec(ctx)
			require.NoError(t, err)
			now := time.Now().UTC()
			near := now.Add(5 * time.Minute).Truncate(time.Minute)
			if tc.overlap {
				near = now.Add(3 * time.Hour).Truncate(time.Minute)
			}
			_, err = srv.db.NewInsert().Model(&models.PostingSchedule{ID: "near-slot", WorkspaceID: "ws-1", SocialAccountID: "account-1", DayOfWeek: int(near.Weekday()), UTCHour: near.Hour(), UTCMinute: near.Minute(), IsActive: true, CreatedAt: now}).Exec(ctx)
			require.NoError(t, err)

			postID := ""
			if tc.explicit {
				postID, _ = queueTestPost(t, srv, "explicit-delay", "account-1")
				_, err = srv.db.NewUpdate().Model((*models.Publication)(nil)).Set("random_delay_explicit = true").Set("random_delay_minutes = ?", tc.postDelay).Where("id = ?", postID).Exec(ctx)
				require.NoError(t, err)
			}
			if tc.otherWorkspace {
				other, err := srv.handler.publicationHandler().publicationApplication().Create(ctx, "user-1", CreatePublicationBody{WorkspaceID: "ws-2", SourceText: "Another workspace", SocialAccountIDs: []string{"account-other-workspace"}})
				require.NoError(t, err)
				postID = other.ID
				_, err = srv.db.NewUpdate().Model((*models.Publication)(nil)).Set("random_delay_explicit = true").Set("random_delay_minutes = 0").Where("id = ?", postID).Exec(ctx)
				require.NoError(t, err)
			}
			if tc.overlap {
				waiting, revision := queueTestPost(t, srv, "near-queued", "account-1")
				mcpRequireToolSuccess(t, srv, "near-queue", "add_post_to_queue", map[string]any{"post_id": waiting, "expected_revision": revision})
				_, err = srv.db.NewUpdate().Model((*models.Publication)(nil)).Set("scheduled_at = ?", near.Add(-5*time.Minute)).Where("id = ?", waiting).Exec(ctx)
				require.NoError(t, err)
				_, err = srv.db.NewUpdate().Model((*models.Rendition)(nil)).Set("schedule_override = NULL").Where("publication_id = ?", waiting).Exec(ctx)
				require.NoError(t, err)
			}
			delay := tc.workspaceDelay
			if tc.explicit {
				delay = tc.postDelay
			}
			_, want, _, err := loadChannelNextSlotExcluding(ctx, srv.db, "ws-1", "account-1", postID, now, time.UTC, delay, nil)
			require.NoError(t, err)
			require.False(t, want.IsZero())

			api := humaecho.NewV4WithGroup(srv.echo, srv.echo.Group("/api/v1"), huma.DefaultConfig("Test", "1.0.0"))
			NewPostingScheduleHandler(srv.db, testAuthenticator{}).RegisterChannelFreeSlots(api)
			query := url.Values{"workspace_id": {"ws-1"}, "from": {now.Format(time.RFC3339)}, "to": {now.AddDate(0, 0, 14).Format(time.RFC3339)}, "account_ids": {"account-1"}, "per_channel": {"1"}}
			if postID != "" {
				query.Set("publication_id", postID)
			}
			req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/api/v1/posting-schedules/channel-free-slots?"+query.Encode(), nil)
			req.Header.Set("Authorization", "Bearer web-token")
			rec := httptest.NewRecorder()
			srv.echo.ServeHTTP(rec, req)
			require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
			var body struct {
				Items []ChannelFreeSlot `json:"items"`
			}
			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
			require.Len(t, body.Items, 1)
			t.Logf("free slots=%s, authoritative queue=%s", body.Items[0].At, want.Format(time.RFC3339))
			require.Equal(t, want.Format(time.RFC3339), body.Items[0].At)
		})
	}
}
