package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humaecho"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/crypto"
	"github.com/openpost/backend/internal/testdb"
)

func TestAccountsSayWhenAnActiveChannelNeedsReconnecting(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db := testdb.New(t)
	_, err := db.NewInsert().Model(&models.Organization{ID: "organization-1", Name: "Reconnect"}).Exec(ctx)
	require.NoError(t, err)
	_, err = db.NewInsert().Model(&models.Workspace{ID: "workspace-1", OrganizationID: "organization-1", Name: "Reconnect"}).Exec(ctx)
	require.NoError(t, err)
	seedHandlerUsers(t, db, "user-1")
	_, err = db.NewInsert().Model(&models.WorkspaceMember{WorkspaceID: "workspace-1", UserID: "user-1", Role: models.WorkspaceRoleAdmin}).Exec(ctx)
	require.NoError(t, err)
	_, err = db.NewInsert().Model(&[]models.SocialAccount{
		{ID: "healthy", WorkspaceID: "workspace-1", Platform: "youtube", AccountID: "a", AccessTokenEnc: []byte{}, IsActive: true},
		{ID: "expired", WorkspaceID: "workspace-1", Platform: "youtube", AccountID: "b", AccessTokenEnc: []byte{}, IsActive: true, PreflightFailure: "auth_expired"},
		// What the regular check of a channel stores.
		{ID: "refused", WorkspaceID: "workspace-1", Platform: "youtube", AccountID: "d", AccessTokenEnc: []byte{}, IsActive: true, PreflightFailure: "authentication"},
		// A check that could not decide says nothing about the sign-in.
		{ID: "unsure", WorkspaceID: "workspace-1", Platform: "youtube", AccountID: "c", AccessTokenEnc: []byte{}, IsActive: true, PreflightFailure: "unknown"},
	}).Exec(ctx)
	require.NoError(t, err)

	e := echo.New()
	api := humaecho.NewV4WithGroup(e, e.Group("/api/v1"), huma.DefaultConfig("Test", "1.0.0"))
	NewOAuthHandler(db, crypto.NewTokenEncryptor("test-key"), nil, testAuthenticator{}, false, "https://app.openpost.test").ListAccounts(api)
	rec := oauthSelectionRequest(t, e, http.MethodGet, "/api/v1/accounts?workspace_id=workspace-1", nil, true)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var listed []AccountResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &listed))
	require.Len(t, listed, 4)
	got := map[string]bool{}
	for _, account := range listed {
		got[account.ID] = account.NeedsReconnect
	}
	require.Equal(t, map[string]bool{"healthy": false, "expired": true, "refused": true, "unsure": false}, got)
}
