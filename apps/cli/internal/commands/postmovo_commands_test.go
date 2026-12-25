package commands

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/openpost/cli/internal/api"
)

type recordedRequest struct {
	method, path, key string
	query             map[string][]string
	body              map[string]any
}

// commandServer answers fixed routes and keeps the writes it received.
type commandServer struct {
	*httptest.Server
	routes map[string]string
	status map[string]int
	writes []recordedRequest
	reads  []recordedRequest
}

func newCommandServer(t *testing.T, routes map[string]string) *commandServer {
	t.Helper()
	server := &commandServer{routes: map[string]string{
		"GET /workspaces":               `[{"id":"ws-1","name":"Production"}]`,
		"GET /workspaces/ws-1/settings": `{"timezone":"UTC"}`,
		"GET /accounts":                 `[{"id":"acc-1","slug":"news","platform":"discord","account_username":"News","is_active":true},{"id":"acc-2","slug":"videos","platform":"youtube","account_username":"Videos","is_active":true,"needs_reconnect":true}]`,
		"GET /tags":                     `{"tags":[{"id":"tag-1","name":"Launch","color":"blue","post_count":2,"idea_count":0}]}`,
	}, status: map[string]int{}}
	for route, answer := range routes {
		server.routes[route] = answer
	}
	server.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		route := r.Method + " " + strings.TrimPrefix(r.URL.Path, "/api/v1")
		request := recordedRequest{method: r.Method, path: strings.TrimPrefix(r.URL.Path, "/api/v1"), key: r.Header.Get("Idempotency-Key"), query: r.URL.Query()}
		if r.Method == http.MethodGet {
			server.reads = append(server.reads, request)
		} else {
			data, _ := io.ReadAll(r.Body)
			_ = json.Unmarshal(data, &request.body)
			server.writes = append(server.writes, request)
		}
		answer, known := server.routes[route]
		if !known {
			t.Errorf("unexpected request %s", route)
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if status := server.status[route]; status != 0 {
			w.WriteHeader(status)
		}
		_, _ = w.Write([]byte(answer))
	}))
	t.Cleanup(server.Close)
	return server
}

func (s *commandServer) run(t *testing.T, args ...string) (string, error) {
	t.Helper()
	return executeRootCaptureStdout(t, append([]string{"--instance", s.URL, "--token", "op_cli_test", "--workspace", "Production"}, args...)...)
}

func mustContain(t *testing.T, output string, wants ...string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(output, want) {
			t.Errorf("output lacks %q:\n%s", want, output)
		}
	}
}

func TestCreatingAPostNamesTheRequestOnce(t *testing.T) {
	server := newCommandServer(t, map[string]string{
		"POST /publications":                 `{"id":"post-1","revision":3}`,
		"POST /publications/post-1/schedule": `{"message":"scheduled"}`,
		"GET /publications/post-1":           `{"id":"post-1","status":"scheduled","revision":4}`,
	})
	args := []string{"post", "create", "--content", "Hello", "--accounts", "news", "--schedule", "2030-01-01T10:00:00Z"}
	for _, extra := range [][]string{{"--request-id", "build-7"}, nil, nil} {
		if _, err := server.run(t, append(args, extra...)...); err != nil {
			t.Fatal(err)
		}
	}
	if len(server.writes) != 6 {
		t.Fatalf("writes = %+v", server.writes)
	}
	for i := 0; i < 6; i += 2 {
		if key := server.writes[i].key; key == "" || key != server.writes[i+1].key {
			t.Errorf("create and schedule keys differ: %q, %q", key, server.writes[i+1].key)
		}
	}
	if server.writes[0].key != "build-7" || server.writes[2].key == server.writes[4].key {
		t.Errorf("keys = %q, %q, %q", server.writes[0].key, server.writes[2].key, server.writes[4].key)
	}
}

func TestErrorsAreReadableByScripts(t *testing.T) {
	server := newCommandServer(t, map[string]string{"POST /publications": `{"title":"Unprocessable Entity","code":"validation_failed","detail":"Check the post.","errors":[{"location":"body.source_text","message":"too long"}]}`})
	server.status["POST /publications"] = http.StatusUnprocessableEntity
	_, refused := server.run(t, "--json", "post", "create", "--content", "Hello")
	for _, test := range []struct {
		name string
		err  error
		want errorReport
	}{
		{"refused", refused, errorReport{Message: "HTTP 422: Check the post.", Status: 422, Code: "validation_failed", Issues: []api.ErrorIssue{{Location: "body.source_text", Message: "too long"}}}},
		{"unknown result", createError("cli-1", &api.Error{StatusCode: 502, Message: "bad gateway"}), errorReport{Message: "HTTP 502: bad gateway (to retry without a second post, repeat with --request-id cli-1)", Status: 502, Retryable: true, RequestID: "cli-1"}},
		{"rate limited", &api.Error{StatusCode: 429, Detail: "Slow down."}, errorReport{Message: "HTTP 429: Slow down.", Status: 429, Retryable: true}},
		{"local", fmt.Errorf("--at is required"), errorReport{Message: "--at is required"}},
	} {
		var out bytes.Buffer
		reportError(&out, true, test.err, false)
		var got map[string]errorReport
		if err := json.Unmarshal(out.Bytes(), &got); err != nil {
			t.Fatalf("%s: %v in %s", test.name, err, out.String())
		}
		if fmt.Sprintf("%+v", got["error"]) != fmt.Sprintf("%+v", test.want) {
			t.Errorf("%s:\n got %+v\nwant %+v", test.name, got["error"], test.want)
		}
	}
	var plain bytes.Buffer
	reportError(&plain, false, refused, false)
	if plain.String() != "error: HTTP 422: Check the post.\n  body.source_text: too long\n" {
		t.Errorf("plain = %q", plain.String())
	}
}

func TestAccountListShowsWhatNeedsReconnecting(t *testing.T) {
	output, err := newCommandServer(t, nil).run(t, "account", "list")
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(output, "\n") {
		if strings.Contains(line, "acc-1") && strings.Contains(line, "needed") || strings.Contains(line, "acc-2") && !strings.Contains(line, "needed") {
			t.Errorf("line = %q", line)
		}
	}
	mustContain(t, output, "RECONNECT", "acc-1", "acc-2")
}

func TestAccountConnectWaitsForTheChannel(t *testing.T) {
	connectPollInterval = time.Millisecond
	t.Cleanup(func() { connectPollInterval = 3 * time.Second })
	server := newCommandServer(t, map[string]string{
		"POST /connect-links":       `{"id":"link-1","url":"https://app.example/connect/secret","status":"open","expires_at":"2030-01-01T00:00:00Z"}`,
		"GET /connect-links/link-1": `{"id":"link-1","status":"connected","platform":"discord","account_ids":["acc-9"]}`,
	})
	output, err := server.run(t, "account", "connect", "--platforms", "discord", "--wait")
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, output, "connected", "acc-9")
	body := server.writes[0].body
	if body["return_url"] != server.URL+"/settings?tab=channels" || fmt.Sprint(body["platforms"]) != "[discord]" {
		t.Errorf("body = %v", body)
	}
	server.routes["GET /connect-links/link-1"] = `{"id":"link-1","status":"expired"}`
	if _, err := server.run(t, "account", "connect", "--wait"); err == nil || !strings.Contains(err.Error(), "expired") {
		t.Errorf("err = %v", err)
	}
}

func TestAnalyticsKeepUnreportedNumbersEmpty(t *testing.T) {
	server := newCommandServer(t, map[string]string{
		"GET /analytics":                     `{"new_field":1,"summary":{"published":2,"views":{"value":120,"measured":1},"impressions":{"value":0,"measured":0},"reach":{"value":0,"measured":0},"engagement":{"value":0,"measured":2},"shares":{"value":0,"measured":0},"followers":{"value":0,"measured":0}},"performance":[{"platform":"youtube","username":"Videos","published":2,"visibility":{"value":120,"measured":1},"engagement":{"value":0,"measured":2},"status":"ready"}],"publications":[{"publication_id":"post-1","title":"Launch","published_at":"2026-12-01T10:00:00Z","engagement":0,"engagement_measured":0,"visibility":{"value":120,"measured":1}}],"publication_total":2,"publication_next_cursor":"next-1"}`,
		"GET /analytics/publications/post-1": `{"renditions":[{"platform":"youtube","username":"Videos","metrics":{"views":120,"likes":0}},{"platform":"discord","username":"News","metrics":{}}]}`,
		"GET /analytics/export":              "post,views\npost-1,120\n",
	})
	output, err := server.run(t, "analytics", "overview", "--days", "7", "--accounts", "videos", "--tags", "launch")
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, output, "2      120    -            -      0           -       -", "--cursor next-1")
	query := server.reads[len(server.reads)-1].query
	if query["account_ids"][0] != "acc-2" || query["tag_ids"][0] != "tag-1" || query["days"][0] != "7" {
		t.Errorf("query = %v", query)
	}
	if output, err = server.run(t, "--json", "analytics", "overview"); err != nil {
		t.Fatal(err)
	}
	mustContain(t, output, `"new_field": 1`)
	if output, err = server.run(t, "analytics", "post", "post-1"); err != nil {
		t.Fatal(err)
	}
	mustContain(t, output, "views   120", "likes   0", "nothing collected yet")

	path := filepath.Join(t.TempDir(), "report.csv")
	if _, err := server.run(t, "analytics", "export", "--output", path, "--group-by", "day"); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(path); string(data) != "post,views\npost-1,120\n" {
		t.Errorf("file = %q", data)
	}
}

func TestDisconnectingTheOnlyAccountOfASignInRemovesTheSignIn(t *testing.T) {
	server := newCommandServer(t, map[string]string{"DELETE /accounts/acc-1": `{"detail":"last destination"}`, "DELETE /accounts/acc-1/grant": "", "DELETE /accounts/acc-2": ""})
	server.status["DELETE /accounts/acc-1"] = http.StatusConflict
	for _, id := range []string{"acc-1", "acc-2"} {
		if _, err := server.run(t, "--yes", "account", "disconnect", id); err != nil {
			t.Fatal(err)
		}
	}
	paths := make([]string, 0, len(server.writes))
	for _, write := range server.writes {
		paths = append(paths, write.path)
	}
	if strings.Join(paths, " ") != "/accounts/acc-1 /accounts/acc-1/grant /accounts/acc-2" {
		t.Errorf("paths = %v", paths)
	}
}

func TestDeletingAPublishedPostNeedsAYes(t *testing.T) {
	server := newCommandServer(t, map[string]string{"POST /publications/post-1/renditions/acc-1/network-deletion": `{"state":"deleting","supported":true}`})
	if _, err := server.run(t, "--json", "post", "unpublish", "post-1", "news"); err == nil || len(server.writes) != 0 {
		t.Fatalf("err = %v, writes = %v", err, server.writes)
	}
	output, err := server.run(t, "--yes", "post", "unpublish", "post-1", "news")
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, output, "deleting")
}

func TestQueueAndLibraryCommandsUseNames(t *testing.T) {
	server := newCommandServer(t, map[string]string{
		"GET /posting-schedules/channel-queue-counts": `{"items":[{"social_account_id":"acc-1","queued":4}]}`,
		"GET /posting-schedules/queue-pauses":         `{"items":[{"social_account_id":"acc-2","paused_at":"2026-12-01T00:00:00Z"}]}`,
		"POST /accounts/acc-1/queue/pause":            `{"paused":true,"moved":0,"not_moved":0}`,
		"PUT /tags/publications/post-1":               `{}`,
		"PATCH /tags/tag-1":                           `{"id":"tag-1","name":"Release","color":"blue"}`,
		"GET /idea-board":                             `{"groups":[{"id":"col-1","name":"Filming"}],"placements":[{"group_id":"col-1","item_id":"idea-1"}]}`,
		"GET /scratchpad":                             `{"items":[{"id":"idea-1","text":"Behind the scenes"},{"id":"idea-2","text":"Interview"}],"total":2}`,
		"POST /scratchpad":                            `{"id":"idea-3"}`,
		"POST /idea-board/place":                      `{}`,
		"PUT /tags/ideas/idea-3":                      `{}`,
		"GET /post-templates":                         `{"templates":[{"id":"tpl-1","title":"Launch","body":"New: {{thing}}"}]}`,
		"PATCH /post-templates/tpl-1":                 `{"id":"tpl-1","title":"Release"}`,
	})
	run := func(args ...string) string {
		t.Helper()
		output, err := server.run(t, args...)
		if err != nil {
			t.Fatalf("%v: %v", args, err)
		}
		return output
	}
	mustContain(t, run("queue", "status"), "news    discord   4       no", "videos  youtube   0       yes")
	mustContain(t, run("queue", "pause", "news"), "paused")
	run("tag", "set", "launch", "--post-id", "post-1")
	run("tag", "update", "launch", "--name", "Release")
	filming := run("idea", "list", "--column", "filming")
	mustContain(t, filming, "Behind the scenes", "Filming")
	if strings.Contains(filming, "Interview") {
		t.Errorf("other columns listed:\n%s", filming)
	}
	run("idea", "create", "Tour", "--content", "Come in", "--column", "Filming", "--tags", "Launch")
	run("idea", "move", "idea-1", "--column", "Unassigned")
	run("template", "update", "tpl-1", "--title", "Release")

	got := make([]string, 0, len(server.writes))
	for _, write := range server.writes {
		delete(write.body, "workspace_id")
		body, _ := json.Marshal(write.body)
		got = append(got, write.method+" "+write.path+" "+string(body))
	}
	want := []string{
		`POST /accounts/acc-1/queue/pause null`,
		`PUT /tags/publications/post-1 {"tag_ids":["tag-1"]}`,
		`PATCH /tags/tag-1 {"color":"blue","name":"Release"}`,
		`POST /scratchpad {"draft_text":"Come in","text":"Tour"}`,
		`POST /idea-board/place {"group_id":"col-1","item_ids":["idea-3"]}`,
		`PUT /tags/ideas/idea-3 {"tag_ids":["tag-1"]}`,
		`POST /idea-board/place {"group_id":"","item_ids":["idea-1"]}`,
		`PATCH /post-templates/tpl-1 {"body":"New: {{thing}}","title":"Release"}`,
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("writes:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func TestImportChecksEveryRowAndRepeatsSafely(t *testing.T) {
	server := newCommandServer(t, map[string]string{
		"POST /publications":                 `{"id":"post-1","revision":1,"status":"draft"}`,
		"POST /publications/post-1/schedule": `{"message":"scheduled"}`,
		"POST /publications/post-1/queue":    `{"destinations":[]}`,
		"GET /publications/post-1":           `{"id":"post-1","revision":2,"status":"draft"}`,
		"PUT /tags/publications/post-1":      `{}`,
		"GET /media":                         `[]`,
	})
	file := func(lines ...string) string {
		path := filepath.Join(t.TempDir(), "posts.csv")
		if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	const header = "text,accounts,schedule,tags,media"
	timed, queued, draft := `"One, two",news;videos,2030-01-01T10:00:00Z,Launch,`, `Queued,news,queue,,`, `Draft,,,,`

	output, err := server.run(t, "--yes", "post", "import", file(header, timed, "Bad,nobody,,,", "Late,,queue,,", "Pic,news,,,./missing.png"))
	if err == nil || !strings.Contains(err.Error(), "3 of 4 rows have a problem") || len(server.writes) != 0 {
		t.Fatalf("err = %v, writes = %v", err, server.writes)
	}
	mustContain(t, output, "nobody", "needs an account", "missing.png not found")

	if output, err = server.run(t, "post", "import", "--dry-run", file(header, timed, queued, draft)); err != nil || len(server.writes) != 0 {
		t.Fatalf("err = %v, writes = %v", err, server.writes)
	}
	mustContain(t, output, "2030-01-01T10:00:00Z", "queue", "draft")

	keys := func(lines ...string) map[string]string {
		server.writes = nil
		if _, err := server.run(t, "--yes", "post", "import", file(append([]string{header}, lines...)...)); err != nil {
			t.Fatal(err)
		}
		found := map[string]string{}
		for _, write := range server.writes {
			if write.path == "/publications" {
				found[write.key] = fmt.Sprint(write.body["source_text"])
			}
		}
		return found
	}
	first := keys(timed, queued, draft, draft)
	paths := make([]string, 0, len(server.writes))
	for _, write := range server.writes {
		paths = append(paths, write.path)
	}
	if strings.Join(paths, " ") != "/publications /tags/publications/post-1 /publications/post-1/schedule /publications /publications/post-1/queue /publications /publications" {
		t.Errorf("paths = %v", paths)
	}
	if len(first) != 4 {
		t.Fatalf("equal rows share a key: %v", first)
	}
	server.routes["GET /publications/post-1"] = `{"id":"post-1","revision":3,"status":"scheduled"}`
	for key, text := range keys("New,,,,", draft, timed, queued) {
		if text != "New" && first[key] != text {
			t.Errorf("row %q got a new key", text)
		}
	}
	for _, write := range server.writes {
		if strings.HasSuffix(write.path, "/queue") {
			t.Error("a post that has its time was queued again")
		}
	}
}

func TestImportStopsAtTheRequestLimit(t *testing.T) {
	server := newCommandServer(t, map[string]string{"POST /publications": `{"detail":"Slow down."}`})
	server.status["POST /publications"] = http.StatusTooManyRequests
	path := filepath.Join(t.TempDir(), "posts.csv")
	if err := os.WriteFile(path, []byte("text\nOne\nTwo\nThree\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	output, err := server.run(t, "--yes", "post", "import", path)
	if err == nil || len(server.writes) != 1 {
		t.Fatalf("err = %v, writes = %d", err, len(server.writes))
	}
	mustContain(t, output, "not started")
}

func TestWebhookUsageAndKeyCommands(t *testing.T) {
	server := newCommandServer(t, map[string]string{
		"POST /webhooks":             `{"id":"wh-1","secret":"whsec_once"}`,
		"POST /webhooks/wh-1/secret": `{"id":"wh-1","secret":"whsec_second"}`,
		"PATCH /webhooks/wh-1":       `{"id":"wh-1","enabled":false,"events":["post.published"],"url":"https://example.com"}`,
		"GET /api-usage":             `{"metered":true,"quarter_hour":{"used":3,"limit":100},"day":{"used":9,"limit":1000},"month":{"used":70,"limit":20000}}`,
		"GET /workspaces/ws-1/plan":  `{"enabled":true,"plan":"team","connected_channels":2,"members":1,"limits":{"channels":15}}`,
		"POST /api-tokens":           `{"item":{"id":"tok-1","scope":"api:read","expires_at":"2030-01-01T00:00:00Z"},"token":"op_once"}`,
	})
	for _, test := range []struct {
		args  []string
		wants []string
	}{
		{[]string{"webhook", "create", "https://example.com", "--events", "post.published,post.failed"}, []string{"wh-1", "whsec_once"}},
		{[]string{"webhook", "new-secret", "wh-1"}, []string{"whsec_second"}},
		{[]string{"webhook", "update", "wh-1", "--disable"}, []string{"post.published"}},
		{[]string{"usage"}, []string{"Plan: team", "20000", "channels                       2     15", "members                        1     no limit"}},
		{[]string{"auth", "token", "create", "CI"}, []string{"op_once", "api:read"}},
	} {
		output, err := server.run(t, test.args...)
		if err != nil {
			t.Fatalf("%v: %v", test.args, err)
		}
		mustContain(t, output, test.wants...)
	}
	if enabled := server.writes[1].body["enabled"]; enabled != false {
		t.Errorf("enabled = %v", enabled)
	}
	key := server.writes[2].body
	if key["workspace_id"] != "ws-1" || key["scope"] != "api:read" || key["expires_at"] == nil {
		t.Errorf("key = %v", key)
	}
}

func TestImportPreservesBlankAltTextSlots(t *testing.T) {
	dir := t.TempDir()
	paths := []string{filepath.Join(dir, "first.png"), filepath.Join(dir, "second.png")}
	for _, path := range paths {
		if err := os.WriteFile(path, []byte("fixture"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	path := filepath.Join(dir, "posts.csv")
	if err := os.WriteFile(path, []byte("text,media,alt_text\nPhoto,"+strings.Join(paths, ";")+",;Second photo\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	output, err := newCommandServer(t, nil).run(t, "--json", "post", "import", "--dry-run", path)
	if err != nil {
		t.Fatal(err)
	}
	var rows []importRow
	if err = json.Unmarshal([]byte(output), &rows); err != nil {
		t.Fatalf("%v; output = %s", err, output)
	}
	if len(rows) != 1 || len(rows[0].AltText) != 2 || rows[0].AltText[0] != "" || rows[0].AltText[1] != "Second photo" {
		t.Fatalf("alt text slots = %+v", rows)
	}
	inputs := resolveMediaInputs(rows[0].Media, rows[0].AltText)
	if len(inputs) != 2 || inputs[0].alt != "" || inputs[1].alt != "Second photo" {
		t.Fatalf("file alt text = %+v", inputs)
	}
}

func TestPinAudienceAndDiscordCommands(t *testing.T) {
	server := newCommandServer(t, map[string]string{
		"PUT /publications/post-1/renditions/acc-1/pin":     `{"publication_id":"post-1","account_id":"acc-1","pinned":false}`,
		"GET /accounts/acc-1/audience":                      `{"breakdowns":[{"by":"country","shares":[{"value":"TW","followers":120,"percent":66.7}]}]}`,
		"GET /accounts/acc-1/discord/events":                `{"events":[{"id":"e-1","name":"Launch","starts_at":"2030-01-01T10:00:00Z","status":"scheduled","interested":3,"channel_id":"9"}]}`,
		"POST /accounts/acc-1/discord/events":               `{"id":"e-2","name":"Party","starts_at":"2030-01-02T10:00:00Z","url":"https://discord.com/events/1/e-2"}`,
		"PATCH /accounts/acc-1/discord/events/e-2":          `{"id":"e-2","name":"Party","starts_at":"2030-01-02T10:00:00Z"}`,
		"DELETE /accounts/acc-1/discord/events/e-2":         ``,
		"GET /accounts/acc-1/discord/roles":                 `{"roles":[{"id":"r-1","name":"Moderator","assignable":false,"unavailable":"This role can run the server."}]}`,
		"PUT /accounts/acc-1/discord/members/m-1/roles/r-1": ``,
	})
	run := func(args ...string) string {
		t.Helper()
		output, err := server.run(t, args...)
		if err != nil {
			t.Fatalf("%v: %v", args, err)
		}
		return output
	}
	last := func() recordedRequest { return server.writes[len(server.writes)-1] }

	mustContain(t, run("post", "unpin", "post-1", "news"), "no longer pinned")
	if last().body["pinned"] != false {
		t.Errorf("body = %v", last().body)
	}
	mustContain(t, run("analytics", "audience", "news"), "TW", "120", "66.7%")
	server.routes["GET /accounts/acc-1/audience"] = `{"breakdowns":[]}`
	mustContain(t, run("analytics", "audience", "news"), "at least 100 followers")
	mustContain(t, run("discord", "events", "news"), "e-1", "Launch", "channel 9")
	mustContain(t, run("discord", "event", "create", "news", "Party", "--start", "2030-01-02T10:00:00Z", "--end", "2030-01-02T11:00:00Z", "--location", "Here"), "https://discord.com/events/1/e-2")
	if body := last().body; body["name"] != "Party" || body["starts_at"] != "2030-01-02T10:00:00Z" || body["ends_at"] != "2030-01-02T11:00:00Z" || body["location"] != "Here" || len(body) != 4 {
		t.Errorf("body = %v", body)
	}
	run("discord", "event", "update", "news", "e-2", "--description", "")
	if body := last().body; body["description"] != "" || len(body) != 1 {
		t.Errorf("an empty description clears it: body = %v", body)
	}
	if _, err := server.run(t, "discord", "event", "update", "news", "e-2"); err == nil {
		t.Error("an update without a change was sent")
	}
	mustContain(t, run("--yes", "discord", "event", "delete", "news", "e-2"), "Deleted event e-2")
	mustContain(t, run("discord", "roles", "news"), "Moderator", "can run the server")
	mustContain(t, run("discord", "role", "add", "news", "m-1", "r-1"), "now has role r-1")
}
