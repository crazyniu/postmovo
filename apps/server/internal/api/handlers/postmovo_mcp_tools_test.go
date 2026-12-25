package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/deliveryfailure"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/platform"
	analyticsservice "github.com/openpost/backend/internal/services/analytics"
	"github.com/openpost/backend/internal/services/crypto"
)

func mcpListedTools(t *testing.T, srv *mcpTestServer, path, token string) []string {
	t.Helper()
	response := srv.requestPath(t, path, token, map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/list"})
	require.Equal(t, http.StatusOK, response.Code, response.Body.String())
	var out map[string]any
	require.NoError(t, json.Unmarshal(response.Body.Bytes(), &out))
	return mcpToolNames(t, out)
}

func TestMCPToolsParameterListsOnlyNamedToolsWithinTheScope(t *testing.T) {
	t.Parallel()
	srv := newMCPProtocolTestServer()
	srv.handler.auth = mcpScopeAuthenticator{
		"full": {UserID: "user-1", Scope: "mcp:full"},
		"read": {UserID: "user-1", Scope: "mcp:read"},
	}
	address := "/mcp?tools=list_posts,create_post,no_such_tool,list_posts"
	require.Equal(t, []string{"list_posts", "create_post"}, mcpListedTools(t, srv, address, "full"))
	require.Equal(t, []string{"list_posts"}, mcpListedTools(t, srv, address, "read"))
	compact := mcpListedTools(t, srv, "/mcp/code?tools=create_post", "full")
	require.Subset(t, compact, []string{"search_operations", "execute_operation", "create_post"})
	require.NotContains(t, compact, "list_posts")
	require.Greater(t, len(mcpListedTools(t, srv, "/mcp?tools=no_such_tool", "full")), 50, "an address without a known tool lists everything")

	response := srv.requestPath(t, address, "full", map[string]any{"jsonrpc": "2.0", "id": 1, "method": "initialize", "params": map[string]any{"protocolVersion": mcpProtocolVersion}})
	require.Contains(t, response.Body.String(), "no_such_tool")
}

func TestMCPAnalyticsReportLeavesOutWhatNoNetworkReported(t *testing.T) {
	t.Parallel()
	change := int64(-3)
	overview := analyticsservice.Overview{
		PublicationTotal: 2,
		Summary: analyticsservice.Summary{
			Published:       3,
			Visibility:      analyticsservice.MetricSummary{Value: 500, Measured: 3},
			RatedVisibility: analyticsservice.MetricSummary{Value: 400, Measured: 2},
			RatedEngagement: analyticsservice.MetricSummary{Value: 20, Measured: 2},
			Followers:       analyticsservice.MetricSummary{Value: 90, Measured: 1, Delta: &change},
		},
		Accounts:    []analyticsservice.AccountOverview{{ID: "account-1", ErrorMessage: "Reconnect the channel."}},
		Performance: []analyticsservice.AccountPerformance{{AccountID: "account-1", Platform: "x", Published: 1, Status: "error"}},
		Publications: []analyticsservice.PublicationOverview{{
			PublicationID: "post-1", PublishedAt: time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC),
			Renditions: []analyticsservice.ContentOverview{{AccountID: "account-1", Platform: "x", Metrics: platform.AnalyticsValues{"likes": 4}}},
		}},
		Breakdown: &analyticsservice.PostBreakdown{Hours: []analyticsservice.PostHour{
			{Weekday: 1, Hour: 9, PostGroup: analyticsservice.PostGroup{Published: 2, Engagement: analyticsservice.MetricSummary{Value: 10, Measured: 2}}},
			{Weekday: 2, Hour: 18, PostGroup: analyticsservice.PostGroup{Published: 1, Engagement: analyticsservice.MetricSummary{Value: 9, Measured: 1}}},
			{Weekday: 3, Hour: 7, PostGroup: analyticsservice.PostGroup{Published: 1}},
		}},
	}
	report := mcpAnalyticsFromOverview(overview)
	require.Nil(t, report.Totals.Engagement, "no network reported engagement")
	require.InDelta(t, 5, *report.Totals.EngagementRate, 0.001)
	require.EqualValues(t, -3, *report.Totals.FollowerChange)
	require.Equal(t, "Reconnect the channel.", report.Channels[0].Error)
	require.Nil(t, report.Posts[0].Views)
	require.Equal(t, []mcpAnalyticsHour{
		{Weekday: "Tuesday", Hour: 18, Published: 1, EngagementPerPost: 9},
		{Weekday: "Monday", Hour: 9, Published: 2, EngagementPerPost: 5},
	}, report.BestTimes)
	require.Nil(t, validateMCPToolOutput(mcpToolAnalytics, map[string]any{"structuredContent": report}))
	encoded, err := json.Marshal(report)
	require.NoError(t, err)
	require.Contains(t, string(encoded), `"totals":{"published":3,"views":500,`)
}

func TestMCPErrorsNameTheWayOut(t *testing.T) {
	t.Parallel()
	conflict := (&mcpError{Code: mcpCodeInvalidParams, Kind: "conflict", Message: "Reconnect.", Status: http.StatusConflict, Issues: []mcpErrorIssue{{Field: "reconnect_required"}}}).details()
	require.Equal(t, "reconnect_required", conflict.Code)
	require.False(t, conflict.Retryable)
	require.Contains(t, conflict.Next, "create_connect_link")
	busy := (&mcpError{Kind: problemServiceUnavailable, Message: "Busy.", Status: http.StatusServiceUnavailable}).details()
	require.True(t, busy.Retryable)
	invalid := (&mcpError{Code: mcpCodeInvalidParams, Message: "name is required"}).details()
	require.False(t, invalid.Retryable)
	require.Equal(t, mcpToolErrorInvalidArguments, invalid.Code)
}

const mcpDocsSample = `# PostMovo Documentation Full Corpus

## User guide

### Connect channels

Source: [https://postmovo.com/docs/guides/accounts.md](https://postmovo.com/docs/guides/accounts.md)

A channel is one social account.

#### Reconnect a channel

When a sign-in ends, open the channel and choose Reconnect.

### Schedule posts

Source: [https://postmovo.com/docs/guides/schedule.md](https://postmovo.com/docs/guides/schedule.md)

Pick a day.
`

func TestMCPSearchDocsReadsThePublishedTextAndKeepsTheLastCopy(t *testing.T) {
	t.Parallel()
	up, reads := true, 0
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		reads++
		if !up {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		_, _ = w.Write([]byte(mcpDocsSample))
	}))
	t.Cleanup(site.Close)
	handler := &MCPHandler{}
	handler.SetDocsCorpus(site.URL + "/docs/llms-full.txt")
	now := time.Now()
	handler.docs.now = func() time.Time { return now }
	search := func(query string) []map[string]any {
		t.Helper()
		result, rpcErr := handler.searchDocs(t.Context(), map[string]any{"query": query})
		require.Nil(t, rpcErr)
		return result.(map[string]any)["structuredContent"].(map[string]any)["results"].([]map[string]any)
	}
	first := search("reconnect a channel")
	require.Equal(t, "/docs/guides/accounts#reconnect-a-channel", first[0]["path"])
	require.Equal(t, site.URL+"/docs/guides/accounts#reconnect-a-channel", first[0]["url"])
	require.Contains(t, first[0]["snippet"], "choose Reconnect")
	require.Equal(t, 1, reads)

	up, now = false, now.Add(24*time.Hour)
	require.Equal(t, first, search("reconnect a channel"))
	require.Equal(t, 2, reads)
	search("schedule")
	require.Equal(t, 2, reads, "a failed read waits before the next one")
}

func TestMCPLibraryToolsSaveReadAndRespectAccess(t *testing.T) {
	t.Parallel()
	srv := newMCPTestServer(t)
	srv.handler.auth = mcpScopeAuthenticator{
		"full": {UserID: "user-1", WorkspaceID: "ws-1", Scope: "mcp:full"},
		"read": {UserID: "user-1", WorkspaceID: "ws-1", Scope: "mcp:read"},
	}
	ok := func(name string, args map[string]any) map[string]any {
		t.Helper()
		args["workspace_id"] = "ws-1"
		return mcpStructuredContent(t, mcpCallOperation(t, srv, "full", name, name, args))
	}
	failed := func(token, name string, args map[string]any, reason string) {
		t.Helper()
		_, message := mcpToolFailure(t, mcpCallOperation(t, srv, token, name, name, args))
		require.Contains(t, message, reason, name)
	}

	tag := ok("save_tag", map[string]any{"name": "Launch", "color": "blue"})
	post := ok("create_post", map[string]any{"content_profile": "short_text", "source_text": "Hello", "social_account_ids": []any{"account-1"}})["post"].(map[string]any)
	idea := ok("create_scratchpad_item", map[string]any{"text": "Idea", "draft_text": "Tell the story"})
	ok("set_tags", map[string]any{"post_id": post["id"], "tag_ids": []any{tag["id"]}})
	list := ok("list_tags", map[string]any{"post_id": post["id"]})
	require.Equal(t, []any{tag["id"]}, list["assigned"])
	require.EqualValues(t, 1, list["tags"].([]any)[0].(map[string]any)["post_count"])
	require.Nil(t, ok("list_tags", map[string]any{"item_id": idea["id"]})["assigned"])
	renamed := ok("save_tag", map[string]any{"tag_id": tag["id"], "name": "Release", "color": "red"})
	require.Equal(t, tag["id"], renamed["id"])
	failed("full", "set_tags", map[string]any{"workspace_id": "ws-1", "tag_ids": []any{}}, "either post_id or item_id")
	failed("full", "delete_tag", map[string]any{"workspace_id": "ws-1", "tag_id": tag["id"]}, "confirm=true")
	failed("read", "save_tag", map[string]any{"workspace_id": "ws-1", "name": "No", "color": "blue"}, "mcp:read")
	failed("full", "list_tags", map[string]any{"workspace_id": "ws-2"}, "outside token scope")
	require.Equal(t, true, ok("delete_tag", map[string]any{"tag_id": tag["id"], "confirm": true})["deleted"])

	template := ok("save_post_template", map[string]any{"title": "Launch", "body": "We shipped {{thing}}"})
	ok("save_post_template", map[string]any{"template_id": template["id"], "title": "Launch", "body": "New: {{thing}}"})
	templates := ok("list_post_templates", map[string]any{})["templates"].([]any)
	require.Len(t, templates, 1)
	require.Equal(t, "New: {{thing}}", templates[0].(map[string]any)["body"])
	ok("delete_post_template", map[string]any{"template_id": template["id"], "confirm": true})

	column := ok("save_idea_column", map[string]any{"name": "Filming"})
	board := ok("place_ideas", map[string]any{"column_id": column["id"], "item_ids": []any{idea["id"]}})
	require.Equal(t, column["id"], board["placements"].([]any)[0].(map[string]any)["group_id"])
	ok("delete_idea_column", map[string]any{"column_id": column["id"], "confirm": true})
	require.Empty(t, ok("get_idea_board", map[string]any{})["placements"])

	failed("full", "delete_post_from_network", map[string]any{"workspace_id": "ws-1", "post_id": post["id"], "account_id": "account-1"}, "confirm=true")
	failed("full", "delete_post_from_network", map[string]any{"workspace_id": "ws-1", "post_id": post["id"], "account_id": "account-1", "confirm": true}, "Only published posts")
}

func TestMCPReconnectingAChannelStartsFromTheAccountList(t *testing.T) {
	t.Parallel()
	srv := newMCPTestServer(t)
	srv.handler.auth = mcpScopeAuthenticator{"full": {UserID: "user-1", WorkspaceID: "ws-1", Scope: "mcp:full"}}
	call := func(name string, args map[string]any) map[string]any {
		t.Helper()
		args["workspace_id"] = "ws-1"
		return mcpCallOperation(t, srv, "full", name, name, args)
	}
	reconnect := func() any {
		t.Helper()
		return mcpStructuredContent(t, call("list_accounts", map[string]any{}))["accounts"].([]any)[0].(map[string]any)["needs_reconnect"]
	}
	require.Equal(t, false, reconnect())
	_, err := srv.db.NewUpdate().Model((*models.SocialAccount)(nil)).Set("preflight_failure = ?", deliveryfailure.KindAuthExpired).Where("id = ?", "account-1").Exec(t.Context())
	require.NoError(t, err)
	require.Equal(t, true, reconnect())

	_, message := mcpToolFailure(t, call("create_connect_link", map[string]any{}))
	require.Contains(t, message, "unavailable")
	oauth := NewOAuthHandler(srv.db, crypto.NewTokenEncryptor("0123456789abcdef0123456789abcdef"), map[string]platform.Adapter{}, testAuthenticator{}, false, "https://app.openpost.test")
	srv.handler.SetConnectLinks(NewConnectLinksHandler(srv.db, testAuthenticator{}, oauth))
	link := mcpStructuredContent(t, call("create_connect_link", map[string]any{"platforms": []any{"tiktok"}}))
	require.True(t, strings.HasPrefix(link["url"].(string), "https://app.openpost.test/"), link["url"])
	require.Equal(t, "https://app.openpost.test/settings?tab=channels", link["return_url"])
	read := mcpStructuredContent(t, call("get_connect_link", map[string]any{"connect_link_id": link["id"]}))
	require.Equal(t, "open", read["status"])
	require.Nil(t, read["url"], "the address is shown once")
}

func TestMCPAnalyticsAndUploadsAnswerThroughTheEndpoint(t *testing.T) {
	t.Parallel()
	srv := newMCPTestServer(t)
	srv.handler.SetAnalytics(NewAnalyticsHandler(srv.db, testAuthenticator{}, analyticsservice.NewService(srv.db, nil)))
	report := mcpStructuredContent(t, mcpCallOperation(t, srv, "web-token", "analytics", "get_analytics", map[string]any{"workspace_id": "ws-1", "days": 7}))
	require.EqualValues(t, 0, report["totals"].(map[string]any)["posts"])
	require.Empty(t, report["posts"])
	_, message := mcpToolFailure(t, mcpCallOperation(t, srv, "web-token", "range", "get_analytics", map[string]any{"workspace_id": "ws-1", "from": "2026-12-01"}))
	require.Contains(t, message, "from/to")

	// Media on the instance's own disk goes through its upload address, whose
	// answer is final.
	srv.handler.SetUploadURL("https://upload.openpost.test")
	plan := mcpStructuredContent(t, mcpCallOperation(t, srv, "web-token", "upload", "create_media_upload", map[string]any{"workspace_id": "ws-1", "filename": "launch.png", "size": 68, "mime_type": "image/png"}))
	require.Equal(t, false, plan["complete"])
	upload := plan["upload"].(map[string]any)
	require.Equal(t, "https://upload.openpost.test/mcp/media-upload", upload["url"])
	require.Contains(t, upload["headers"].(map[string]any)["Authorization"], "Upload ")
}
