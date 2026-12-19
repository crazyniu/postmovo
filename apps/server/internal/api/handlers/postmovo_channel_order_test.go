package handlers

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/crypto"
	"github.com/openpost/backend/internal/services/entitlements"
)

func TestChannelOrderSetsTheAccountListOrder(t *testing.T) {
	t.Parallel()
	srv := newWorkspaceTestServer(t, entitlements.NewSelfHostedService())
	seedWorkspaceUserAndMember(t, srv.db, "user-1", "user@example.com", models.WorkspaceRoleAdmin)
	created := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	accounts := []models.SocialAccount{
		{ID: "oldest", WorkspaceID: "ws-1", Platform: "youtube", AccountID: "yt-1", Slug: "yt-1", AccessTokenEnc: []byte("token"), IsActive: true, CreatedAt: created},
		{ID: "middle", WorkspaceID: "ws-1", Platform: "tiktok", AccountID: "tt-1", Slug: "tt-1", AccessTokenEnc: []byte("token"), IsActive: true, CreatedAt: created.Add(time.Hour)},
		{ID: "newest", WorkspaceID: "ws-1", Platform: "bluesky", AccountID: "bs-1", Slug: "bs-1", AccessTokenEnc: []byte("token"), IsActive: true, CreatedAt: created.Add(2 * time.Hour)},
	}
	_, err := srv.db.NewInsert().Model(&accounts).Exec(t.Context())
	require.NoError(t, err)
	handler := NewOAuthHandler(srv.db, crypto.NewTokenEncryptor("test-key"), nil, testAuthenticator{}, false, "https://app.openpost.test")
	handler.ListAccounts(srv.api)
	handler.SetChannelOrder(srv.api)

	listed := func() []string {
		res := oauthSelectionRequest(t, srv.echo, http.MethodGet, "/api/v1/accounts?workspace_id=ws-1", nil, true)
		require.Equal(t, http.StatusOK, res.Code, res.Body.String())
		var body []AccountResponse
		require.NoError(t, json.Unmarshal(res.Body.Bytes(), &body))
		ids := make([]string, 0, len(body))
		for _, account := range body {
			ids = append(ids, account.ID)
		}
		return ids
	}
	setOrder := func(ids ...string) int {
		body := map[string]any{"workspace_id": "ws-1", "account_ids": ids}
		return oauthSelectionRequest(t, srv.echo, http.MethodPut, "/api/v1/accounts/order", body, true).Code
	}

	require.Equal(t, []string{"newest", "middle", "oldest"}, listed())
	require.Equal(t, http.StatusOK, setOrder("oldest", "newest"))
	// Placed channels come first; the one left out follows.
	require.Equal(t, []string{"oldest", "newest", "middle"}, listed())
	require.Equal(t, http.StatusOK, setOrder("middle", "oldest", "newest"))
	require.Equal(t, []string{"middle", "oldest", "newest"}, listed())

	require.Equal(t, http.StatusUnprocessableEntity, setOrder("middle", "middle"))
	require.Equal(t, http.StatusUnprocessableEntity, setOrder("middle", "elsewhere"))
	require.Equal(t, []string{"middle", "oldest", "newest"}, listed(), "a rejected order leaves the saved one")
}
