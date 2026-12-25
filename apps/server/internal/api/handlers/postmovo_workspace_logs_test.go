package handlers

import (
	"encoding/json"
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/entitlements"
)

func TestWorkspaceLogsShowOthersOnlyToPeopleWhoMayEdit(t *testing.T) {
	t.Parallel()
	authenticator := workspaceTestAuthenticator{
		"admin-token":    {UserID: "user-1", Email: "user@example.com"},
		"viewer-token":   {UserID: "viewer-1", Email: "viewer@example.com"},
		"stranger-token": {UserID: "stranger-1", Email: "stranger@example.com"},
	}
	srv := newWorkspaceTestServerWithAuthenticator(t, entitlements.NewSelfHostedService(), authenticator)
	seedWorkspaceUserAndMember(t, srv.db, "user-1", "user@example.com", models.WorkspaceRoleAdmin)
	now := time.Now().UTC()
	for _, record := range []any{
		&models.User{ID: "viewer-1", Email: "viewer@example.com", PasswordHash: "hash", CreatedAt: now},
		&models.User{ID: "stranger-1", Email: "stranger@example.com", PasswordHash: "hash", CreatedAt: now},
		&models.WorkspaceMember{WorkspaceID: "ws-1", UserID: "viewer-1", Role: models.WorkspaceRoleViewer},
		&models.SocialAccount{ID: "channel", WorkspaceID: "ws-1", Slug: "shop", Platform: "bluesky", AccountID: "did", AccountUsername: "shop.example", AccessTokenEnc: []byte("x"), IsActive: true, CreatedAt: now},
		&models.MCPToolCall{ID: "call", UserID: "viewer-1", WorkspaceID: "ws-1", ToolName: "list_posts", Status: "success", CreatedAt: now},
	} {
		_, err := srv.db.NewInsert().Model(record).Exec(t.Context())
		require.NoError(t, err)
	}
	NewWorkspaceLogsHandler(srv.db, authenticator).RegisterRoutes(srv.api)

	address := func(path string, from time.Time, more string) string {
		period := url.Values{"from": {from.Format(time.RFC3339)}, "to": {now.Add(time.Minute).Format(time.RFC3339)}}
		return "/api/v1/workspaces/ws-1/logs" + path + "?" + period.Encode() + more
	}
	kinds := func(token string) []string {
		t.Helper()
		rec := srv.getJSON(t, address("", now.Add(-time.Hour), ""), token)
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		var page struct{ Entries []WorkspaceLogEntry }
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &page))
		found := make([]string, len(page.Entries))
		for index, entry := range page.Entries {
			found[index] = entry.Kind
		}
		return found
	}
	require.Equal(t, []string{"connection"}, kinds("admin-token"), "calls belong to the person who made them")
	require.Equal(t, []string{"tool"}, kinds("viewer-token"))
	require.NotEqual(t, http.StatusOK, srv.getJSON(t, address("", now.Add(-time.Hour), ""), "stranger-token").Code)

	rec := srv.getJSON(t, address("/summary", now.Add(-time.Hour), "&bars=4"), "admin-token")
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Contains(t, rec.Body.String(), `"total":1`)
	require.Equal(t, http.StatusBadRequest, srv.getJSON(t, address("", now.Add(-time.Hour), "&kinds=nothing"), "admin-token").Code)
	require.Equal(t, http.StatusBadRequest, srv.getJSON(t, address("", now.AddDate(0, 0, -91), ""), "admin-token").Code)
}
