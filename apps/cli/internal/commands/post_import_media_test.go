package commands

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestImportChecksEveryExistingMediaIDBeforeWriting(t *testing.T) {
	server := newCommandServer(t, map[string]string{
		"GET /media":         `{"media":[{"id":"known"}],"total":1}`,
		"POST /publications": `{"id":"post-1","revision":1}`,
	})
	file := filepath.Join(t.TempDir(), "posts.csv")
	if err := os.WriteFile(file, []byte("text,media\nFirst,\nSecond,missing-id\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, dry := range []bool{true, false} {
		server.writes = nil
		args := []string{"--yes", "post", "import", file}
		if dry {
			args = append(args, "--dry-run")
		}
		output, err := server.run(t, args...)
		if err == nil || len(server.writes) != 0 {
			t.Errorf("dry-run=%t: err=%v writes=%d output=%s", dry, err, len(server.writes), output)
		}
		if !strings.Contains(output, "missing-id") {
			t.Errorf("missing media not identified: %s", output)
		}
	}
}

func TestCLIResolvesMediaIDBeyondNewestPage(t *testing.T) {
	var offsets []string
	var writes int
	first := make([]map[string]string, 200)
	for i := range first {
		first[i] = map[string]string{"id": fmt.Sprintf("recent-%d", i)}
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		route := r.Method + " " + strings.TrimPrefix(r.URL.Path, "/api/v1")
		switch route {
		case "GET /workspaces":
			_, _ = w.Write([]byte(`[{"id":"ws-1","name":"Production"}]`))
		case "GET /workspaces/ws-1/settings":
			_, _ = w.Write([]byte(`{"timezone":"UTC"}`))
		case "GET /accounts":
			_, _ = w.Write([]byte("[]"))
		case "GET /media":
			q := r.URL.Query()
			if q.Get("workspace_id") != "ws-1" {
				t.Error("wrong workspace")
			}
			if q.Has("lifecycle") || q.Has("asset_kind") {
				t.Errorf("looked outside the library: %s", r.URL.RawQuery)
			}
			offset := q.Get("offset")
			offsets = append(offsets, offset)
			page := first
			if offset == "200" {
				page = []map[string]string{{"id": "old-media"}}
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"media": page, "total": 201})
		case "POST /publications":
			writes++
			var body struct {
				Media []struct {
					MediaID string `json:"media_id"`
				} `json:"media"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Error(err)
			}
			if len(body.Media) != 1 || body.Media[0].MediaID != "old-media" {
				t.Errorf("media = %+v", body.Media)
			}
			_, _ = w.Write([]byte(`{"id":"post-1","revision":1}`))
		default:
			t.Errorf("unexpected request %s", route)
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	base := []string{"--instance", server.URL, "--token", "op_cli_test", "--workspace", "Production", "--yes"}
	file := filepath.Join(t.TempDir(), "posts.csv")
	if err := os.WriteFile(file, []byte("text,media\nWith image,old-media\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"post", "create", "--content", "With image", "--media", "old-media"}, {"post", "import", file}} {
		writes = 0
		offsets = nil
		if _, err := executeRootCaptureStdout(t, append(append([]string{}, base...), args...)...); err != nil || writes != 1 || len(offsets) != 2 || offsets[1] != "200" {
			t.Errorf("args=%v err=%v writes=%d offsets=%v", args, err, writes, offsets)
		}
	}
}
