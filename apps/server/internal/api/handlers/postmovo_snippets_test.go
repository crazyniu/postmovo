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

func TestSnippets(t *testing.T) {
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
	NewSnippetsHandler(srv.db, authenticator).RegisterRoutes(srv.api)

	snippet := func(rec *httptest.ResponseRecorder) models.Snippet {
		t.Helper()
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		var out models.Snippet
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &out))
		return out
	}
	list := func(workspace, token string) []models.Snippet {
		t.Helper()
		rec := srv.getJSON(t, "/api/v1/snippets?workspace_id="+workspace, token)
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		var out struct{ Snippets []models.Snippet }
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &out))
		return out.Snippets
	}
	create := func(workspace, title, body string, autoAdd bool, token string) *httptest.ResponseRecorder {
		return srv.postJSON(t, "/api/v1/snippets", map[string]any{"workspace_id": workspace, "title": title, "body": body, "auto_add": autoAdd}, token)
	}
	autoAdded := func(workspace string) []string {
		t.Helper()
		var ids []string
		for _, s := range list(workspace, "web-token") {
			if s.AutoAdd {
				ids = append(ids, s.ID)
			}
		}
		return ids
	}

	tags := snippet(create("ws-1", "  Hashtags ", "#indiegame #puzzle\n", false, "web-token"))
	require.Equal(t, "Hashtags", tags.Title)
	require.Equal(t, "#indiegame #puzzle", tags.Body)
	signoff := snippet(create("ws-1", "Sign-off", "\n— Play free at littlejoy.dev", true, "web-token"))
	require.Equal(t, "\n— Play free at littlejoy.dev", signoff.Body, "a body keeps its leading line break")
	elsewhere := snippet(create("ws-2", "Elsewhere", "Other workspace", true, "web-token"))
	require.Equal(t, http.StatusBadRequest, create("ws-1", "Blank", "  \n", false, "web-token").Code)
	require.Equal(t, http.StatusForbidden, create("ws-1", "Viewer", "Not allowed", false, "viewer-token").Code)

	got := list("ws-1", "viewer-token")
	require.Len(t, got, 2, "viewers read the workspace's snippets, and only that workspace's")
	require.Equal(t, []string{tags.ID, signoff.ID}, []string{got[0].ID, got[1].ID}, "oldest first")
	require.Equal(t, []string{signoff.ID}, autoAdded("ws-1"))

	edited := snippet(srv.patchJSON(t, "/api/v1/snippets/"+tags.ID, map[string]any{"workspace_id": "ws-1", "title": "Tags", "body": "#gamedev", "auto_add": true}, "web-token"))
	require.Equal(t, "Tags", edited.Title)
	require.True(t, edited.AutoAdd)
	require.Equal(t, []string{tags.ID}, autoAdded("ws-1"), "one snippet is added to new posts; choosing another replaces it")
	require.Equal(t, []string{elsewhere.ID}, autoAdded("ws-2"), "another workspace keeps its own")
	require.Equal(t, http.StatusNotFound, srv.patchJSON(t, "/api/v1/snippets/"+tags.ID, map[string]any{"workspace_id": "ws-2", "title": "Moved", "body": "Nope"}, "web-token").Code, "a snippet stays in its workspace")
	require.Equal(t, []string{elsewhere.ID}, autoAdded("ws-2"), "a rejected edit changes nothing")

	require.Equal(t, http.StatusNotFound, srv.deleteJSON(t, "/api/v1/snippets/"+signoff.ID+"?workspace_id=ws-2", "web-token").Code)
	require.Equal(t, http.StatusNoContent, srv.deleteJSON(t, "/api/v1/snippets/"+signoff.ID+"?workspace_id=ws-1", "web-token").Code)
	got = list("ws-1", "web-token")
	require.Len(t, got, 1)
	require.Equal(t, tags.ID, got[0].ID)
}
