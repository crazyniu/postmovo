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
	"github.com/openpost/backend/internal/services/trackedlinks"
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
	// The user belongs to the workspace, so only the gate can turn them away.
	_, err = db.NewInsert().Model(&models.Workspace{ID: "workspace-1", Name: "Studio", CreatedAt: time.Now().UTC()}).Exec(context.Background())
	require.NoError(t, err)
	_, err = db.NewInsert().Model(&models.WorkspaceMember{WorkspaceID: "workspace-1", UserID: "user-1", Role: models.WorkspaceRoleAdmin}).Exec(context.Background())
	require.NoError(t, err)

	e := echo.New()
	api := humaecho.NewV4WithGroup(e, e.Group("/api/v1"), huma.DefaultConfig("Test", "1.0.0"))
	InstallAdminOnlyFeatureGate(api, db, adminOnly)
	RegisterTrackedLinkRoutes(api, db, browserSessionTestAuthenticator(), trackedlinks.Config{})
	NewFeatureVisibilityHandler(browserSessionTestAuthenticator(), adminOnly, "").RegisterRoutes(api)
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
	e := featureGateServer(t, false, []string{"links"})

	rec := featureGateGet(t, e, "/api/v1/workspaces/workspace-1/links", "web-token")
	require.Equal(t, http.StatusNotFound, rec.Code, rec.Body.String())

	// Operations outside the hidden areas stay open to the same customer.
	rec = featureGateGet(t, e, "/api/v1/feature-visibility", "web-token")
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
}

func TestAdminOnlyFeatureRoutesStayOpenToTheInstanceAdmin(t *testing.T) {
	e := featureGateServer(t, true, []string{"links"})

	rec := featureGateGet(t, e, "/api/v1/workspaces/workspace-1/links", "web-token")
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
}

func TestAdminOnlyFeatureRoutesStayOpenWhenNothingIsHidden(t *testing.T) {
	e := featureGateServer(t, false, nil)

	rec := featureGateGet(t, e, "/api/v1/workspaces/workspace-1/links", "web-token")
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
}

func TestAdminOnlyFeatureRoutesKeepAuthenticationFirst(t *testing.T) {
	e := featureGateServer(t, false, []string{"links"})

	rec := featureGateGet(t, e, "/api/v1/workspaces/workspace-1/links", "")
	require.Equal(t, http.StatusUnauthorized, rec.Code, rec.Body.String())
}

func TestAdminOnlyOperationMatchesPathTemplates(t *testing.T) {
	all := []string{"app_branding", "links", "messages", "creative_tools", "stock_media", "sso", "organization_settings"}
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
		// The app still reads its own branding.
		{http.MethodGet, "/app-branding/{workspace_id}", false},
		{http.MethodPut, "/app-branding/{workspace_id}", true},
		{http.MethodGet, "/organizations/{organization_id}/identity-providers", true},
		{http.MethodPost, "/organizations/{organization_id}/identity-providers", true},
		{http.MethodPatch, "/organizations/{organization_id}/identity-providers/{provider_id}", true},
		{http.MethodPut, "/organizations/{organization_id}/sso-policy", true},
		{http.MethodPut, "/engagement/triage", true},
		{http.MethodGet, "/engagement/triage", false},
		// Hidden organization pages share these with pages customers use, or only
		// their organization's owner can call them.
		{http.MethodPost, "/posting-schedules", false},
		{http.MethodPatch, "/workspaces/{id}/settings", false},
		{http.MethodPatch, "/workspaces/{id}/members/{user_id}", false},
		{http.MethodPatch, "/organizations/{id}/members/{user_id}", false},
		{http.MethodPost, "/organizations/{id}/ownership-transfer", false},
		{http.MethodPost, "/organization-ownership-transfers/accept", false},
		{http.MethodDelete, "/organizations/{id}", false},
		{http.MethodDelete, "/auth/account", false},
	} {
		require.Equal(t, tc.hidden, adminOnlyOperation(all, tc.method, tc.path), "%s %s", tc.method, tc.path)
	}
	require.False(t, adminOnlyOperation([]string{"media_library"}, http.MethodGet, "/workspaces/{workspace_id}/links"))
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
	require.Contains(t, everything, "list_tracked_links")

	srv.handler.SetAdminOnlyFeatures([]string{"links", "creative_tools"})
	resp = srv.request(t, "web-token", map[string]any{"jsonrpc": "2.0", "id": 2, "method": "tools/list"})
	visible := listedMCPTools(t, resp)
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
	srv.handler.SetAdminOnlyFeatures([]string{"media_library", "links"})

	resp := srv.request(t, "web-token", map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/list"})
	visible := listedMCPTools(t, resp)
	require.Contains(t, visible, "list_tracked_links")
}
