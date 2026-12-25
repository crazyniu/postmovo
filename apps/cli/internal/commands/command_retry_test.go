package commands

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"testing"

	"github.com/zalando/go-keyring"

	"github.com/openpost/cli/internal/api"
)

func TestCLIErrorOnlyRecommendsSafeCommandRetry(t *testing.T) {
	for _, tc := range []struct {
		name, route string
		args        []string
		status      int
		wantRetry   bool
		wantWrites  int
	}{
		{"ambiguous unkeyed webhook create", "POST /webhooks", []string{"webhook", "create", "https://example.com", "--events", "post.published"}, 502, false, 1},
		{"rate-limited first write", "POST /webhooks", []string{"webhook", "create", "https://example.com", "--events", "post.published"}, 429, true, 1},
		{"safe webhook read", "GET /webhooks", []string{"webhook", "list"}, 502, true, 0},
		{"account settings only read", "POST /capabilities/resolve", []string{"account", "settings", "news"}, 502, true, 1},
		{"successful create then schedule rate-limited", "POST /publications/post-1/schedule", []string{"post", "create", "--content", "Hello", "--accounts", "news", "--schedule", "2030-01-01T10:00:00Z"}, 429, false, 2},
		{"successful create then status lost", "GET /publications/post-1", []string{"post", "create", "--content", "Hello", "--accounts", "news", "--schedule", "2030-01-01T10:00:00Z"}, 502, false, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := newCommandServer(t, map[string]string{
				"GET /webhooks":                      "{}",
				"POST /webhooks":                     "{}",
				"POST /capabilities/resolve":         "{}",
				"POST /publications":                 `{"id":"post-1","revision":3}`,
				"POST /publications/post-1/schedule": `{}`,
				"GET /publications/post-1":           "{}",
			})
			server.status[tc.route] = tc.status
			t.Setenv("POSTMOVO_CONFIG_DIR", t.TempDir())
			keyring.MockInit()
			oldArgs, oldErr := os.Args, os.Stderr
			read, write, err := os.Pipe()
			if err != nil {
				t.Fatal(err)
			}
			defer read.Close()
			defer func() { os.Args, os.Stderr = oldArgs, oldErr; write.Close() }()
			os.Args = append([]string{"postmovo", "--json", "--instance", server.URL, "--token", "op_cli_test", "--workspace", "Production"}, tc.args...)
			os.Stderr = write
			code := Main("test")
			write.Close()
			data, err := io.ReadAll(read)
			if err != nil {
				t.Fatal(err)
			}
			var report map[string]errorReport
			if err = json.Unmarshal(data, &report); err != nil {
				t.Fatalf("stderr = %s; err = %v", data, err)
			}
			if code != 1 || report["error"].Retryable != tc.wantRetry || len(server.writes) != tc.wantWrites {
				t.Fatalf("exit = %d, retry = %t, writes = %d; want retry = %t, writes = %d; stderr = %s", code, report["error"].Retryable, len(server.writes), tc.wantRetry, tc.wantWrites, data)
			}
		})
	}
}

func TestCLIErrorPreservesExplicitKeyedRecoveryAfterWrite(t *testing.T) {
	var out bytes.Buffer
	reportError(&out, true, createError("stable-key", &api.Error{StatusCode: 502}), true)
	var report map[string]errorReport
	if err := json.Unmarshal(out.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	if got := report["error"]; !got.Retryable || got.RequestID != "stable-key" {
		t.Fatalf("keyed recovery lost: %+v", got)
	}
}
