package handlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/entitlements"
)

func TestSavedViewsBelongToOnePersonAndKeepTheirOrder(t *testing.T) {
	t.Parallel()
	authenticator := workspaceTestAuthenticator{
		"web-token":   {UserID: "user-1", Email: "user@example.com"},
		"mate-token":  {UserID: "mate-1", Email: "mate@example.com"},
		"other-token": {UserID: "other-1", Email: "other@example.com"},
	}
	srv := newWorkspaceTestServerWithAuthenticator(t, entitlements.NewSelfHostedService(), authenticator)
	seedWorkspaceUserAndMember(t, srv.db, "user-1", "user@example.com", models.WorkspaceRoleAdmin)
	ctx := t.Context()
	for _, id := range []string{"mate-1", "other-1"} {
		_, err := srv.db.NewInsert().Model(&models.User{ID: id, Email: id + "@example.com", PasswordHash: "hash", CreatedAt: time.Now().UTC()}).Exec(ctx)
		require.NoError(t, err)
	}
	_, err := srv.db.NewInsert().Model(&models.WorkspaceMember{WorkspaceID: "ws-1", UserID: "mate-1", Role: models.WorkspaceRoleViewer}).Exec(ctx)
	require.NoError(t, err)
	NewSavedViewsHandler(srv.db, authenticator).RegisterRoutes(srv.api)

	type view struct{ ID, Name, Path string }
	list := func(token string) []view {
		t.Helper()
		rec := srv.getJSON(t, "/api/v1/saved-views?workspace_id=ws-1", token)
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		var out struct{ Views []view }
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &out))
		return out.Views
	}
	save := func(token, name, path string) (*httptest.ResponseRecorder, view) {
		t.Helper()
		rec := srv.postJSON(t, "/api/v1/saved-views", map[string]any{"workspace_id": "ws-1", "name": name, "path": path}, token)
		var out view
		if rec.Code == http.StatusCreated {
			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &out))
		}
		return rec, out
	}

	rec, sent := save("web-token", "  Sent  on YouTube ", "/publications?tab=sent&channel=acc-1&workspace_id=someone-elses")
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
	require.Equal(t, view{ID: sent.ID, Name: "Sent on YouTube", Path: "/publications?channel=acc-1&tab=sent"}, sent)
	_, ideas := save("web-token", "Launch ideas", "/create")
	_, month := save("web-token", "Month", "/calendar?range=month")

	for _, path := range []string{"https://evil.example/publications", "//evil.example/create", "/settings?tab=billing", "/publications/abc", "/create#x", `/create\..`} {
		rec, _ := save("web-token", "Outside", path)
		require.Equal(t, http.StatusBadRequest, rec.Code, path)
	}
	rec, _ = save("other-token", "Not a member", "/create")
	require.Equal(t, http.StatusForbidden, rec.Code, rec.Body.String())

	// A workspace mate sees none of them and cannot touch them.
	require.Empty(t, list("mate-token"))
	rec = srv.patchJSON(t, "/api/v1/saved-views/"+sent.ID, map[string]any{"workspace_id": "ws-1", "name": "Mine now"}, "mate-token")
	require.Equal(t, http.StatusNotFound, rec.Code)
	require.Equal(t, http.StatusNotFound, srv.deleteJSON(t, "/api/v1/saved-views/"+sent.ID+"?workspace_id=ws-1", "mate-token").Code)

	rec = srv.patchJSON(t, "/api/v1/saved-views/"+ideas.ID, map[string]any{"workspace_id": "ws-1", "name": "Ideas"}, "web-token")
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

	var payload bytes.Buffer
	require.NoError(t, json.NewEncoder(&payload).Encode(map[string]any{"workspace_id": "ws-1", "ids": []string{month.ID, sent.ID}}))
	req := httptest.NewRequestWithContext(ctx, http.MethodPut, "/api/v1/saved-views/order", &payload)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer web-token")
	ordered := httptest.NewRecorder()
	srv.echo.ServeHTTP(ordered, req)
	require.Equal(t, http.StatusOK, ordered.Code, ordered.Body.String())
	// The view the order left out follows the listed ones.
	require.Equal(t, []view{
		{ID: month.ID, Name: "Month", Path: "/calendar?range=month"},
		{ID: sent.ID, Name: "Sent on YouTube", Path: "/publications?channel=acc-1&tab=sent"},
		{ID: ideas.ID, Name: "Ideas", Path: "/create"},
	}, list("web-token"))

	require.Equal(t, http.StatusNoContent, srv.deleteJSON(t, "/api/v1/saved-views/"+month.ID+"?workspace_id=ws-1", "web-token").Code)
	require.Len(t, list("web-token"), 2)

	for i := 2; i < savedViewLimit; i++ {
		rec, _ := save("web-token", fmt.Sprintf("View %d", i), "/insights")
		require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
	}
	rec, _ = save("web-token", "One too many", "/insights")
	require.Equal(t, http.StatusConflict, rec.Code, rec.Body.String())
	require.Len(t, list("web-token"), savedViewLimit)
}
