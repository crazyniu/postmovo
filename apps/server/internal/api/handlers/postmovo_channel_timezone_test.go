package handlers

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/entitlements"
)

func TestChannelTimezoneMovesItsQueueSlots(t *testing.T) {
	t.Parallel()
	srv := newMCPTestServer(t)
	seedQueueChannels(t, srv)
	_, err := srv.db.NewInsert().Model(&models.ChannelQueueSetting{SocialAccountID: "account-1", Timezone: "Asia/Tokyo"}).Exec(t.Context())
	require.NoError(t, err)
	tokyo, err := time.LoadLocation("Asia/Tokyo")
	require.NoError(t, err)

	// account-1 posts at 09:00 Tokyo time; account-2 keeps the workspace's 15:00 UTC.
	nowTokyo := time.Now().In(tokyo)
	own := time.Date(nowTokyo.Year(), nowTokyo.Month(), nowTokyo.Day(), 9, 0, 0, 0, tokyo)
	if !own.After(nowTokyo) {
		own = own.AddDate(0, 0, 1)
	}
	fallback := nextDaily(time.Now().UTC(), 15)

	postID, revision := queueTestPost(t, srv, "tz-create", "account-1", "account-2")
	mcpRequireToolSuccess(t, srv, "tz-queue", "add_post_to_queue", map[string]any{"post_id": postID, "expected_revision": revision})
	times := queuedDestinationTimes(t, srv, postID)
	require.True(t, times["account-1"].Equal(own), "account-1 posts at 09:00 Tokyo: %s", times["account-1"])
	require.True(t, times["account-2"].Equal(fallback), "account-2 follows the workspace zone: %s", times["account-2"])

	suggested := mcpRequireToolSuccess(t, srv, "tz-slot", "suggest_next_slot", map[string]any{"workspace_id": "ws-1", "account_id": "account-1"})
	slotTime, err := time.Parse(time.RFC3339, suggested["structuredContent"].(map[string]any)["suggestion"].(map[string]any)["slot_time_utc"].(string))
	require.NoError(t, err)
	require.True(t, slotTime.Equal(own.AddDate(0, 0, 1)), "suggest_next_slot reads the channel zone: %s", slotTime)
}

func TestChannelQueueSettingsSetAndClearTheZone(t *testing.T) {
	t.Parallel()
	srv := newWorkspaceTestServer(t, entitlements.NewSelfHostedService())
	seedWorkspaceUserAndMember(t, srv.db, "user-1", "user@example.com", models.WorkspaceRoleAdmin)
	_, err := srv.db.NewInsert().Model(&models.SocialAccount{
		ID: "channel-1", WorkspaceID: "ws-1", Platform: "x", AccountID: "x-tz", Slug: "x-tz", AccessTokenEnc: []byte("token"), IsActive: true,
	}).Exec(t.Context())
	require.NoError(t, err)
	NewPostingScheduleHandler(srv.db, testAuthenticator{}).RegisterChannelQueueSettings(srv.api)

	read := func(code int, rec interface {
		Result() *http.Response
	}) ChannelQueueSettings {
		t.Helper()
		res := rec.Result()
		defer func() { require.NoError(t, res.Body.Close()) }()
		require.Equal(t, code, res.StatusCode)
		var out ChannelQueueSettings
		if code == http.StatusOK {
			require.NoError(t, json.NewDecoder(res.Body).Decode(&out))
		}
		return out
	}
	const path = "/api/v1/posting-schedules/channel-settings"

	initial := read(http.StatusOK, srv.getJSON(t, path+"?workspace_id=ws-1&social_account_id=channel-1", "web-token"))
	require.Empty(t, initial.Timezone)
	require.Equal(t, initial.WorkspaceTimezone, initial.EffectiveTimezone)

	set := read(http.StatusOK, srv.patchJSON(t, path, map[string]any{"workspace_id": "ws-1", "social_account_id": "channel-1", "timezone": "Asia/Tokyo"}, "web-token"))
	require.Equal(t, "Asia/Tokyo", set.Timezone)
	require.Equal(t, "Asia/Tokyo", set.EffectiveTimezone)

	read(http.StatusBadRequest, srv.patchJSON(t, path, map[string]any{"workspace_id": "ws-1", "social_account_id": "channel-1", "timezone": "Mars/Base"}, "web-token"))
	read(http.StatusBadRequest, srv.patchJSON(t, path, map[string]any{"workspace_id": "ws-1", "social_account_id": "account-other-workspace", "timezone": "Asia/Tokyo"}, "web-token"))

	cleared := read(http.StatusOK, srv.patchJSON(t, path, map[string]any{"workspace_id": "ws-1", "social_account_id": "channel-1", "timezone": ""}, "web-token"))
	require.Empty(t, cleared.Timezone)
	require.Equal(t, cleared.WorkspaceTimezone, cleared.EffectiveTimezone)
	count, err := srv.db.NewSelect().Model((*models.ChannelQueueSetting)(nil)).Count(t.Context())
	require.NoError(t, err)
	require.Zero(t, count)
}
