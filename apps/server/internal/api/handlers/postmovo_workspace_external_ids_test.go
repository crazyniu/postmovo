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

func TestWorkspaceExternalIDs(t *testing.T) {
	t.Parallel()
	authenticator := workspaceTestAuthenticator{
		"web-token":    {UserID: "user-1", Email: "user@example.com"},
		"viewer-token": {UserID: "viewer-1", Email: "viewer@example.com"},
		"other-token":  {UserID: "other-1", Email: "other@example.com"},
	}
	srv := newWorkspaceTestServerWithAuthenticator(t, entitlements.NewSelfHostedService(), authenticator)
	seedWorkspaceUserAndMember(t, srv.db, "user-1", "user@example.com", models.WorkspaceRoleAdmin)
	ctx := t.Context()
	now := time.Now().UTC()
	rows := []any{
		&models.User{ID: "viewer-1", Email: "viewer@example.com", PasswordHash: "hash", CreatedAt: now},
		&models.WorkspaceMember{WorkspaceID: "ws-1", UserID: "viewer-1", Role: models.WorkspaceRoleViewer},
		&models.Workspace{ID: "ws-2", OrganizationID: "org-1", Name: "Second"},
		&models.WorkspaceMember{WorkspaceID: "ws-2", UserID: "user-1", Role: models.WorkspaceRoleAdmin},
		&models.User{ID: "other-1", Email: "other@example.com", PasswordHash: "hash", CreatedAt: now},
		&models.Organization{ID: "org-2", Name: "Other", CreatedByID: "other-1", CreatedAt: now},
		&models.OrganizationMember{OrganizationID: "org-2", UserID: "other-1", Role: models.OrganizationRoleOwner, CreatedAt: now},
		&models.Workspace{ID: "ws-3", OrganizationID: "org-2", Name: "Elsewhere"},
		&models.WorkspaceMember{WorkspaceID: "ws-3", UserID: "other-1", Role: models.WorkspaceRoleAdmin},
	}
	for _, row := range rows {
		_, err := srv.db.NewInsert().Model(row).Exec(ctx)
		require.NoError(t, err)
	}
	NewWorkspaceExternalIDsHandler(srv.db, authenticator).RegisterRoutes(srv.api)

	set := func(workspace, externalID, token string) *httptest.ResponseRecorder {
		t.Helper()
		var payload bytes.Buffer
		require.NoError(t, json.NewEncoder(&payload).Encode(map[string]string{"external_id": externalID}))
		req := httptest.NewRequestWithContext(ctx, http.MethodPut, "/api/v1/workspaces/"+workspace+"/external-id", &payload)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		srv.echo.ServeHTTP(rec, req)
		return rec
	}
	find := func(externalID, token string) (int, WorkspaceExternalIDBody) {
		t.Helper()
		rec := srv.getJSON(t, "/api/v1/workspaces/by-external-id?external_id="+externalID, token)
		var out WorkspaceExternalIDBody
		if rec.Code == http.StatusOK {
			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &out))
		}
		return rec.Code, out
	}

	rec := set("ws-1", " cust-42 ", "web-token")
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Contains(t, rec.Body.String(), `"external_id":"cust-42"`)

	code, found := find("cust-42", "viewer-token")
	require.Equal(t, http.StatusOK, code)
	require.Equal(t, "ws-1", found.WorkspaceID)
	require.Equal(t, "Launch", found.Name)

	require.Equal(t, http.StatusForbidden, set("ws-1", "mine", "viewer-token").Code, "only admins set it")
	require.Equal(t, http.StatusConflict, set("ws-2", "cust-42", "web-token").Code, "unique in the organization")
	require.Equal(t, http.StatusOK, set("ws-3", "cust-42", "other-token").Code, "another organization may reuse it")

	code, found = find("cust-42", "other-token")
	require.Equal(t, http.StatusOK, code)
	require.Equal(t, "ws-3", found.WorkspaceID, "each caller finds their own")
	code, found = find("cust-42", "web-token")
	require.Equal(t, http.StatusOK, code)
	require.Equal(t, "ws-1", found.WorkspaceID)

	require.Equal(t, http.StatusOK, set("ws-1", "cust-43", "web-token").Code, "changing it frees the old one")
	require.Equal(t, http.StatusOK, set("ws-2", "cust-42", "web-token").Code)
	require.Equal(t, http.StatusOK, set("ws-1", "", "web-token").Code)
	code, _ = find("cust-43", "web-token")
	require.Equal(t, http.StatusNotFound, code, "an empty ID removes it")
}
