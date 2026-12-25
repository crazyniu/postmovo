package commands

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func (s *commandServer) mustRun(t *testing.T, args ...string) string {
	t.Helper()
	output, err := s.run(t, args...)
	if err != nil {
		t.Fatalf("%v: %v", args, err)
	}
	return output
}

func (s *commandServer) mustRefuse(t *testing.T, reason string, args ...string) {
	t.Helper()
	before := len(s.writes)
	if _, err := s.run(t, args...); err == nil || !strings.Contains(err.Error(), reason) {
		t.Errorf("%v: err = %v, want %q", args, err, reason)
	}
	if len(s.writes) != before {
		t.Errorf("%v wrote %+v", args, s.writes[before:])
	}
}

func (s *commandServer) mustHaveWritten(t *testing.T, want ...string) {
	t.Helper()
	got := make([]string, 0, len(s.writes))
	for _, write := range s.writes {
		delete(write.body, "workspace_id")
		body, _ := json.Marshal(write.body)
		got = append(got, write.method+" "+write.path+" "+string(body))
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("writes:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func TestAccountSettingsAndOptionsNameWhatANetworkAccepts(t *testing.T) {
	server := newCommandServer(t, map[string]string{
		"POST /capabilities/resolve":                               `{"accounts":[{"account_id":"acc-2","output_profile":"youtube.video","text_limit":5000,"available_formats":[{"output_profile":"youtube.video"},{"output_profile":"youtube.short"}],"setting_groups":[{"settings":[{"key":"privacy_status","type":"select","scope":"destination","required":true,"options":["public","private"]},{"key":"playlist_id","type":"select","scope":"destination","options_source":"youtube_playlists"},{"key":"old","legacy":true}]}],"new_field":1}]}`,
		"GET /accounts/acc-2/publishing-options/youtube_playlists": `{"options":[{"value":"PL1","label":"Launches"}],"next_cursor":"more"}`,
	})
	output := server.mustRun(t, "account", "settings", "videos", "--media", "media-1")
	mustContain(t, output, "youtube.short", "Text limit 5000", "privacy_status", "yes", "public, private", "source youtube_playlists")
	if strings.Contains(output, "old") {
		t.Errorf("a retired key is listed:\n%s", output)
	}
	mustContain(t, server.mustRun(t, "--json", "account", "settings", "videos"), `"new_field": 1`)
	if _, err := server.run(t, "account", "settings", "videos", "--format", "pinterest.pin"); err == nil || !strings.Contains(err.Error(), "youtube.video, youtube.short") {
		t.Errorf("err = %v", err)
	}
	mustContain(t, server.mustRun(t, "account", "options", "videos", "youtube_playlists", "--search", "launch"), "PL1", "Launches", "--cursor more")
	if query := server.reads[len(server.reads)-1].query; query["search"][0] != "launch" || query["limit"][0] != "25" {
		t.Errorf("query = %v", query)
	}
	server.mustHaveWritten(t,
		`POST /capabilities/resolve {"account_ids":["acc-2"],"segments":[{"id":"draft","media":[{"media_id":"media-1"}]}]}`,
		`POST /capabilities/resolve {"account_ids":["acc-2"],"segments":[{"id":"draft","media":[]}]}`,
		`POST /capabilities/resolve {"account_ids":["acc-2"],"requested_output_profiles":{"acc-2":"pinterest.pin"},"segments":[{"id":"draft","media":[]}]}`,
	)
}

func TestApprovalFindsTheMemberByMail(t *testing.T) {
	const review = `{"publication_id":"post-1","requested_by_name":"Ada","current":true,"snapshot":{"source_text":"Launch day"}`
	server := newCommandServer(t, map[string]string{
		"GET /workspaces/ws-1/team":         `{"members":[{"user_id":"user-2","email":"bo@example.com"}]}`,
		"GET /publications/post-1":          `{"id":"post-1","revision":4}`,
		"POST /publications/post-1/reviews": review + `}`,
		"GET /publications/post-1/reviews":  `[` + review + `,"decision":"changes_requested","feedback":"Add the price"}]`,
		"GET /publication-reviews":          `{"items":[` + review + `}],"has_more":true}`,
	})
	server.mustRun(t, "approval", "request", "post-1", "--reviewer", "Bo@example.com", "--note", "Ready?")
	server.mustRefuse(t, "no member", "approval", "request", "post-1", "--reviewer", "nobody@example.com")
	mustContain(t, server.mustRun(t, "approval", "list"), "pending", "Launch day", "More posts wait")
	mustContain(t, server.mustRun(t, "approval", "list", "--post", "post-1"), "changes_requested", "Add the price")
	server.mustHaveWritten(t, `POST /publications/post-1/reviews {"expected_revision":4,"note":"Ready?","reviewer_id":"user-2"}`)
}

func TestSavedTextsKeepWhatIsNotChanged(t *testing.T) {
	server := newCommandServer(t, map[string]string{
		"GET /snippets":              `{"snippets":[{"id":"sn-1","title":"Tags","body":"#launch","auto_add":true}]}`,
		"POST /snippets":             `{"id":"sn-2","title":"Bio"}`,
		"PATCH /snippets/sn-1":       `{"id":"sn-1","title":"Hashtags"}`,
		"GET /saved-replies":         `{"replies":[{"id":"re-1","title":"Thanks","body":"Thank you!"}]}`,
		"PATCH /saved-replies/re-1":  `{"id":"re-1","title":"Thanks"}`,
		"DELETE /saved-replies/re-1": "",
	})
	mustContain(t, server.mustRun(t, "snippet", "list"), "IN NEW POSTS", "#launch", "yes")
	server.mustRun(t, "snippet", "create", "--title", "Bio", "--content", "Maker")
	server.mustRun(t, "snippet", "update", "sn-1", "--title", "Hashtags")
	mustContain(t, server.mustRun(t, "saved-reply", "list"), "Thank you!")
	server.mustRun(t, "saved-reply", "update", "re-1", "--content", "Thanks a lot!")
	server.mustRun(t, "--yes", "saved-reply", "delete", "re-1")
	server.mustRefuse(t, "not found", "snippet", "update", "missing", "--title", "X")
	server.mustRefuse(t, "required", "snippet", "create", "--title", "X")
	server.mustHaveWritten(t,
		`POST /snippets {"auto_add":false,"body":"Maker","title":"Bio"}`,
		`PATCH /snippets/sn-1 {"auto_add":true,"body":"#launch","title":"Hashtags"}`,
		`PATCH /saved-replies/re-1 {"body":"Thanks a lot!","title":"Thanks"}`,
		`DELETE /saved-replies/re-1 null`,
	)
}

func TestFeedCommands(t *testing.T) {
	server := newCommandServer(t, map[string]string{
		"GET /feeds":               `{"feeds":[{"id":"fd-1","title":"News","url":"https://example.com/rss","item_count":3,"last_error":"timed out"}]}`,
		"GET /feeds/items":         `{"items":[{"title":"Big day","url":"https://example.com/1","published_at":"2026-12-01T10:00:00Z"}]}`,
		"POST /feeds":              `{"id":"fd-2","title":"Blog"}`,
		"POST /feeds/fd-1/refresh": `{"id":"fd-1","last_error":"timed out"}`,
	})
	mustContain(t, server.mustRun(t, "feed", "list"), "News", "3", "timed out")
	mustContain(t, server.mustRun(t, "feed", "items", "fd-1"), "Big day")
	if query := server.reads[len(server.reads)-1].query; query["feed_id"][0] != "fd-1" {
		t.Errorf("query = %v", query)
	}
	mustContain(t, server.mustRun(t, "feed", "add", "https://blog.example.com"), "Following Blog (fd-2)")
	if _, err := server.run(t, "feed", "refresh", "fd-1"); err == nil || !strings.Contains(err.Error(), "timed out") {
		t.Errorf("a failed refresh passed: %v", err)
	}
	server.mustHaveWritten(t, `POST /feeds {"url":"https://blog.example.com"}`, `POST /feeds/fd-1/refresh {}`)
}

func TestScheduleCommandsWorkPerAccount(t *testing.T) {
	const slot = `{"id":"slot-1","local_day_of_week":1,"local_hour":9,"local_minute":30,"is_active":true}`
	server := newCommandServer(t, map[string]string{
		"GET /posting-schedules":               `[` + slot + `]`,
		"POST /posting-schedules":              slot,
		"GET /posting-schedules/next-slot":     `{"slot_time":"2030-01-01T10:00:00Z"}`,
		"GET /posting-schedules/posting-goals": `{"items":[{"social_account_id":"acc-1","weekly_posts":5,"sent":2},{"social_account_id":"acc-2","weekly_posts":7,"sent":0}]}`,
		"PUT /accounts/acc-1/posting-goal":     `{"social_account_id":"acc-1","weekly_posts":4}`,
	})
	for _, args := range [][]string{{"schedule", "list", "--account", "news"}, {"schedule", "next", "--account", "news"}} {
		server.mustRun(t, args...)
		if query := server.reads[len(server.reads)-1].query; len(query["social_account_id"]) != 1 || query["social_account_id"][0] != "acc-1" {
			t.Errorf("%v: query = %v", args, query)
		}
	}
	server.mustRun(t, "schedule", "create", "--account", "news", "--day", "1", "--hour", "9", "--minute", "30")
	goals := server.mustRun(t, "schedule", "goal", "news")
	mustContain(t, goals, "acc-1    5             2")
	if strings.Contains(goals, "acc-2") {
		t.Errorf("another account's goal is listed:\n%s", goals)
	}
	server.mustRun(t, "schedule", "goal", "news", "--per-week", "4")
	server.mustRefuse(t, "name the account", "schedule", "goal", "--per-week", "4")
	server.mustHaveWritten(t,
		`POST /posting-schedules {"day_of_week":0,"local_day_of_week":1,"local_hour":9,"local_minute":30,"social_account_id":"acc-1","utc_hour":0,"utc_minute":0}`,
		`PUT /accounts/acc-1/posting-goal {"weekly_posts":4}`,
	)
}

func TestReschedulingMovesTheNamedAccountsOnly(t *testing.T) {
	server := newCommandServer(t, map[string]string{
		"GET /publications/post-1":                            `{"id":"post-1","revision":6,"renditions":[{"id":"var-1","social_account_id":"acc-1"},{"id":"var-2","social_account_id":"acc-2"}]}`,
		"GET /publications/post-2":                            `{"id":"post-2","revision":1,"renditions":[{"id":"var-3","social_account_id":"acc-1"}]}`,
		"POST /publications/post-1/variants/var-2/reschedule": `{}`,
	})
	server.mustRun(t, "post", "reschedule", "post-1", "videos", "--at", "2030-01-01T10:00:00Z")
	server.mustRefuse(t, "no variant", "post", "reschedule", "post-2", "videos", "--at", "2030-01-01T10:00:00Z")
	server.mustHaveWritten(t, `POST /publications/post-1/variants/var-2/reschedule {"expected_revision":6,"other_variant_ids":[],"scheduled_at":"2030-01-01T10:00:00Z"}`)
}

func TestListFiltersAndRestoredMedia(t *testing.T) {
	server := newCommandServer(t, map[string]string{
		"GET /workspaces/ws-1/settings": `{"timezone":"Asia/Taipei"}`,
		"GET /publications":             `[]`,
		"GET /media":                    `{"media":[]}`,
		"POST /media/media-1/restore":   `{"message":"restored"}`,
	})
	server.mustRun(t, "post", "list", "--search", "launch", "--platform", "x", "--from", "2026-12-01", "--before", "2026-12-08T00:00:00Z")
	query := server.reads[len(server.reads)-1].query
	for name, want := range map[string]string{"search": "launch", "platform": "x", "calendar_from": "2026-12-01T00:00:00+08:00", "calendar_before": "2026-12-08T00:00:00Z"} {
		if len(query[name]) != 1 || query[name][0] != want {
			t.Errorf("%s = %v, want %s", name, query[name], want)
		}
	}
	server.mustRefuse(t, "--from", "post", "list", "--from", "yesterday")
	server.mustRun(t, "media", "list", "--trash", "--search", "cat")
	if query = server.reads[len(server.reads)-1].query; query["lifecycle"][0] != "trash" || query["search"][0] != "cat" {
		t.Errorf("query = %v", query)
	}
	server.mustRun(t, "media", "restore", "media-1")
	server.mustHaveWritten(t, `POST /media/media-1/restore null`)
}

func TestUpdatingAnIdeaKeepsItsOtherFields(t *testing.T) {
	const item = `{"id":"idea-1","revision":3,"text":"Tour","draft_text":"Come in","media_ids":["media-1"],"planned_date":"2026-12-30","source_url":"https://example.com","created_at":"2026-12-01T00:00:00Z"}`
	server := newCommandServer(t, map[string]string{"GET /scratchpad/idea-1": item, "PUT /scratchpad/idea-1": item})
	mustContain(t, server.mustRun(t, "idea", "view", "idea-1"), "Come in", "media-1")
	server.mustRun(t, "idea", "update", "idea-1", "--title", "Studio tour")
	server.mustRefuse(t, "pass --title", "idea", "update", "idea-1")
	server.mustHaveWritten(t, `PUT /scratchpad/idea-1 {"draft_text":"Come in","expected_revision":3,"media_ids":["media-1"],"planned_date":"2026-12-30","source_url":"https://example.com","text":"Studio tour"}`)
}

func TestNextSlotFollowsEachAccountsOwnQueue(t *testing.T) {
	const renditions = `"renditions":[{"id":"var-1","social_account_id":"acc-1","status":"scheduled"},{"id":"var-2","social_account_id":"acc-2","status":"scheduled"}]`
	server := newCommandServer(t, map[string]string{
		"POST /publications":                                  `{"id":"new-1","revision":1,"status":"draft"}`,
		"GET /publications/new-1":                             `{"id":"new-1","revision":1,"status":"draft"}`,
		"POST /publications/new-1/queue":                      `{"destinations":[{"social_account_id":"acc-1","scheduled_at":"2030-01-01T09:00:00Z"}]}`,
		"GET /publications/post-1":                            `{"id":"post-1","revision":6,"status":"scheduled",` + renditions + `}`,
		"GET /posting-schedules/channel-free-slots":           `{"items":[{"social_account_id":"acc-2","at":"2030-01-01T09:00:00Z"},{"social_account_id":"acc-1","at":"2030-01-02T10:00:00Z"}]}`,
		"POST /publications/post-1/variants/var-1/reschedule": `{"id":"post-1","revision":8}`,
		"POST /publications/post-1/variants/var-2/reschedule": `{"id":"post-1","revision":7}`,
	})
	written := func(want ...string) {
		t.Helper()
		paths := make([]string, 0, len(server.writes))
		for _, write := range server.writes {
			if write.body["scheduled_at"] != nil && write.path == "/publications" {
				t.Errorf("the new post carries one time for all its accounts: %v", write.body)
			}
			paths = append(paths, fmt.Sprint(write.path, " ", write.body["expected_revision"], " ", write.body["scheduled_at"]))
		}
		if !slices.Equal(paths, want) {
			t.Errorf("writes:\n%s\nwant:\n%s", strings.Join(paths, "\n"), strings.Join(want, "\n"))
		}
		server.writes = nil
	}
	thread := filepath.Join(t.TempDir(), "thread.md")
	if err := os.WriteFile(thread, []byte("One\n\n---\n\nTwo\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	server.mustRefuse(t, "needs an account", "post", "create", "--content", "Hello", "--schedule", "next-slot")
	server.mustRefuse(t, "needs an account", "thread", "create", thread, "--schedule", "next-slot")
	server.mustRun(t, "post", "create", "--content", "Hello", "--accounts", "news,videos", "--schedule", "next-slot")
	written("/publications <nil> <nil>", "/publications/new-1/queue 1 <nil>")
	server.mustRun(t, "thread", "create", thread, "--accounts", "news,videos", "--schedule", "next-slot")
	written("/publications <nil> <nil>", "/publications/new-1/queue 1 <nil>")

	server.mustRefuse(t, "post queue new-1", "post", "update", "new-1", "--schedule", "next-slot")
	server.mustRun(t, "post", "schedule", "new-1", "--at", "next-slot")
	written("/publications/new-1/queue 1 <nil>")

	both := []string{
		"/publications/post-1/variants/var-2/reschedule 6 2030-01-01T09:00:00Z",
		"/publications/post-1/variants/var-1/reschedule 7 2030-01-02T10:00:00Z",
	}
	mustContain(t, server.mustRun(t, "post", "schedule", "post-1", "--at", "next-slot"), "2030-01-01T09:00:00Z", "2030-01-02T10:00:00Z")
	written(both...)
	server.mustRun(t, "post", "update", "post-1", "--schedule", "next-slot")
	written(both...)
	server.mustRun(t, "post", "reschedule", "post-1", "news", "--at", "next-slot")
	written("/publications/post-1/variants/var-1/reschedule 6 2030-01-02T10:00:00Z")

	server.routes["GET /posting-schedules/channel-free-slots"] = `{"items":[{"social_account_id":"acc-2","at":"2030-01-01T09:00:00Z"}]}`
	server.mustRefuse(t, "acc-1 has no free time", "post", "schedule", "post-1", "--at", "next-slot")
}
