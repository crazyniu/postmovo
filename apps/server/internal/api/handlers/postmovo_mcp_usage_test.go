package handlers

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/postmovoplans"
)

func TestGetUsageReportsUsedLimitAndRemaining(t *testing.T) {
	t.Parallel()
	srv := newMCPTestServer(t)

	empty := mcpRequireToolSuccess(t, srv, "usage-none", "get_usage", map[string]any{"workspace_id": "ws-1"})
	require.Empty(t, empty["structuredContent"].(map[string]any)["metrics"])

	plans := postmovoplans.NewService(srv.db)
	srv.handler.entitlement = plans
	_, err := plans.SetPlan(t.Context(), "organization-1", postmovoplans.Essentials, 0, "monthly")
	require.NoError(t, err)
	now := time.Now().UTC()
	month := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	counters := []models.UsageCounter{
		{WorkspaceID: "ws-1", Metric: "published_posts_monthly", PeriodStart: month, Value: 4},
		{WorkspaceID: "ws-2", Metric: "published_posts_monthly", PeriodStart: month, Value: 8},
		{WorkspaceID: "ws-1", Metric: "tracked_links_monthly", PeriodStart: month, Value: 2},
		{WorkspaceID: "ws-1", Metric: "published_posts_monthly", PeriodStart: month.AddDate(0, -1, 0), Value: 50},
	}
	_, err = srv.db.NewInsert().Model(&counters).Exec(t.Context())
	require.NoError(t, err)

	result := mcpRequireToolSuccess(t, srv, "usage", "get_usage", map[string]any{"workspace_id": "ws-1"})
	usage := result["structuredContent"].(map[string]any)
	require.Equal(t, "essentials", usage["plan_id"])
	metrics := usage["metrics"].([]any)
	require.Len(t, metrics, 7)
	storage := metrics[0].(map[string]any)
	require.Equal(t, "media_bytes_stored", storage["metric"])
	require.EqualValues(t, 20<<30, storage["limit"])
	// The organization's workspaces share one plan, so ws-2's posts count too.
	require.Equal(t, map[string]any{"metric": "published_posts_monthly", "used": float64(12)}, metrics[1])
	require.Equal(t, map[string]any{"metric": "social_accounts", "used": float64(2), "limit": float64(5), "remaining": float64(3)}, metrics[2])
	require.Equal(t, "team_members", metrics[3].(map[string]any)["metric"])
	require.Equal(t, map[string]any{"metric": "tracked_links_monthly", "used": float64(2)}, metrics[4])
	require.Equal(t, map[string]any{"metric": "x_posts", "used": float64(0), "limit": float64(100), "remaining": float64(100)}, metrics[5])
	require.Equal(t, map[string]any{"metric": "x_replies", "used": float64(0), "limit": float64(100), "remaining": float64(100)}, metrics[6])
}

func TestGetUsageFollowsThePlan(t *testing.T) {
	t.Parallel()
	srv := newMCPTestServer(t)
	plans := postmovoplans.NewService(srv.db)
	srv.handler.entitlement = plans
	free := mcpRequireToolSuccess(t, srv, "usage-free", "get_usage", map[string]any{"workspace_id": "ws-1"})
	result := free["structuredContent"].(map[string]any)
	require.Equal(t, "free", result["plan_id"])
	require.Contains(t, result["metrics"], map[string]any{"metric": "social_accounts", "used": float64(2), "limit": float64(3), "remaining": float64(1)})
	_, err := plans.SetPlan(t.Context(), "organization-1", postmovoplans.Essentials, 0, "monthly")
	require.NoError(t, err)
	paid := mcpRequireToolSuccess(t, srv, "usage-paid", "get_usage", map[string]any{"workspace_id": "ws-2"})
	result = paid["structuredContent"].(map[string]any)
	require.Equal(t, "essentials", result["plan_id"])
	require.Contains(t, result["metrics"], map[string]any{"metric": "social_accounts", "used": float64(2), "limit": float64(5), "remaining": float64(3)})
}
