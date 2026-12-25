package commands

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
)

func TestRawAPIAllReadsOffsetOnlyFeedsWithoutExplicitOffset(t *testing.T) {
	// Mirrors GET /feeds/items: default offset zero, fixed page of 100,
	// only items in the response (no total, cursor or paging headers).
	items := make([]map[string]string, 101)
	for i := range items {
		items[i] = map[string]string{"id": fmt.Sprintf("item-%d", i+1)}
	}
	var offsets []int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/v1/feeds/items" || r.URL.Query().Get("workspace_id") != "ws-1" || r.URL.Query().Get("feed_id") != "feed-1" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL)
			http.NotFound(w, r)
			return
		}
		offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
		offsets = append(offsets, offset)
		if len(offsets) > 5 {
			t.Error("too many pages")
			http.Error(w, "stop", 400)
			return
		}
		start := min(len(items), offset)
		end := min(len(items), start+100)
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]any{"items": items[start:end]}); err != nil {
			t.Error(err)
		}
	}))
	t.Cleanup(server.Close)
	run := func(flags ...string) []map[string]string {
		t.Helper()
		args := append([]string{"--instance", server.URL, "--token", "op_cli_test", "api", "GET", "/feeds/items", "-q", "workspace_id=ws-1", "-q", "feed_id=feed-1"}, flags...)
		output, err := executeRootCaptureStdout(t, args...)
		if err != nil {
			t.Fatal(err)
		}
		var page struct {
			Items []map[string]string `json:"items"`
		}
		if err := json.Unmarshal([]byte(output), &page); err != nil {
			t.Fatal(err)
		}
		return page.Items
	}
	if got := run(); len(got) != 100 || fmt.Sprint(offsets) != "[0]" {
		t.Fatalf("one page got %d; offsets %v", len(got), offsets)
	}
	offsets = nil
	if got := run("--all"); len(got) != 101 || got[len(got)-1]["id"] != "item-101" || fmt.Sprint(offsets) != "[0 100 101]" {
		t.Errorf("all got %d; offsets %v", len(got), offsets)
	}
	offsets = nil
	if got := run("--all", "-q", "offset=100"); len(got) != 1 || got[0]["id"] != "item-101" || fmt.Sprint(offsets) != "[100 101]" {
		t.Errorf("all from explicit offset got %d; offsets %v", len(got), offsets)
	}
}
