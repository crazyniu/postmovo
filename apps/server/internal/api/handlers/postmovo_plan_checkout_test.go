package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/entitlements"
	"github.com/openpost/backend/internal/services/postmovobilling"
	"github.com/openpost/backend/internal/services/postmovoplans"
)

// Only a signed-in workspace admin may spend the organization's money, and
// nobody can where Paddle is not set up.
func TestPlanCheckoutNeedsASignedInAdminAndPaddle(t *testing.T) {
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
	billing, err := postmovobilling.NewService(plans, postmovobilling.Config{})
	require.NoError(t, err)
	NewPlansHandler(srv.db, authenticator, plans).WithBilling(billing).RegisterRoutes(srv.api)

	call := func(method, path, token, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequestWithContext(t.Context(), method, "/api/v1"+path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		rec := httptest.NewRecorder()
		srv.echo.ServeHTTP(rec, req)
		return rec
	}
	const order = `{"plan":"team","billing_cycle":"monthly"}`
	require.Equal(t, http.StatusUnauthorized, call(http.MethodPost, "/workspaces/ws-1/plan/checkout", "", order).Code)
	for _, path := range []string{"checkout", "change", "change/preview", "start", "start/preview", "x-links", "x-links/preview", "x-links/checkout"} {
		require.Equal(t, http.StatusForbidden, call(http.MethodPost, "/workspaces/ws-1/plan/"+path, "api-key", order).Code, path)
		require.Equal(t, http.StatusForbidden, call(http.MethodPost, "/workspaces/ws-1/plan/"+path, "viewer-session", order).Code, path)
		require.Equal(t, http.StatusNotImplemented, call(http.MethodPost, "/workspaces/ws-1/plan/"+path, "admin-session", order).Code, path)
	}
	require.Equal(t, http.StatusForbidden, call(http.MethodGet, "/workspaces/ws-1/plan/invoices", "viewer-session", "").Code)
	require.Equal(t, http.StatusNotImplemented, call(http.MethodGet, "/plan-checkout-config", "", "").Code)
}
