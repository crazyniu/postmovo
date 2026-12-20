package handlers

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humaecho"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/crypto"
	"github.com/openpost/backend/internal/testdb"
)

func TestDisconnectingChannelsNotifiesWorkspaceWebhooks(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db := testdb.New(t)
	now := time.Now().UTC()
	_, err := db.NewInsert().Model(&models.Organization{ID: "organization-1", Name: "Hooks"}).Exec(ctx)
	require.NoError(t, err)
	_, err = db.NewInsert().Model(&models.Workspace{ID: "workspace-1", OrganizationID: "organization-1", Name: "Hooks"}).Exec(ctx)
	require.NoError(t, err)
	seedHandlerUsers(t, db, "user-1")
	_, err = db.NewInsert().Model(&models.WorkspaceMember{WorkspaceID: "workspace-1", UserID: "user-1", Role: models.WorkspaceRoleAdmin}).Exec(ctx)
	require.NoError(t, err)
	_, err = db.NewInsert().Model(&models.OAuthGrant{
		ID: "grant-1", WorkspaceID: "workspace-1", Provider: "linkedin", ProviderSubject: "member-1",
		AccessTokenEnc: []byte("access"), ExecutionMode: "oauth2", AuthorizationEvidence: `{}`, ValidationStatus: "valid", TokenVersion: 1,
		CreatedAt: now, UpdatedAt: now,
	}).Exec(ctx)
	require.NoError(t, err)
	_, err = db.NewInsert().Model(&[]models.SocialAccount{
		{ID: "account-person", WorkspaceID: "workspace-1", Platform: "linkedin", AccountID: "person", OAuthGrantID: "grant-1", AccessTokenEnc: []byte{}, IsActive: true},
		{ID: "account-page", WorkspaceID: "workspace-1", Platform: "linkedin", AccountID: "page", OAuthGrantID: "grant-1", AccessTokenEnc: []byte{}, IsActive: true},
	}).Exec(ctx)
	require.NoError(t, err)
	_, err = db.NewInsert().Model(&models.WorkspaceWebhook{
		ID: "hook-1", WorkspaceID: "workspace-1", URL: "https://hooks.example.test/in", SecretEncrypted: []byte("secret"),
		EventTypes: "channel.disconnected", Enabled: true, CreatedByID: "user-1", CreatedAt: now,
	}).Exec(ctx)
	require.NoError(t, err)

	e := echo.New()
	api := humaecho.NewV4WithGroup(e, e.Group("/api/v1"), huma.DefaultConfig("Test", "1.0.0"))
	handler := NewOAuthHandler(db, crypto.NewTokenEncryptor("test-key"), nil, testAuthenticator{}, false, "https://app.openpost.test")
	handler.DisconnectAccount(api)
	handler.RevokeAccountGrant(api)

	deliveredFor := func() []string {
		var deliveries []models.WorkspaceWebhookDelivery
		require.NoError(t, db.NewSelect().Model(&deliveries).Where("event_type = ?", "channel.disconnected").Order("created_at ASC", "id ASC").Scan(ctx))
		accounts := make([]string, 0, len(deliveries))
		for _, delivery := range deliveries {
			require.Contains(t, delivery.PayloadJSON, `"reason":"disconnected"`)
			switch {
			case strings.Contains(delivery.PayloadJSON, `"account_id":"account-person"`):
				accounts = append(accounts, "account-person")
			case strings.Contains(delivery.PayloadJSON, `"account_id":"account-page"`):
				accounts = append(accounts, "account-page")
			}
		}
		return accounts
	}

	disconnect := oauthSelectionRequest(t, e, http.MethodDelete, "/api/v1/accounts/account-person", nil, true)
	require.Equal(t, http.StatusNoContent, disconnect.Code, disconnect.Body.String())
	require.Equal(t, []string{"account-person"}, deliveredFor())

	// Revoking the shared sign-in reports only the channel it turned off.
	revoke := oauthSelectionRequest(t, e, http.MethodDelete, "/api/v1/accounts/account-page/grant", nil, true)
	require.Equal(t, http.StatusNoContent, revoke.Code, revoke.Body.String())
	require.ElementsMatch(t, []string{"account-person", "account-page"}, deliveredFor())
}
