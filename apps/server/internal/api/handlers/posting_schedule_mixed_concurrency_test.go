package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humaecho"
	"github.com/openpost/backend/internal/models"
	"github.com/stretchr/testify/require"
)

// Gate both inserts after their reads with a local test-only trigger. This
// deterministically overlaps the real MCP and real REST SuggestSchedule entrypoints.
func TestMixedPostingScheduleSuggestionStaysSingle(t *testing.T) {
	c := newMCPToolCaller(t)
	ctx := t.Context()
	api := humaecho.NewV4WithGroup(c.srv.echo, c.srv.echo.Group("/api/v1"), huma.DefaultConfig("Test", "1.0.0"))
	NewPostingScheduleHandler(c.srv.db, testAuthenticator{}).SuggestSchedule(api)
	rest := &workspaceTestServer{echo: c.srv.echo, db: c.srv.db, api: api}
	_, err := c.srv.db.ExecContext(ctx, "CREATE FUNCTION audit_wait_schedule() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN PERFORM pg_advisory_xact_lock(921553); RETURN NEW; END $$")
	require.NoError(t, err)
	_, err = c.srv.db.ExecContext(ctx, "CREATE TRIGGER audit_wait_schedule BEFORE INSERT ON posting_schedules FOR EACH ROW EXECUTE FUNCTION audit_wait_schedule()")
	require.NoError(t, err)
	hold, err := c.srv.db.BeginTx(ctx, nil)
	require.NoError(t, err)
	defer func() { _ = hold.Rollback() }()
	_, err = hold.ExecContext(ctx, "SELECT pg_advisory_xact_lock(921553)")
	require.NoError(t, err)
	wait := func(n int) {
		t.Helper()
		require.Eventually(t, func() bool {
			var count int
			err := c.srv.db.NewRaw("SELECT count(*) FROM pg_locks WHERE locktype = 'advisory' AND NOT granted AND database = (SELECT oid FROM pg_database WHERE datname = current_database())").Scan(ctx, &count)
			return err == nil && count >= n
		}, 10*time.Second, 10*time.Millisecond)
	}
	mcpDone := make(chan map[string]any, 1)
	go func() {
		mcpDone <- mcpCallOperation(t, c.srv, "full", "mixed", "save_posting_times", map[string]any{"workspace_id": "ws-1", "days": []any{"monday"}, "time": "10:00"})
	}()
	wait(1)
	restDone := make(chan *httptest.ResponseRecorder, 1)
	go func() {
		restDone <- rest.postJSON(t, "/api/v1/posting-schedules/suggest", map[string]any{"workspace_id": "ws-1", "posts_per_day": 1, "days": []int{1}}, "web-token")
	}()
	wait(2)
	require.NoError(t, hold.Commit())
	select {
	case response := <-mcpDone:
		require.NotEmpty(t, mcpStructuredContent(t, response)["times"])
	case <-time.After(10 * time.Second):
		t.Fatal("MCP did not finish")
	}
	select {
	case response := <-restDone:
		require.Equal(t, http.StatusOK, response.Code, response.Body.String())
	case <-time.After(10 * time.Second):
		t.Fatal("REST did not finish")
	}
	count, err := c.srv.db.NewSelect().Model((*models.PostingSchedule)(nil)).Where("workspace_id = ? AND day_of_week = 1 AND utc_hour = 10 AND utc_minute = 0", "ws-1").Count(ctx)
	require.NoError(t, err)
	t.Logf("both routes returned success, same workspace/day/time row count=%d", count)
	require.EqualValues(t, 1, count, "suggestions must not duplicate an existing time")
}
