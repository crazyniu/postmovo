package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/entitlements"
)

func TestTagsOnPostsAndIdeas(t *testing.T) {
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
	for _, post := range [][2]string{{"post-1", "ws-1"}, {"post-2", "ws-2"}} {
		_, err = srv.db.NewInsert().Model(&models.Publication{
			ID: post[0], WorkspaceID: post[1], CreatedByID: "user-1", Title: post[0], SourceText: "Body", SourceContent: "Body",
			ContentProfile: models.ContentProfileShortText, Status: "draft", Revision: 1, MetadataJSON: "{}", ReleasePlanJSON: "{}",
		}).Exec(ctx)
		require.NoError(t, err)
	}
	_, err = srv.db.ExecContext(ctx, `INSERT INTO scratchpad_items (id, workspace_id, text, source_url, source_author, source_excerpt, draft_text)
		VALUES ('idea-1', 'ws-1', 'note', '', '', '', '')`)
	require.NoError(t, err)
	NewTagsHandler(srv.db, authenticator).RegisterRoutes(srv.api)

	create := func(workspace, name, color string) *httptest.ResponseRecorder {
		return srv.postJSON(t, "/api/v1/tags", map[string]any{"workspace_id": workspace, "name": name, "color": color}, "web-token")
	}
	tagID := func(rec *httptest.ResponseRecorder) string {
		t.Helper()
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		var tag models.ContentTag
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &tag))
		return tag.ID
	}
	list := func(token string) []TagSummary {
		t.Helper()
		rec := srv.getJSON(t, "/api/v1/tags?workspace_id=ws-1", token)
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		var out struct{ Tags []TagSummary }
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &out))
		return out.Tags
	}

	launch := tagID(create("ws-1", "  Launch   week ", "blue"))
	devlog := tagID(create("ws-1", "Devlog", "green"))
	other := tagID(create("ws-2", "Launch week", "blue"))
	require.Equal(t, http.StatusConflict, create("ws-1", "launch WEEK", "pink").Code, "names are unique per workspace, ignoring case")
	require.Equal(t, http.StatusUnprocessableEntity, create("ws-1", "Odd", "orange").Code)

	set := func(path string, tags ...string) *httptest.ResponseRecorder {
		if tags == nil {
			tags = []string{}
		}
		var payload bytes.Buffer
		require.NoError(t, json.NewEncoder(&payload).Encode(map[string]any{"workspace_id": "ws-1", "tag_ids": tags}))
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPut, "/api/v1/tags/"+path, &payload)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer web-token")
		rec := httptest.NewRecorder()
		srv.echo.ServeHTTP(rec, req)
		return rec
	}
	require.Equal(t, http.StatusOK, set("publications/post-1", launch, devlog).Code)
	require.Equal(t, http.StatusOK, set("ideas/idea-1", launch).Code)
	require.Equal(t, http.StatusOK, set("publications/post-1", devlog).Code, "setting replaces the post's tags")
	require.Equal(t, http.StatusNotFound, set("publications/post-2", devlog).Code, "posts of another workspace are refused")
	require.Equal(t, http.StatusNotFound, set("ideas/idea-1", other).Code, "tags of another workspace are refused")
	require.Equal(t, http.StatusBadRequest, set("ideas/idea-1", launch, launch).Code)

	tags := list("viewer-token")
	require.Len(t, tags, 2)
	require.Equal(t, TagSummary{ID: devlog, Name: "Devlog", Color: "green", PostCount: 1, IdeaCount: 0}, tags[0])
	require.Equal(t, TagSummary{ID: launch, Name: "Launch week", Color: "blue", PostCount: 0, IdeaCount: 1}, tags[1])

	rec := srv.getJSON(t, "/api/v1/tags/assignments?workspace_id=ws-1", "viewer-token")
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.JSONEq(t, `{"publications":[{"publication_id":"post-1","tag_id":"`+devlog+`"}],"ideas":[{"item_id":"idea-1","tag_id":"`+launch+`"}]}`,
		stripSchema(t, rec.Body.Bytes()))

	// Viewers read tags but cannot change them.
	require.Equal(t, http.StatusForbidden, srv.postJSON(t, "/api/v1/tags", map[string]any{"workspace_id": "ws-1", "name": "X", "color": "red"}, "viewer-token").Code)

	renamed := srv.patchJSON(t, "/api/v1/tags/"+launch, map[string]any{"workspace_id": "ws-1", "name": "Launch", "color": "violet"}, "web-token")
	require.Equal(t, http.StatusOK, renamed.Code, renamed.Body.String())
	require.Equal(t, http.StatusConflict, srv.patchJSON(t, "/api/v1/tags/"+launch, map[string]any{"workspace_id": "ws-1", "name": "devlog", "color": "violet"}, "web-token").Code)
	require.Equal(t, http.StatusNotFound, srv.patchJSON(t, "/api/v1/tags/"+other, map[string]any{"workspace_id": "ws-1", "name": "X", "color": "red"}, "web-token").Code)

	// Deleting a tag takes it off everything; deleting an idea drops its tags.
	deleted := srv.deleteJSON(t, "/api/v1/tags/"+devlog+"?workspace_id=ws-1", "web-token")
	require.Less(t, deleted.Code, 300, deleted.Body.String())
	_, err = srv.db.ExecContext(ctx, `DELETE FROM scratchpad_items WHERE id = 'idea-1'`)
	require.NoError(t, err)
	tags = list("web-token")
	require.Len(t, tags, 1)
	require.Equal(t, TagSummary{ID: launch, Name: "Launch", Color: "violet"}, tags[0])
}

func stripSchema(t *testing.T, body []byte) string {
	t.Helper()
	var out map[string]any
	require.NoError(t, json.Unmarshal(body, &out))
	delete(out, "$schema")
	raw, err := json.Marshal(out)
	require.NoError(t, err)
	return string(raw)
}
