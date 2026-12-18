package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/entitlements"
)

func TestPostTemplates(t *testing.T) {
	t.Parallel()
	authenticator := workspaceTestAuthenticator{
		"web-token":    {UserID: "user-1", Email: "user@example.com"},
		"viewer-token": {UserID: "viewer-1", Email: "viewer@example.com"},
	}
	srv := newWorkspaceTestServerWithAuthenticator(t, entitlements.NewSelfHostedService(), authenticator)
	seedWorkspaceUserAndMember(t, srv.db, "user-1", "user@example.com", models.WorkspaceRoleAdmin)
	ctx := t.Context()
	_, err := srv.db.NewInsert().Model(&models.User{ID: "viewer-1", Email: "viewer@example.com", PasswordHash: "hash", CreatedAt: time.Now().UTC()}).Exec(ctx)
	require.NoError(t, err)
	_, err = srv.db.NewInsert().Model(&models.WorkspaceMember{WorkspaceID: "ws-1", UserID: "viewer-1", Role: models.WorkspaceRoleViewer}).Exec(ctx)
	require.NoError(t, err)
	_, err = srv.db.NewInsert().Model(&models.Workspace{ID: "ws-2", OrganizationID: "org-1", Name: "Second"}).Exec(ctx)
	require.NoError(t, err)
	_, err = srv.db.NewInsert().Model(&models.WorkspaceMember{WorkspaceID: "ws-2", UserID: "user-1", Role: models.WorkspaceRoleAdmin}).Exec(ctx)
	require.NoError(t, err)
	NewPostTemplatesHandler(srv.db, authenticator).RegisterRoutes(srv.api)

	template := func(rec *httptest.ResponseRecorder) models.PostTemplate {
		t.Helper()
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		var out models.PostTemplate
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &out))
		return out
	}
	list := func(workspace, token string) []models.PostTemplate {
		t.Helper()
		rec := srv.getJSON(t, "/api/v1/post-templates?workspace_id="+workspace, token)
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		var out struct{ Templates []models.PostTemplate }
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &out))
		return out.Templates
	}
	create := func(workspace, title, body, token string) *httptest.ResponseRecorder {
		return srv.postJSON(t, "/api/v1/post-templates", map[string]any{"workspace_id": workspace, "title": title, "body": body}, token)
	}

	thanks := template(create("ws-1", "  Launch ", " We just shipped …\n", "web-token"))
	require.Equal(t, "Launch", thanks.Title)
	require.Equal(t, "We just shipped …", thanks.Body)
	help := template(create("ws-1", "Level help", "Move the biggest animal first.", "web-token"))
	template(create("ws-2", "Elsewhere", "Other workspace", "web-token"))
	require.Equal(t, http.StatusBadRequest, create("ws-1", "Blank", "   ", "web-token").Code)
	require.Equal(t, http.StatusForbidden, create("ws-1", "Viewer", "Not allowed", "viewer-token").Code)

	got := list("ws-1", "viewer-token")
	require.Len(t, got, 2, "viewers read the workspace's replies, and only that workspace's")
	require.Equal(t, []string{thanks.ID, help.ID}, []string{got[0].ID, got[1].ID}, "oldest first")

	edited := template(srv.patchJSON(t, "/api/v1/post-templates/"+help.ID, map[string]any{"workspace_id": "ws-1", "title": "Level 27", "body": "Start from the corner."}, "web-token"))
	require.Equal(t, "Level 27", edited.Title)
	require.Equal(t, "Start from the corner.", edited.Body)
	require.Equal(t, http.StatusNotFound, srv.patchJSON(t, "/api/v1/post-templates/"+help.ID, map[string]any{"workspace_id": "ws-2", "title": "Moved", "body": "Nope"}, "web-token").Code, "a template stays in its workspace")

	require.Equal(t, http.StatusNotFound, srv.deleteJSON(t, "/api/v1/post-templates/"+thanks.ID+"?workspace_id=ws-2", "web-token").Code)
	require.Equal(t, http.StatusNoContent, srv.deleteJSON(t, "/api/v1/post-templates/"+thanks.ID+"?workspace_id=ws-1", "web-token").Code)
	got = list("ws-1", "web-token")
	require.Len(t, got, 1)
	require.Equal(t, help.ID, got[0].ID)
}
