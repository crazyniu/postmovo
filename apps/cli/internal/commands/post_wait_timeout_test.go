package commands

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestPostWaitTimeoutBoundsTheReadItself(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/publications/p-1" {
			t.Errorf("unexpected request %s", r.URL)
			http.NotFound(w, r)
			return
		}
		select {
		case <-r.Context().Done():
			return
		case <-time.After(150 * time.Millisecond):
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"id":"p-1","status":"published","renditions":[{"platform":"x","status":"published"}]}`))
		}
	}))
	t.Cleanup(server.Close)
	output, err := executeRootCaptureStdout(t, "--instance", server.URL, "--token", "op_cli_test", "post", "wait", "p-1", "--timeout", "30ms")
	if err == nil || !strings.Contains(err.Error(), "30ms") || strings.Contains(output, "published") {
		t.Fatalf("wait reported success beyond deadline: output %q, error %v", output, err)
	}
}

func TestPostWaitDoesNotReturnBeforeShortDeadline(t *testing.T) {
	server := newCommandServer(t, map[string]string{"GET /publications/p-1": `{"id":"p-1","status":"publishing","renditions":[{"platform":"x","status":"publishing"}]}`})
	start := time.Now()
	_, err := server.run(t, "post", "wait", "p-1", "--timeout", "40ms")
	if err == nil || !strings.Contains(err.Error(), "still publishing after 40ms") {
		t.Fatalf("unexpected wait error %v", err)
	}
	if elapsed := time.Since(start); elapsed < 35*time.Millisecond {
		t.Errorf("reported 40ms timeout after only %s", elapsed)
	}
}
