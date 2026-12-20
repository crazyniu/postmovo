package handlers

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/entitlements"
)

func TestMemberSecurityIsForAdminsAndReportsTwoStepSignIn(t *testing.T) {
	t.Parallel()
	authenticator := workspaceTestAuthenticator{
		"web-token":    {UserID: "user-1", Email: "user@example.com"},
		"editor-token": {UserID: "editor-1", Email: "editor@example.com"},
	}
	srv := newWorkspaceTestServerWithAuthenticator(t, entitlements.NewSelfHostedService(), authenticator)
	seedWorkspaceUserAndMember(t, srv.db, "user-1", "user@example.com", models.WorkspaceRoleAdmin)
	ctx := t.Context()
	now := time.Now().UTC()
	for _, user := range []models.User{
		{ID: "editor-1", Email: "editor@example.com", PasswordHash: "hash", CreatedAt: now, TOTPEnabledAt: now},
		{ID: "passkey-1", Email: "passkey@example.com", PasswordHash: "hash", CreatedAt: now, PasskeyEnabledAt: now},
	} {
		_, err := srv.db.NewInsert().Model(&user).Exec(ctx)
		require.NoError(t, err)
		_, err = srv.db.NewInsert().Model(&models.WorkspaceMember{WorkspaceID: "ws-1", UserID: user.ID, Role: models.WorkspaceRoleEditor}).Exec(ctx)
		require.NoError(t, err)
	}
	NewMemberSecurityHandler(srv.db, authenticator).RegisterRoutes(srv.api)

	rec := srv.getJSON(t, "/api/v1/workspaces/ws-1/member-security", "web-token")
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.JSONEq(t, `{"members":[
		{"user_id":"editor-1","two_factor":true},
		{"user_id":"passkey-1","two_factor":true},
		{"user_id":"user-1","two_factor":false}
	]}`, stripSchema(t, rec.Body.Bytes()))
	require.Equal(t, http.StatusForbidden, srv.getJSON(t, "/api/v1/workspaces/ws-1/member-security", "editor-token").Code)
}
