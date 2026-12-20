package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humaecho"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/testdb"
)

func featureGateServer(t *testing.T, isAdmin bool, adminOnly []string) *echo.Echo {
	t.Helper()
	db := testdb.New(t)
	_, err := db.NewInsert().Model(&models.User{
		ID:           "user-1",
		Email:        "user@example.com",
		PasswordHash: "hash",
		IsAdmin:      isAdmin,
		CreatedAt:    time.Now().UTC(),
	}).Exec(context.Background())
	require.NoError(t, err)

	e := echo.New()
	api := humaecho.NewV4WithGroup(e, e.Group("/api/v1"), huma.DefaultConfig("Test", "1.0.0"))
	InstallAdminOnlyFeatureGate(api, db, adminOnly)
	NewPromptHandler(db, browserSessionTestAuthenticator()).ListPrompts(api)
	NewFeatureVisibilityHandler(db, browserSessionTestAuthenticator(), adminOnly).RegisterRoutes(api)
	return e
}

func featureGateGet(t *testing.T, e *echo.Echo, path, token string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	return rec
}

func TestAdminOnlyFeatureRoutesAreNotFoundForCustomers(t *testing.T) {
	e := featureGateServer(t, false, []string{"studio"})

	rec := featureGateGet(t, e, "/api/v1/prompts", "web-token")
	require.Equal(t, http.StatusNotFound, rec.Code, rec.Body.String())

	// Operations outside the hidden areas stay open to the same customer.
	rec = featureGateGet(t, e, "/api/v1/feature-visibility", "web-token")
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
}

func TestAdminOnlyFeatureRoutesStayOpenToTheInstanceAdmin(t *testing.T) {
	e := featureGateServer(t, true, []string{"studio"})

	rec := featureGateGet(t, e, "/api/v1/prompts", "web-token")
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
}

func TestAdminOnlyFeatureRoutesStayOpenWhenNothingIsHidden(t *testing.T) {
	e := featureGateServer(t, false, nil)

	rec := featureGateGet(t, e, "/api/v1/prompts", "web-token")
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
}

func TestAdminOnlyFeatureRoutesKeepAuthenticationFirst(t *testing.T) {
	e := featureGateServer(t, false, []string{"studio"})

	rec := featureGateGet(t, e, "/api/v1/prompts", "")
	require.Equal(t, http.StatusUnauthorized, rec.Code, rec.Body.String())
}

func TestAdminOnlyOperationMatchesPathTemplates(t *testing.T) {
	all := []string{"themes", "app_branding", "links", "messages", "creative_tools", "stock_media"}
	for _, tc := range []struct {
		method, path string
		hidden       bool
	}{
		{http.MethodGet, "/workspaces/{workspace_id}/links", true},
		{http.MethodPatch, "/workspaces/{workspace_id}/links/{id}", true},
		{http.MethodGet, "/workspaces/{id}", false},
		{http.MethodGet, "/accounts/{account_id}/messaging/x", true},
		{http.MethodGet, "/accounts/{id}", false},
		{http.MethodGet, "/memes/templates", true},
		{http.MethodGet, "/stock-media/search", true},
		// Instagram text posts publish as text cards, so their preview stays open.
		{http.MethodPost, "/publications/preview-text-card", false},
		// Insights renders its share image through its own route.
		{http.MethodPost, "/insights/share-card", false},
		// The app still resolves its own theme and branding.
		{http.MethodGet, "/themes/available", false},
		{http.MethodGet, "/themes/resolved", false},
		{http.MethodGet, "/theme-settings", false},
		{http.MethodGet, "/app-branding/{workspace_id}", false},
		{http.MethodGet, "/themes", true},
		{http.MethodGet, "/themes/{id}/revisions", true},
		{http.MethodPost, "/themes", true},
		// Customers pick their workspace's theme; Theme Studio and the organization default stay closed.
		{http.MethodPut, "/theme-assignments/{workspace_id}", false},
		{http.MethodPut, "/theme-settings/organization", true},
		{http.MethodPut, "/app-branding/{workspace_id}", true},
	} {
		require.Equal(t, tc.hidden, adminOnlyOperation(all, tc.method, tc.path), "%s %s", tc.method, tc.path)
	}
	require.False(t, adminOnlyOperation([]string{"studio"}, http.MethodGet, "/workspaces/{workspace_id}/links"))
	// Free stock is its own area, so it stays open while the other creative tools are hidden.
	require.False(t, adminOnlyOperation([]string{"creative_tools"}, http.MethodGet, "/stock-media/search"))
}

func listedMCPTools(t *testing.T, resp *httptest.ResponseRecorder) []string {
	t.Helper()
	require.Equal(t, http.StatusOK, resp.Code, resp.Body.String())
	var listed map[string]any
	require.NoError(t, json.Unmarshal(resp.Body.Bytes(), &listed))
	return mcpToolNames(t, listed)
}

func TestMCPHidesAdminOnlyToolsFromCustomers(t *testing.T) {
	srv := newMCPTestServer(t)
	resp := srv.request(t, "web-token", map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/list"})
	everything := listedMCPTools(t, resp)
	require.Contains(t, everything, "video_edit")
	require.Contains(t, everything, "list_tracked_links")

	srv.handler.SetAdminOnlyFeatures([]string{"studio", "links", "creative_tools"})
	resp = srv.request(t, "web-token", map[string]any{"jsonrpc": "2.0", "id": 2, "method": "tools/list"})
	visible := listedMCPTools(t, resp)
	require.NotContains(t, visible, "video_edit")
	require.NotContains(t, visible, "editor_sessions")
	require.NotContains(t, visible, "list_tracked_links")
	require.Contains(t, visible, "create_post")
	// Instagram text posts publish as text cards, so their preview is not a creative tool.
	require.Contains(t, visible, "preview_text_card")

	// A hidden tool cannot be called directly, through query_operation, or found.
	for _, call := range []map[string]any{
		{"name": "list_tracked_links", "arguments": map[string]any{"workspace_id": "workspace-1"}},
		{"name": mcpToolQuery, "arguments": map[string]any{"operation": "list_tracked_links", "arguments": map[string]any{"workspace_id": "workspace-1"}}},
	} {
		resp = srv.request(t, "web-token", map[string]any{"jsonrpc": "2.0", "id": 3, "method": "tools/call", "params": call})
		require.Equal(t, http.StatusOK, resp.Code, resp.Body.String())
		require.Contains(t, resp.Body.String(), `unknown tool \"list_tracked_links\"`)
	}
	resp = srv.request(t, "web-token", map[string]any{"jsonrpc": "2.0", "id": 4, "method": "tools/call", "params": map[string]any{
		"name": mcpToolSearch, "arguments": map[string]any{"query": "tracked links", "limit": 10},
	}})
	require.Equal(t, http.StatusOK, resp.Code, resp.Body.String())
	require.NotContains(t, resp.Body.String(), `"name":"list_tracked_links"`)
	require.Contains(t, resp.Body.String(), `"operations"`)
}

func TestMCPShowsAdminOnlyToolsToTheInstanceAdmin(t *testing.T) {
	srv := newMCPTestServer(t)
	_, err := srv.db.NewUpdate().Model((*models.User)(nil)).Set("is_admin = ?", true).Where("id = ?", "user-1").Exec(context.Background())
	require.NoError(t, err)
	srv.handler.SetAdminOnlyFeatures([]string{"studio", "links"})

	resp := srv.request(t, "web-token", map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/list"})
	visible := listedMCPTools(t, resp)
	require.Contains(t, visible, "video_edit")
	require.Contains(t, visible, "list_tracked_links")
}
