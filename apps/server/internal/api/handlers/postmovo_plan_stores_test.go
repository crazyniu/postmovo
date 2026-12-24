package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/entitlements"
	"github.com/openpost/backend/internal/services/postmovoplans"
	"github.com/openpost/backend/internal/services/postmovostores"
)

// The app has to learn that a store is closed, only an admin may hand in a
// purchase, and none of it belongs in the public API description.
func TestPhoneStorePurchasesAreForAdminsAndStayOutOfTheAPIDescription(t *testing.T) {
	t.Parallel()
	authenticator := workspaceTestAuthenticator{
		"api-key":        {UserID: "user-1", Email: "user@example.com"},
		"admin-session":  {UserID: "user-1", Email: "user@example.com", SessionID: "session-1"},
		"viewer-session": {UserID: "viewer-1", Email: "viewer@example.com", SessionID: "session-2"},
	}
	srv := newWorkspaceTestServerWithAuthenticator(t, entitlements.NewSelfHostedService(), authenticator)
	seedWorkspaceUserAndMember(t, srv.db, "user-1", "user@example.com", models.WorkspaceRoleAdmin)
	for _, row := range []any{
		&models.User{ID: "viewer-1", Email: "viewer@example.com", PasswordHash: "hash"},
		&models.WorkspaceMember{WorkspaceID: "ws-1", UserID: "viewer-1", Role: models.WorkspaceRoleViewer},
	} {
		_, err := srv.db.NewInsert().Model(row).Exec(t.Context())
		require.NoError(t, err)
	}
	plans := postmovoplans.NewService(srv.db)
	stores, err := postmovostores.NewService(srv.db, plans, postmovostores.Config{})
	require.NoError(t, err)
	handler := NewPlansHandler(srv.db, authenticator, plans).WithPhoneStores(stores)
	handler.RegisterRoutes(srv.api)
	handler.RegisterWebhook(srv.echo)

	call := func(method, path, token, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequestWithContext(t.Context(), method, "/api/v1"+path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		srv.echo.ServeHTTP(rec, req)
		return rec
	}
	const purchase, path = `{"store":"google_play","proof":"token"}`, "/workspaces/ws-1/plan/store-purchase"
	require.Equal(t, http.StatusForbidden, call(http.MethodPost, path, "api-key", purchase).Code)
	require.Equal(t, http.StatusForbidden, call(http.MethodPost, path, "viewer-session", purchase).Code)
	closed := call(http.MethodPost, path, "admin-session", purchase)
	require.Equal(t, http.StatusNotImplemented, closed.Code)
	require.Contains(t, closed.Body.String(), `"code":"store_closed"`)

	account := func(token string) string {
		var plan struct {
			Stores struct {
				Open    []string `json:"open"`
				Account string   `json:"account"`
			} `json:"phone_stores"`
		}
		answer := call(http.MethodGet, "/workspaces/ws-1/plan", token, "")
		require.NoError(t, json.Unmarshal(answer.Body.Bytes(), &plan), answer.Body.String())
		require.NotNil(t, plan.Stores.Open)
		require.Empty(t, plan.Stores.Open)
		return plan.Stores.Account
	}
	require.Equal(t, "org-1", account("admin-session"))
	require.Empty(t, account("viewer-session"))

	require.Equal(t, http.StatusUnauthorized, call(http.MethodPost, "/plans/app-store/notifications", "", `{}`).Code)
	require.Equal(t, http.StatusUnauthorized, call(http.MethodPost, "/plans/google-play/notifications", "", `{}`).Code)

	description, err := json.Marshal(srv.api.OpenAPI())
	require.NoError(t, err)
	for _, hidden := range []string{"phone_stores", "store-purchase", "phonePlanNext"} {
		require.NotContains(t, string(description), hidden)
	}
}
