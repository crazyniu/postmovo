package commands

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestAPICommandSendsAnyRequest(t *testing.T) {
	server := newCommandServer(t, map[string]string{
		"GET /engagement":     `{"items":[{"id":"c-1"}],"total":1}`,
		"PATCH /webhooks/w-1": `{"id":"w-1"}`,
		"DELETE /tags/tag-1":  ``,
		"GET /export":         "day,views\n1,2\n",
		"GET /openapi.json": `{"paths":{"/tags":{"get":{"summary":"List tags","parameters":[{"name":"workspace_id","in":"query"}]},"post":{"summary":"Create a tag"}},
			"/webhooks/{id}":{"patch":{"summary":"Change a webhook"},"parameters":[]}}}`,
	})
	file := filepath.Join(t.TempDir(), "body.json")
	if err := os.WriteFile(file, []byte(`{"workspace_id":"{workspace_id}"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		args  []string
		wants []string
	}{
		{[]string{"api", "get", "/v1/engagement", "-q", "workspace_id={workspace_id}", "-q", "search=a&b=c", "--all"}, []string{`"c-1"`}},
		{[]string{"api", "PATCH", "/webhooks/w-1", "--body", "@" + file, "--idempotency-key", "once"}, []string{`"w-1"`}},
		{[]string{"--yes", "api", "DELETE", "/tags/tag-1"}, nil},
		{[]string{"api", "GET", "/export"}, []string{"day,views\n1,2\n"}},
		{[]string{"api", "list", "TAG", "create"}, []string{"POST", "/tags", "Create a tag"}},
	} {
		output, err := server.run(t, test.args...)
		if err != nil {
			t.Fatalf("%v: %v", test.args, err)
		}
		mustContain(t, output, test.wants...)
		if test.args[1] == "list" && strings.Contains(output, "List tags") {
			t.Errorf("every word must match:\n%s", output)
		}
	}
	for _, read := range server.reads {
		if read.path == "/engagement" && (read.query["workspace_id"][0] != "ws-1" || read.query["search"][0] != "a&b=c") {
			t.Errorf("query = %v", read.query)
		}
	}
	if patch := server.writes[0]; patch.body["workspace_id"] != "ws-1" || patch.key != "once" {
		t.Errorf("patch = %+v", patch)
	}

	writes := len(server.writes)
	for _, args := range [][]string{
		{"api", "GET", "https://example.com/tags"}, {"api", "GET", "/tags?limit=1"}, {"api", "GET", "/../admin"}, {"api", "TRACE", "/tags"},
		{"api", "GET", "/tags", "--body", "{}"}, {"api", "POST", "/tags", "--all"}, {"api", "POST", "/tags", "--body", "{no"},
		{"api", "GET", "/tags", "-q", "limit"}, {"--json", "api", "DELETE", "/tags/tag-1"},
	} {
		if _, err := server.run(t, args...); err == nil {
			t.Errorf("%v was accepted", args)
		}
	}
	if len(server.writes) != writes {
		t.Error("a refused command wrote something")
	}
}

func TestListsReadEveryPageWithAll(t *testing.T) {
	server := newCommandServer(t, map[string]string{
		"GET /publications":        `[{"id":"p-1"}]`,
		"GET /jobs":                `[{"id":"j-1"}]`,
		"GET /media":               `{"media":[{"id":"m-1"}],"total":1}`,
		"GET /engagement":          `{"items":[{"id":"c-1"}],"total":1}`,
		"GET /publication-reviews": `{"items":[{"id":"r-1","publication_id":"p-1"}],"has_more":true,"next_cursor":"r-1"}`,
	})
	for _, command := range [][]string{{"post", "list"}, {"jobs", "list"}, {"media", "list"}, {"inbox", "list"}} {
		if _, err := server.run(t, append(command, "--all")...); err != nil {
			t.Fatalf("%v: %v", command, err)
		}
		if last := server.reads[len(server.reads)-1]; last.query["limit"][0] != "100" {
			t.Errorf("%v read %v", command, last.query)
		}
	}
	output, err := server.run(t, "approval", "list", "--cursor", "r-0")
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, output, "Next page: --cursor r-1")
	if last := server.reads[len(server.reads)-1]; last.query["cursor"][0] != "r-0" {
		t.Errorf("read %v", last.query)
	}
	for _, args := range [][]string{{"inbox", "list", "--all", "--cursor", "x"}, {"jobs", "list", "--all", "--offset", "5"}, {"approval", "list", "--all", "--post", "p-1"}} {
		if _, err := server.run(t, args...); err == nil {
			t.Errorf("%v was accepted", args)
		}
	}
}

func TestPostWaitReportsTheResultOfEveryChannel(t *testing.T) {
	postPollInterval = time.Millisecond
	t.Cleanup(func() { postPollInterval = 5 * time.Second })
	server := newCommandServer(t, nil)
	for _, test := range []struct{ name, variants, status, want string }{
		{"published", `{"platform":"x","status":"published"},{"platform":"youtube","status":"scheduled","awaiting_approval":true},{"platform":"instagram","status":"scheduled","delivery_mode":"reminder"}`, "publishing", ""},
		{"failed", `{"platform":"x","status":"published"},{"platform":"discord","status":"failed"}`, "failed", "failed on discord"},
		{"tries again", `{"platform":"discord","status":"failed","error_retry_at":"2030-01-01T00:00:00Z"}`, "failed", "still failed after"},
		{"on its way", `{"platform":"x","status":"publishing"}`, "publishing", "still publishing after"},
		{"draft", `{"platform":"x","status":"draft"}`, "draft", "is a draft"},
	} {
		t.Run(test.name, func(t *testing.T) {
			server.routes["GET /publications/p-1"] = `{"id":"p-1","status":"` + test.status + `","renditions":[` + test.variants + `]}`
			output, err := server.run(t, "--json", "post", "wait", "p-1", "--timeout", "300ms")
			if test.want == "" {
				if err != nil || !json.Valid([]byte(output)) {
					t.Fatalf("%v\n%s", err, output)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Errorf("err = %v, want %q", err, test.want)
			}
		})
	}
}

func TestWebhookTestAndNewBoard(t *testing.T) {
	server := newCommandServer(t, map[string]string{
		"POST /webhooks/wh-1/test":                                   `{"id":"d-1","status":"delivered","response_status":204}`,
		"POST /accounts/acc-1/publishing-options/pinterest_sections": `{"value":"s-1","label":"Soups"}`,
	})
	output, err := server.run(t, "webhook", "test", "wh-1")
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, output, "status 204")
	server.routes["POST /webhooks/wh-1/test"] = `{"id":"d-2","status":"failed","response_status":500,"last_error":"webhook returned HTTP 500"}`
	if _, err := server.run(t, "webhook", "test", "wh-1"); err == nil || !strings.Contains(err.Error(), "HTTP 500") {
		t.Errorf("err = %v", err)
	}
	output, err = server.run(t, "account", "create-option", "news", "pinterest_sections", "Soups", "--board", "7")
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, output, "s-1", "Soups")
	if body := server.writes[len(server.writes)-1].body; body["name"] != "Soups" || body["context"] != "7" || len(body) != 2 {
		t.Errorf("body = %v", body)
	}
}
