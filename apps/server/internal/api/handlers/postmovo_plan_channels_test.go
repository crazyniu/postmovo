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
	"github.com/openpost/backend/internal/services/postmovoplans"
)

func TestAnAdminChoosesAmongTheChannelsOfTheirWorkspaces(t *testing.T) {
	t.Parallel()
	authenticator := workspaceTestAuthenticator{
		"owner-token":  {UserID: "user-1", Email: "user@example.com"},
		"client-token": {UserID: "client-1", Email: "client@example.com"},
		"editor-token": {UserID: "editor-1", Email: "editor@example.com"},
	}
	srv := newWorkspaceTestServerWithAuthenticator(t, entitlements.NewSelfHostedService(), authenticator)
	seedWorkspaceUserAndMember(t, srv.db, "user-1", "user@example.com", models.WorkspaceRoleAdmin)
	start := time.Now().UTC()
	rows := make([]any, 0, 12)
	rows = append(rows,
		&models.Workspace{ID: "ws-2", OrganizationID: "org-1", Name: "Client"},
		&models.User{ID: "client-1", Email: "client@example.com"},
		&models.User{ID: "editor-1", Email: "editor@example.com"},
		&models.WorkspaceMember{WorkspaceID: "ws-2", UserID: "user-1", Role: models.WorkspaceRoleAdmin},
		&models.WorkspaceMember{WorkspaceID: "ws-2", UserID: "client-1", Role: models.WorkspaceRoleAdmin},
		&models.WorkspaceMember{WorkspaceID: "ws-1", UserID: "editor-1", Role: models.WorkspaceRoleEditor},
	)
	// Six channels, the last two of them in the second workspace.
	for index, workspace := range []string{"ws-1", "ws-1", "ws-1", "ws-1", "ws-2", "ws-2"} {
		id := fmt.Sprintf("channel-%d", index+1)
		rows = append(rows, &models.SocialAccount{
			ID: id, WorkspaceID: workspace, Platform: "threads", AccountID: id, AccountUsername: "@" + id, Slug: id,
			AccessTokenEnc: []byte("token"), IsActive: true, CreatedAt: start.Add(time.Duration(index) * time.Minute),
		})
	}
	for _, row := range rows {
		_, err := srv.db.NewInsert().Model(row).Exec(t.Context())
		require.NoError(t, err)
	}
	plans := postmovoplans.NewService(srv.db)
	_, err := plans.SetPlan(t.Context(), "org-1", postmovoplans.Essentials, 0, "monthly")
	require.NoError(t, err)
	NewPlansHandler(srv.db, authenticator, plans).RegisterRoutes(srv.api)

	call := func(method, workspace, token string, body, out any) int {
		t.Helper()
		var payload bytes.Buffer
		if body != nil {
			require.NoError(t, json.NewEncoder(&payload).Encode(body))
		}
		req := httptest.NewRequestWithContext(t.Context(), method, "/api/v1/workspaces/"+workspace+"/plan/channels", &payload)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		srv.echo.ServeHTTP(rec, req)
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), out), rec.Body.String())
		return rec.Code
	}
	type list struct {
		Places   int           `json:"places"`
		Channels []PlanChannel `json:"channels"`
	}
	type choice struct {
		ChannelIDs []string `json:"channel_ids"`
	}
	var problem struct {
		Detail string `json:"detail"`
	}
	require.Equal(t, http.StatusForbidden, call(http.MethodGet, "ws-1", "editor-token", nil, &problem))
	require.Equal(t, http.StatusForbidden, call(http.MethodPut, "ws-1", "client-token", choice{[]string{"channel-1"}}, &problem))

	var all, own list
	require.Equal(t, http.StatusOK, call(http.MethodGet, "ws-1", "owner-token", nil, &all))
	require.Equal(t, 5, all.Places)
	require.Len(t, all.Channels, 6)
	require.Equal(t, PlanChannel{
		ID: "channel-6", WorkspaceID: "ws-2", WorkspaceName: "Client", Platform: "threads", AccountUsername: "@channel-6", Locked: true,
	}, all.Channels[5], "the newest has no place")
	require.Equal(t, http.StatusOK, call(http.MethodGet, "ws-2", "client-token", nil, &own))
	require.Equal(t, 1, own.Places, "the other workspace uses four of the five")
	require.Len(t, own.Channels, 2)

	require.Equal(t, http.StatusUnprocessableEntity,
		call(http.MethodPut, "ws-2", "client-token", choice{[]string{"channel-1"}}, &problem), "somebody else's channel")
	require.Equal(t, "Your channels or your plan changed in the meantime. Choose again.", problem.Detail)
	var plan PlanBody
	require.Equal(t, http.StatusOK, call(http.MethodPut, "ws-2", "client-token", choice{[]string{"channel-6"}}, &plan))
	require.Equal(t, []string{"channel-5"}, plan.LockedAccountIDs)
	require.Equal(t, http.StatusOK,
		call(http.MethodPut, "ws-1", "owner-token", choice{[]string{"channel-2", "channel-3", "channel-4", "channel-5", "channel-6"}}, &plan))
	require.Equal(t, []string{"channel-1"}, plan.LockedAccountIDs)
}
