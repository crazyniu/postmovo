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
	"github.com/openpost/backend/internal/services/externalapps"
	"github.com/openpost/backend/internal/services/postmovoplans"
)

func TestAPIAccessUsageAppClientsAndBillingEmail(t *testing.T) {
	t.Parallel()
	authenticator := workspaceTestAuthenticator{
		"web-token":   {UserID: "user-1", Email: "user@example.com", SessionID: "session-1"},
		"key-token":   {UserID: "user-1", Email: "user@example.com"},
		"other-token": {UserID: "user-2", Email: "other@example.com", SessionID: "session-2"},
	}
	srv := newWorkspaceTestServerWithAuthenticator(t, entitlements.NewSelfHostedService(), authenticator)
	seedWorkspaceUserAndMember(t, srv.db, "user-1", "user@example.com", models.WorkspaceRoleAdmin)
	ctx := t.Context()
	_, err := srv.db.NewInsert().Model(&models.User{ID: "user-2", Email: "other@example.com", PasswordHash: "hash", CreatedAt: time.Now().UTC()}).Exec(ctx)
	require.NoError(t, err)
	plans := postmovoplans.NewService(srv.db)
	NewPlansHandler(srv.db, authenticator, plans).RegisterRoutes(srv.api)
	NewAPIAccessHandler(srv.db, authenticator, externalapps.NewService(srv.db, nil, "https://app.example.com"), plans).RegisterRoutes(srv.api)

	send := func(method, path, token string, body any) *httptest.ResponseRecorder {
		t.Helper()
		var payload bytes.Buffer
		if body != nil {
			require.NoError(t, json.NewEncoder(&payload).Encode(body))
		}
		req := httptest.NewRequestWithContext(ctx, method, "/api/v1"+path, &payload)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		srv.echo.ServeHTTP(rec, req)
		return rec
	}

	// Usage: three requests counted, against the Free plan's limits.
	for range 3 {
		require.NoError(t, plans.RecordAPIRequest(ctx, "user-1"))
	}
	var usage struct {
		Metered     bool           `json:"metered"`
		Plan        string         `json:"plan"`
		QuarterHour APIUsageWindow `json:"quarter_hour"`
		Day         APIUsageWindow `json:"day"`
		Month       APIUsageWindow `json:"month"`
		APIKeys     *int64         `json:"api_keys"`
		AppClients  *int64         `json:"app_clients"`
	}
	rec := send(http.MethodGet, "/api-usage", "web-token", nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &usage))
	require.True(t, usage.Metered)
	require.Equal(t, "free", usage.Plan)
	require.Equal(t, APIUsageWindow{Used: 3, Limit: 150}, usage.QuarterHour)
	require.Equal(t, APIUsageWindow{Used: 3, Limit: 600}, usage.Day)
	require.Equal(t, APIUsageWindow{Used: 3, Limit: 1000}, usage.Month)
	require.EqualValues(t, 1, *usage.APIKeys)
	require.EqualValues(t, 1, *usage.AppClients)

	// Requests older than a span leave it; a full span answers the rate limit and counts nothing.
	now := time.Now().UTC()
	for _, bucket := range []models.APIUsageBucket{
		{UserID: "user-1", Bucket: now.Add(-2 * time.Hour).Truncate(5 * time.Minute), Requests: 40},
		{UserID: "user-1", Bucket: now.Add(-40 * 24 * time.Hour).Truncate(5 * time.Minute), Requests: 900},
		{UserID: "user-2", Bucket: now.Truncate(5 * time.Minute).Add(-5 * time.Minute), Requests: 150},
	} {
		_, err := srv.db.NewInsert().Model(&bucket).Exec(ctx)
		require.NoError(t, err)
	}
	fresh := postmovoplans.NewService(srv.db)
	read, err := fresh.APIUsage(ctx, "user-1")
	require.NoError(t, err)
	require.EqualValues(t, 3, read.QuarterHour.Used)
	require.EqualValues(t, 43, read.Day.Used)
	require.EqualValues(t, 43, read.Month.Used)
	var limited *postmovoplans.RateLimitError
	require.ErrorAs(t, fresh.RecordAPIRequest(ctx, "user-2"), &limited)
	require.Contains(t, limited.Message, "150 API requests per 15 minutes")
	read, err = fresh.APIUsage(ctx, "user-2")
	require.NoError(t, err)
	require.EqualValues(t, 150, read.QuarterHour.Used)
	// The first read for a person removes rows no total reads any more.
	require.NoError(t, fresh.RecordAPIRequest(ctx, "user-1"))
	old, err := srv.db.NewSelect().Model((*models.APIUsageBucket)(nil)).Where("user_id = 'user-1' AND requests = 900").Exists(ctx)
	require.NoError(t, err)
	require.False(t, old)

	// App clients: one on Free, registered only from a browser session, and only its owner changes it.
	client := map[string]any{"name": "My app", "client_type": "confidential", "redirect_uris": []string{"https://example.com/callback"}, "allowed_scopes": []string{"publications:read"}}
	rec = send(http.MethodPost, "/app-clients", "key-token", client)
	require.Equal(t, http.StatusForbidden, rec.Code, rec.Body.String())
	rec = send(http.MethodPost, "/app-clients", "web-token", client)
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
	var created struct {
		Client       AppClientResponse `json:"client"`
		ClientSecret string            `json:"client_secret"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &created))
	require.NotEmpty(t, created.ClientSecret)
	require.Equal(t, []string{"https://example.com/callback"}, created.Client.RedirectURIs)
	rec = send(http.MethodPost, "/app-clients", "web-token", client)
	require.Equal(t, http.StatusPaymentRequired, rec.Code, rec.Body.String())
	require.Contains(t, rec.Body.String(), "1 app client")

	var listed struct {
		Clients []AppClientResponse `json:"clients"`
		Scopes  []string            `json:"scopes"`
	}
	rec = send(http.MethodGet, "/app-clients", "web-token", nil)
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &listed))
	require.Len(t, listed.Clients, 1)
	require.Contains(t, listed.Scopes, "publications:read")
	// Every offered scope can be chosen together: MCP scopes cannot mix with these.
	require.NotContains(t, listed.Scopes, "mcp:read")
	require.NotContains(t, listed.Scopes, "mcp:full")
	rec = send(http.MethodGet, "/app-clients", "other-token", nil)
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &listed))
	require.Empty(t, listed.Clients)

	require.Equal(t, http.StatusNotFound, send(http.MethodDelete, "/app-clients/"+created.Client.ID, "other-token", nil).Code)
	rec = send(http.MethodPost, "/app-clients/"+created.Client.ID+"/secret", "web-token", nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.NotContains(t, rec.Body.String(), created.ClientSecret)
	rec = send(http.MethodDelete, "/app-clients/"+created.Client.ID, "web-token", nil)
	require.Less(t, rec.Code, 300, rec.Body.String())
	rec = send(http.MethodPost, "/app-clients", "web-token", client)
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())

	// Billing email: the owner's address until one is set; a bad address is refused.
	var plan PlanBody
	rec = send(http.MethodGet, "/workspaces/ws-1/plan", "web-token", nil)
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &plan))
	require.Equal(t, "user@example.com", plan.BillingEmail)
	require.Equal(t, 1, plan.Members)
	rec = send(http.MethodPut, "/workspaces/ws-1/plan/billing-email", "web-token", map[string]any{"email": "not an address"})
	require.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
	rec = send(http.MethodPut, "/workspaces/ws-1/plan/billing-email", "web-token", map[string]any{"email": "billing@example.com"})
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &plan))
	require.Equal(t, "billing@example.com", plan.BillingEmail)
	require.Equal(t, "free", plan.Plan)
}
