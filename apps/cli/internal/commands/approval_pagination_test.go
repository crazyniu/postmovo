package commands

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestApprovalListCanContinueAnInboxPage(t *testing.T) {
	const endpoint = "GET /publication-reviews"
	const first = `{"items":[{"publication_id":"post-1","current":true}],"has_more":true,"next_cursor":"opaque&cursor"}`
	const second = `{"items":[{"publication_id":"post-101","current":true}],"has_more":false}`
	server := newCommandServer(t, map[string]string{endpoint: first})
	output, err := server.run(t, "approval", "list")
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, output, "post-1", "Next page: --cursor opaque&cursor")
	q := server.reads[len(server.reads)-1].query
	if q["workspace_id"][0] != "ws-1" || len(q["cursor"]) != 0 {
		t.Fatalf("first-page query %v", q)
	}
	jsonOutput, err := server.run(t, "--json", "approval", "list")
	if err != nil {
		t.Fatal(err)
	}
	var obj map[string]any
	if json.Unmarshal([]byte(jsonOutput), &obj) != nil || obj["next_cursor"] != "opaque&cursor" || obj["has_more"] != true {
		t.Fatalf("JSON response %s", jsonOutput)
	}
	server.routes[endpoint] = second
	output, err = server.run(t, "approval", "list", "--cursor", "opaque&cursor")
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, output, "post-101")
	if strings.Contains(output, "Next page") {
		t.Fatalf("last page shows continuation: %s", output)
	}
	q = server.reads[len(server.reads)-1].query
	if q["workspace_id"][0] != "ws-1" || q["cursor"][0] != "opaque&cursor" {
		t.Fatalf("second-page query %v", q)
	}
}

func TestApprovalListKeepsPostHistoryAndLegacyWarning(t *testing.T) {
	server := newCommandServer(t, map[string]string{
		"GET /publication-reviews":         `{"items":[],"has_more":true}`,
		"GET /publications/post-1/reviews": `[{"publication_id":"post-1","decision":"approved"}]`,
	})
	output, err := server.run(t, "approval", "list")
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, output, "More posts wait for approval than are shown.")
	if strings.Contains(output, "Next page") {
		t.Fatalf("invented legacy cursor: %s", output)
	}
	output, err = server.run(t, "approval", "list", "--post", "post-1")
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, output, "post-1", "approved")
	before := len(server.reads)
	if _, err := server.run(t, "approval", "list", "--post", "post-1", "--cursor", "cursor"); err == nil {
		t.Fatal("post history accepted inbox cursor")
	}
	if len(server.reads) != before {
		t.Fatalf("incompatible flags contacted API: %v", server.reads[before:])
	}
}

func TestApprovalListReportsInvalidCursor(t *testing.T) {
	const endpoint = "GET /publication-reviews"
	server := newCommandServer(t, map[string]string{endpoint: `{"detail":"cursor is not a next_cursor of this list"}`})
	server.status[endpoint] = 400
	output, err := server.run(t, "approval", "list", "--cursor", "wrong")
	if err == nil || !strings.Contains(err.Error(), "cursor is not a next_cursor of this list") {
		t.Fatalf("output %q, error %v", output, err)
	}
	if strings.Contains(output, "Next page") || strings.Contains(output, "POST") {
		t.Fatalf("refused cursor printed rows: %s", output)
	}
}
