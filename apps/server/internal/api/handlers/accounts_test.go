package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humaecho"
	"github.com/labstack/echo/v4"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/testdb"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"
)

func newAccountsTestServer(t *testing.T) *accountsTestServer {
	t.Helper()
	db := testdb.New(t)
	_, err := db.NewInsert().Model(&models.Organization{ID: "org-1", Name: "Organization"}).Exec(t.Context())
	require.NoError(t, err)
	_, err = db.NewInsert().Model(&models.Workspace{ID: "ws-1", OrganizationID: "org-1", Name: "Workspace"}).Exec(t.Context())
	require.NoError(t, err)
	seedHandlerUsers(t, db, "user-1")
	_, err = db.NewInsert().Model(&models.WorkspaceMember{
		WorkspaceID: "ws-1",
		UserID:      "user-1",
		Role:        models.WorkspaceRoleAdmin,
	}).Exec(t.Context())
	require.NoError(t, err)
	_, err = db.NewInsert().Model(&models.SocialAccount{
		ID: "acc-1", WorkspaceID: "ws-1", Slug: "kept-slug", Platform: "x",
		AccountID: "provider-account-1", AccountUsername: "stored-name",
		AccountAvatarURL: "https://cdn.example/stored-avatar.jpg", OAuthGrantID: "grant-1",
		AccessTokenEnc: []byte("legacy-placeholder"), CapabilityState: `{"connection_type":"oauth"}`,
		IsActive: true,
	}).Exec(t.Context())
	require.NoError(t, err)

	e := echo.New()
	api := humaecho.NewV4WithGroup(e, e.Group("/api/v1"), huma.DefaultConfig("Test", "1.0.0"))
	handler := &OAuthHandler{db: db, auth: testAuthenticator{}}
	handler.UpdateAccount(api)

	return &accountsTestServer{echo: e, db: db, handler: handler}
}

type accountsTestServer struct {
	echo    *echo.Echo
	db      *bun.DB
	handler *OAuthHandler
}

func TestAccountAliasPreservesProviderIdentity(t *testing.T) {
	srv := newAccountsTestServer(t)
	for _, body := range []string{`{"slug":"team-x","alias":"Launch account"}`, `{"slug":"team-x"}`} {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPatch, "/api/v1/accounts/acc-1", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer web-token")
		rec := httptest.NewRecorder()
		srv.echo.ServeHTTP(rec, req)
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		var response map[string]any
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &response))
		require.Equal(t, "Launch account", response["alias"])
		var stored models.SocialAccount
		require.NoError(t, srv.db.NewSelect().Model(&stored).Where("id = ?", "acc-1").Scan(t.Context()))
		require.Equal(t, "stored-name", stored.AccountUsername)
	}
}
