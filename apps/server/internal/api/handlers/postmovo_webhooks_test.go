package handlers

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/models"
	servicecrypto "github.com/openpost/backend/internal/services/crypto"
	"github.com/openpost/backend/internal/services/entitlements"
)

func TestWorkspaceWebhooks(t *testing.T) {
	t.Parallel()
	authenticator := workspaceTestAuthenticator{
		"web-token":    {UserID: "user-1", Email: "user@example.com"},
		"viewer-token": {UserID: "viewer-1", Email: "viewer@example.com"},
	}
	srv := newWorkspaceTestServerWithAuthenticator(t, entitlements.NewSelfHostedService(), authenticator)
	seedWorkspaceUserAndMember(t, srv.db, "user-1", "user@example.com", models.WorkspaceRoleAdmin)
	ctx := t.Context()
	_, err := srv.db.NewInsert().Model(&models.User{ID: "viewer-1", Email: "viewer@example.com", PasswordHash: "hash", CreatedAt: time.Now().UTC()}).Exec(ctx)
	require.NoError(t, err)
	_, err = srv.db.NewInsert().Model(&models.WorkspaceMember{WorkspaceID: "ws-1", UserID: "viewer-1", Role: models.WorkspaceRoleViewer}).Exec(ctx)
	require.NoError(t, err)
	NewWebhooksHandler(srv.db, authenticator, servicecrypto.NewTokenEncryptor("test-webhook-key")).RegisterRoutes(srv.api)

	create := func(url string, events []string, token string) (int, map[string]any) {
		rec := srv.postJSON(t, "/api/v1/webhooks", map[string]any{"workspace_id": "ws-1", "url": url, "events": events}, token)
		var out map[string]any
		_ = json.Unmarshal(rec.Body.Bytes(), &out)
		return rec.Code, out
	}

	// A public IP literal passes the https-only, public-address policy without DNS.
	code, created := create("https://93.184.215.14/hooks", []string{"post.published", "post.failed"}, "web-token")
	require.Equal(t, http.StatusOK, code, created)
	require.Regexp(t, `^whsec_`, created["secret"])
	require.Equal(t, []any{"post.failed", "post.published"}, created["events"])
	id := created["id"].(string)

	code, bad := create("http://93.184.215.14/hooks", []string{"post.published"}, "web-token")
	require.Equal(t, http.StatusBadRequest, code)
	require.Equal(t, "the URL must be a public https address", bad["detail"])
	code, _ = create("https://10.0.0.1/hooks", []string{"post.published"}, "web-token")
	require.Equal(t, http.StatusBadRequest, code)
	code, _ = create("https://93.184.215.14/hooks", []string{"post.deleted"}, "web-token")
	require.Equal(t, http.StatusBadRequest, code)
	code, _ = create("https://93.184.215.14/hooks", []string{"post.published"}, "viewer-token")
	require.Equal(t, http.StatusForbidden, code)

	// The secret is shown only once.
	rec := srv.getJSON(t, "/api/v1/webhooks?workspace_id=ws-1", "web-token")
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.NotContains(t, rec.Body.String(), "whsec_")
	var list struct {
		Webhooks []Webhook
		Events   []string
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &list))
	require.Len(t, list.Webhooks, 1)
	require.Contains(t, list.Events, "channel.disconnected")
	require.Equal(t, http.StatusForbidden, srv.getJSON(t, "/api/v1/webhooks?workspace_id=ws-1", "viewer-token").Code)

	rec = srv.patchJSON(t, "/api/v1/webhooks/"+id, map[string]any{"workspace_id": "ws-1", "enabled": false, "events": []string{"post.scheduled"}}, "web-token")
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var changed Webhook
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &changed))
	require.False(t, changed.Enabled)
	require.Equal(t, []string{"post.scheduled"}, changed.Events)

	// A name and headers of its own: the answer never repeats a header's value.
	rec = srv.patchJSON(t, "/api/v1/webhooks/"+id, map[string]any{
		"workspace_id": "ws-1", "name": "Shop", "headers": []map[string]string{{"name": "X-Key", "value": "hidden-value"}},
	}, "web-token")
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.NotContains(t, rec.Body.String(), "hidden-value")
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &changed))
	require.Equal(t, "Shop", changed.Name)
	require.Equal(t, []string{"X-Key"}, changed.HeaderNames)

	renew := func(token string) (int, map[string]any) {
		rec := srv.postJSON(t, "/api/v1/webhooks/"+id+"/secret", map[string]any{"workspace_id": "ws-1"}, token)
		var out map[string]any
		_ = json.Unmarshal(rec.Body.Bytes(), &out)
		return rec.Code, out
	}
	code, _ = renew("viewer-token")
	require.Equal(t, http.StatusForbidden, code)
	code, renewed := renew("web-token")
	require.Equal(t, http.StatusOK, code, renewed)
	require.Regexp(t, `^whsec_`, renewed["secret"])
	require.NotEqual(t, created["secret"], renewed["secret"])

	rec = srv.getJSON(t, "/api/v1/webhooks/deliveries?workspace_id=ws-1", "web-token")
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var deliveries struct{ Deliveries []WebhookDelivery }
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &deliveries))
	require.NotNil(t, deliveries.Deliveries)
	require.Empty(t, deliveries.Deliveries)
	require.Equal(t, http.StatusNotFound, srv.getJSON(t, "/api/v1/webhooks/deliveries/missing?workspace_id=ws-1", "web-token").Code)
	require.Equal(t, http.StatusForbidden, srv.getJSON(t, "/api/v1/webhooks/deliveries/missing?workspace_id=ws-1", "viewer-token").Code)
	require.Equal(t, http.StatusNotFound, srv.postJSON(t, "/api/v1/webhooks/deliveries/missing/resend", map[string]any{"workspace_id": "ws-1"}, "web-token").Code)

	test := func(token string) (int, string) {
		rec := srv.postJSON(t, "/api/v1/webhooks/"+id+"/test", map[string]any{"workspace_id": "ws-1"}, token)
		return rec.Code, rec.Body.String()
	}
	code, _ = test("viewer-token")
	require.Equal(t, http.StatusForbidden, code)
	code, body := test("web-token")
	require.Equal(t, http.StatusBadRequest, code)
	require.Contains(t, body, "turn the webhook on first")

	require.Equal(t, http.StatusNoContent, srv.deleteJSON(t, "/api/v1/webhooks/"+id+"?workspace_id=ws-1", "web-token").Code)
	require.Equal(t, http.StatusNotFound, srv.deleteJSON(t, "/api/v1/webhooks/"+id+"?workspace_id=ws-1", "web-token").Code)
}
