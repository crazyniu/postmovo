package handlers

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/capabilities"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/platform"
	analyticsservice "github.com/openpost/backend/internal/services/analytics"
	"github.com/openpost/backend/internal/services/postmovofeeds"
)

type mcpToolCaller struct {
	t   *testing.T
	srv *mcpTestServer
}

func newMCPToolCaller(t *testing.T) mcpToolCaller {
	t.Helper()
	srv := newMCPTestServer(t)
	srv.handler.auth = mcpScopeAuthenticator{"full": {UserID: "user-1", WorkspaceID: "ws-1", Scope: "mcp:full"}}
	return mcpToolCaller{t: t, srv: srv}
}

func (c mcpToolCaller) ok(name string, args map[string]any) map[string]any {
	c.t.Helper()
	args["workspace_id"] = "ws-1"
	return mcpStructuredContent(c.t, mcpCallOperation(c.t, c.srv, "full", name, name, args))
}

func (c mcpToolCaller) failed(name string, args map[string]any, reason string) {
	c.t.Helper()
	args["workspace_id"] = "ws-1"
	_, message := mcpToolFailure(c.t, mcpCallOperation(c.t, c.srv, "full", name, name, args))
	require.Contains(c.t, message, reason, name)
}

func (c mcpToolCaller) post(text string, scheduledAt time.Time) map[string]any {
	c.t.Helper()
	args := map[string]any{"content_profile": "short_text", "source_text": text, "social_account_ids": []any{"account-1"}}
	if !scheduledAt.IsZero() {
		args["scheduled_at"] = scheduledAt.Format(time.RFC3339)
	}
	created := c.ok("create_post", args)["post"].(map[string]any)
	read := mcpCallOperation(c.t, c.srv, "full", "get_post", "get_post", map[string]any{"post_id": created["id"], "detail": "full"})
	return mcpStructuredContent(c.t, read)["post"].(map[string]any)
}

type mcpBoardsAdapter struct{ platform.Adapter }

func (mcpBoardsAdapter) ListDestinationOptions(context.Context, string, platform.DestinationOptionsInput) (map[string][]platform.DestinationOption, error) {
	return map[string][]platform.DestinationOption{"pinterest_boards": {{Value: "1", Label: "Launch board"}, {Value: "2", Label: "Recipes"}}}, nil
}

type mcpFixedToken struct{}

func (mcpFixedToken) GetValidAccessToken(context.Context, string) (string, error) {
	return "token", nil
}

func TestMCPChannelSettingsNameTheKeysAndTheirValues(t *testing.T) {
	t.Parallel()
	c := newMCPToolCaller(t)
	c.failed("get_channel_settings", map[string]any{"account_id": "account-1"}, "unavailable")
	providers := map[string]platform.Adapter{"x": mcpBoardsAdapter{}}
	c.srv.handler.SetChannelSettings(
		NewCapabilityResolverHandler(c.srv.db, testAuthenticator{}, nil, nil),
		NewDestinationOptionsHandler(c.srv.db, testAuthenticator{}, providers, mcpFixedToken{}),
	)

	settings := c.ok("get_channel_settings", map[string]any{"account_id": "account-1"})
	require.Equal(t, "x", settings["platform"])
	require.NotEmpty(t, settings["formats"])
	listed := settings["settings"].([]any)
	keys := make([]string, 0, len(listed))
	for _, setting := range listed {
		keys = append(keys, setting.(map[string]any)["key"].(string))
	}
	require.Contains(t, keys, "reply_settings")
	c.failed("get_channel_settings", map[string]any{"account_id": "account-1", "output_profile": "pinterest.pin"}, "no format")
	c.failed("get_channel_settings", map[string]any{"account_id": "account-other-workspace"}, "no such channel")

	found := c.ok("list_channel_options", map[string]any{"account_id": "account-1", "source": "pinterest_boards", "search": "launch"})
	require.Equal(t, []any{map[string]any{"value": "1", "label": "Launch board"}}, found["options"])
	c.failed("list_channel_options", map[string]any{"account_id": "account-other-workspace", "source": "pinterest_boards"}, "no such channel")
}

func TestMCPPostingTimesAreAddedOnceChangedAndRemoved(t *testing.T) {
	t.Parallel()
	c := newMCPToolCaller(t)
	add := map[string]any{"days": []any{"monday", "friday"}, "time": "09:30"}
	first := c.ok("save_posting_times", add)["times"].([]any)
	require.Len(t, first, 2)
	require.Equal(t, first, c.ok("save_posting_times", add)["times"], "a repeated call adds nothing")
	shared := c.ok("list_posting_times", map[string]any{"account_id": "account-1"})
	require.Equal(t, "workspace", shared["owner"], "a channel without its own times uses the workspace's")
	require.Len(t, shared["times"], 2)
	require.Equal(t, "UTC", shared["timezone"])

	own := c.ok("save_posting_times", map[string]any{"account_id": "account-1", "days": []any{"sunday"}, "time": "18:00"})["times"].([]any)[0].(map[string]any)
	changed := c.ok("save_posting_times", map[string]any{"time_id": own["time_id"], "time": "19:15"})["times"].([]any)[0].(map[string]any)
	require.Equal(t, "sunday", changed["day"])
	require.Equal(t, "19:15", changed["time"])
	c.ok("set_posting_goal", map[string]any{"account_id": "account-1", "weekly_posts": 5})
	channel := c.ok("list_posting_times", map[string]any{"account_id": "account-1"})
	require.Equal(t, "channel", channel["owner"])
	require.Len(t, channel["times"], 1)
	require.Equal(t, []any{map[string]any{"account_id": "account-1", "weekly_posts": 5.0, "sent_last_7_days": 0.0}}, channel["goals"])

	c.failed("save_posting_times", map[string]any{"days": []any{"monday"}}, "days and time")
	c.failed("save_posting_times", map[string]any{"days": []any{"monday"}, "time": "25:00"}, "HH:MM")
	c.failed("save_posting_times", map[string]any{"time_id": "missing", "time": "10:00"}, "not found")
	c.failed("delete_posting_time", map[string]any{"time_id": own["time_id"]}, "confirm=true")
	c.ok("delete_posting_time", map[string]any{"time_id": own["time_id"], "confirm": true})
	require.Equal(t, "workspace", c.ok("list_posting_times", map[string]any{"account_id": "account-1"})["owner"])
}

func TestMCPReschedulesOnlyTheNamedVariants(t *testing.T) {
	t.Parallel()
	c := newMCPToolCaller(t)
	at := time.Now().UTC().Add(48 * time.Hour).Truncate(time.Second)
	post := c.post("Two channels", at)
	variant := post["renditions"].([]any)[0].(map[string]any)["id"]
	later := at.Add(3 * time.Hour)
	moved := c.ok("reschedule_variants", map[string]any{
		"post_id": post["id"], "expected_revision": post["revision"], "variant_ids": []any{variant}, "scheduled_at": later.Format(time.RFC3339),
	})
	require.Greater(t, moved["revision"], post["revision"])
	require.Equal(t, "draft", moved["status"], "moving a draft does not schedule it")
	c.failed("reschedule_variants", map[string]any{
		"post_id": post["id"], "expected_revision": moved["revision"], "variant_ids": []any{variant}, "scheduled_at": "2026-01-01T00:00:00Z",
	}, "future")
}

func TestMCPAsksForApprovalAndNeverApproves(t *testing.T) {
	t.Setenv("OPENPOST_CLIENT_REVIEWS_ENABLED", "true")
	c := newMCPToolCaller(t)
	seedHandlerUsers(t, c.srv.db, "approver-1", "viewer-1")
	_, err := c.srv.db.NewInsert().Model(&[]models.WorkspaceMember{
		{WorkspaceID: "ws-1", UserID: "approver-1", Role: models.WorkspaceRoleApprover, Status: models.WorkspaceMemberStatusActive},
		{WorkspaceID: "ws-1", UserID: "viewer-1", Role: models.WorkspaceRoleViewer, Status: models.WorkspaceMemberStatusActive},
	}).Exec(t.Context())
	require.NoError(t, err)
	post := c.post("Please check this", time.Time{})

	empty := c.ok("list_approvals", map[string]any{})
	require.Empty(t, empty["approvals"])
	require.Len(t, empty["reviewers"], 1, "neither the author nor a viewer can approve")
	require.Equal(t, "approver-1", empty["reviewers"].([]any)[0].(map[string]any)["user_id"])

	request := map[string]any{"post_id": post["id"], "expected_revision": post["revision"], "reviewer_id": "approver-1", "note": "Ready?"}
	asked := c.ok("request_approval", request)
	require.Equal(t, "pending", asked["state"])
	c.failed("request_approval", map[string]any{"post_id": post["id"], "expected_revision": post["revision"], "reviewer_id": "user-1"}, "")
	waiting := c.ok("list_approvals", map[string]any{})["approvals"].([]any)
	require.Len(t, waiting, 1)
	require.Equal(t, "Please check this", waiting[0].(map[string]any)["excerpt"])

	_, err = c.srv.db.NewUpdate().Model((*models.PublicationReview)(nil)).
		Set("decision = 'changes_requested', feedback = 'Add the price', decided_at = ?", time.Now().UTC()).Where("id = ?", asked["review_id"]).Exec(t.Context())
	require.NoError(t, err)
	answer := c.ok("list_approvals", map[string]any{"post_id": post["id"]})["approvals"].([]any)[0].(map[string]any)
	require.Equal(t, "changes_requested", answer["state"])
	require.Equal(t, "Add the price", answer["feedback"])
	require.Empty(t, c.ok("list_approvals", map[string]any{})["approvals"])
	for _, tool := range mcpListedTools(t, c.srv, "/mcp", "full") {
		require.NotContains(t, []string{"approve_post", "decide_approval"}, tool)
	}
}

func TestMCPSavedTextsKeepTheirKind(t *testing.T) {
	t.Parallel()
	c := newMCPToolCaller(t)
	snippet := c.ok("save_saved_text", map[string]any{"kind": "snippet", "title": "Tags", "body": "#launch", "auto_add": true})
	reply := c.ok("save_saved_text", map[string]any{"kind": "reply", "title": "Thanks", "body": "Thank you!"})
	changed := c.ok("save_saved_text", map[string]any{"text_id": snippet["text_id"], "kind": "snippet", "title": "Tags", "body": "#launch #news"})
	require.Equal(t, true, changed["auto_add"], "changing the text leaves the snippet on new posts")
	require.Len(t, c.ok("list_saved_texts", map[string]any{})["texts"], 2)
	replies := c.ok("list_saved_texts", map[string]any{"kind": "reply"})["texts"].([]any)
	require.Equal(t, reply["text_id"], replies[0].(map[string]any)["text_id"])
	c.failed("save_saved_text", map[string]any{"kind": "reply", "title": "No", "body": "x", "auto_add": true}, "snippets only")
	c.failed("delete_saved_text", map[string]any{"kind": "reply", "text_id": snippet["text_id"], "confirm": true}, "not found")
	c.failed("delete_saved_text", map[string]any{"kind": "snippet", "text_id": snippet["text_id"]}, "confirm=true")
	c.ok("delete_saved_text", map[string]any{"kind": "snippet", "text_id": snippet["text_id"], "confirm": true})
}

type mcpFixedFeed struct{}

func (mcpFixedFeed) ReadFeed(context.Context, string) (postmovofeeds.FeedDocument, error) {
	return postmovofeeds.FeedDocument{Title: "News", Items: []postmovofeeds.FeedEntry{{GUID: "1", Title: "Something new", URL: "https://news.example/1"}}}, nil
}

func TestMCPReadsAndFollowsFeeds(t *testing.T) {
	t.Parallel()
	c := newMCPToolCaller(t)
	c.failed("read_feeds", map[string]any{}, "unavailable")
	c.srv.handler.SetFeeds(NewFeedsHandler(c.srv.db, testAuthenticator{}, mcpFixedFeed{}))
	feed := c.ok("follow_feed", map[string]any{"url": "https://news.example/rss"})
	reading := c.ok("read_feeds", map[string]any{})
	require.Equal(t, "News", reading["feeds"].([]any)[0].(map[string]any)["title"])
	require.Equal(t, "Something new", reading["items"].([]any)[0].(map[string]any)["title"])
	c.failed("unfollow_feed", map[string]any{"feed_id": feed["id"]}, "confirm=true")
	c.ok("unfollow_feed", map[string]any{"feed_id": feed["id"], "confirm": true})
	require.Empty(t, c.ok("read_feeds", map[string]any{})["feeds"])
}

func TestMCPRefreshesNumbersAndReadsReplies(t *testing.T) {
	t.Parallel()
	c := newMCPToolCaller(t)
	c.srv.handler.SetAnalytics(NewAnalyticsHandler(c.srv.db, testAuthenticator{}, analyticsservice.NewService(c.srv.db, nil)))
	require.Contains(t, c.ok("refresh_analytics", map[string]any{}), "queued")
	c.failed("refresh_analytics", map[string]any{"post_id": "missing"}, "not found")
	require.Contains(t, c.ok("get_reply_analytics", map[string]any{"days": 7}), "total")

	media := models.MediaAttachment{ID: "trashed", WorkspaceID: "ws-1", FilePath: "a.png", MimeType: "image/png", Size: 10, ProcessingStatus: "ready", TrashedAt: time.Now().UTC()}
	_, err := c.srv.db.NewInsert().Model(&media).Exec(t.Context())
	require.NoError(t, err)
	require.Equal(t, true, c.ok("restore_media", map[string]any{"media_id": "trashed"})["restored"])
	c.failed("restore_media", map[string]any{"media_id": "missing"}, "no such media")
}

func TestMCPChannelSettingsPreservesConditionalRules(t *testing.T) {
	t.Parallel()
	capability, found := capabilities.Find(capabilities.ProviderTikTok, models.ContentProfileShortVideo)
	require.True(t, found)
	resolved := ResolvedAccountCapability{
		AccountID: "account-tiktok",
		ResolvedCapability: capabilities.ResolvedCapability{
			Capability:    capability,
			SettingGroups: []capabilities.ResolvedSettingGroup{{Key: "fixture", Settings: capability.Settings}},
		},
	}
	out := mcpSettingsFromCapability(resolved)
	expected := map[string]capabilities.SettingDefinition{}
	for _, setting := range capability.Settings {
		if !setting.Legacy {
			expected[setting.Key] = setting
		}
	}
	require.NotEmpty(t, out.Settings)
	for _, setting := range out.Settings {
		definition, exists := expected[setting.Key]
		require.True(t, exists)
		require.Equal(t, definition.RequiredPolicy, setting.RequiredPolicy)
		require.Equal(t, definition.Conflicts, setting.Conflicts)
		require.Equal(t, definition.DisabledWhen, setting.DisabledWhen)
		require.Equal(t, definition.DisabledReason, setting.DisabledReason)
		require.Equal(t, definition.OptionRules, setting.OptionRules)
		require.Equal(t, definition.RequiresAnyOf, setting.RequiresAnyOf)
		require.Equal(t, definition.RequiresAnyOfMessage, setting.RequiresAnyOfMessage)
		require.Equal(t, definition.Parent, setting.Parent)
	}
	require.NotEmpty(t, out.Notices)
	require.Equal(t, capability.Notices, out.Notices)
	require.Nil(t, validateMCPToolOutput(mcpToolChannelSettings, map[string]any{"structuredContent": out}))
}

// Another save holds the workspace's times and adds Monday. This call has to
// wait for it and then find that Monday, instead of adding a second one.
func TestMCPPostingTimesSavedAtOnceStaySingle(t *testing.T) {
	t.Parallel()
	c := newMCPToolCaller(t)
	other, err := c.srv.db.BeginTx(t.Context(), nil)
	require.NoError(t, err)
	defer func() { _ = other.Rollback() }()
	require.NoError(t, lockPostingTimes(t.Context(), other, "ws-1"))

	done := make(chan struct{})
	go func() {
		defer close(done)
		mcpCallOperation(t, c.srv, "full", "save_posting_times", "save_posting_times", map[string]any{"workspace_id": "ws-1", "days": []any{"monday", "friday"}, "time": "09:30"})
	}()
	require.Eventually(t, func() bool {
		select {
		case <-done:
			return true
		default:
		}
		waiting, err := c.srv.db.NewSelect().TableExpr("pg_locks").
			Where("locktype = 'advisory' AND NOT granted AND database = (SELECT oid FROM pg_database WHERE datname = current_database())").Exists(t.Context())
		return err == nil && waiting
	}, 10*time.Second, 10*time.Millisecond)
	_, err = other.NewInsert().Model(&models.PostingSchedule{ID: "monday-first", WorkspaceID: "ws-1", DayOfWeek: 1, UTCHour: 9, UTCMinute: 30, IsActive: true, CreatedAt: time.Now().UTC()}).Exec(t.Context())
	require.NoError(t, err)
	require.NoError(t, other.Commit())
	<-done

	times := c.ok("list_posting_times", map[string]any{})["times"].([]any)
	require.Len(t, times, 2)
	require.Equal(t, "monday-first", times[0].(map[string]any)["time_id"])
}

func TestMCPApprovalsReadPageByPage(t *testing.T) {
	t.Setenv("OPENPOST_CLIENT_REVIEWS_ENABLED", "true")
	c := newMCPToolCaller(t)
	seedHandlerUsers(t, c.srv.db, "approver-1")
	_, err := c.srv.db.NewInsert().Model(&models.WorkspaceMember{WorkspaceID: "ws-1", UserID: "approver-1", Role: models.WorkspaceRoleApprover, Status: models.WorkspaceMemberStatusActive}).Exec(t.Context())
	require.NoError(t, err)
	post := c.post("Please check this", time.Time{})
	asked := c.ok("request_approval", map[string]any{"post_id": post["id"], "expected_revision": post["revision"], "reviewer_id": "approver-1"})

	// Copies of one real request, all sent at the same moment.
	var publication models.Publication
	var review models.PublicationReview
	require.NoError(t, c.srv.db.NewSelect().Model(&publication).Where("id = ?", post["id"]).Scan(t.Context()))
	require.NoError(t, c.srv.db.NewSelect().Model(&review).Where("id = ?", asked["review_id"]).Scan(t.Context()))
	publications, reviews := make([]models.Publication, mcpApprovalsPage+5), make([]models.PublicationReview, mcpApprovalsPage+5)
	for i := range publications {
		publications[i], reviews[i] = publication, review
		publications[i].ID, reviews[i].ID = fmt.Sprintf("copy-%02d", i), fmt.Sprintf("review-%02d", i)
		publications[i].ReviewID, reviews[i].PublicationID = "", publications[i].ID
	}
	_, err = c.srv.db.NewInsert().Model(&publications).Exec(t.Context())
	require.NoError(t, err)
	_, err = c.srv.db.NewInsert().Model(&reviews).Exec(t.Context())
	require.NoError(t, err)
	_, err = c.srv.db.NewRaw("UPDATE publications SET review_id = replace(id, 'copy', 'review') WHERE id LIKE 'copy-%'").Exec(t.Context())
	require.NoError(t, err)

	first := c.ok("list_approvals", map[string]any{})
	require.Len(t, first["approvals"], mcpApprovalsPage)
	require.Equal(t, true, first["has_more"])
	second := c.ok("list_approvals", map[string]any{"cursor": first["next_cursor"]})
	require.Equal(t, false, second["has_more"])
	require.Empty(t, second["next_cursor"])
	seen := map[any]bool{}
	for _, item := range append(first["approvals"].([]any), second["approvals"].([]any)...) {
		seen[item.(map[string]any)["review_id"]] = true
	}
	require.Len(t, seen, len(reviews)+1, "every request once")
	c.failed("list_approvals", map[string]any{"cursor": "missing"}, "next_cursor")
}
