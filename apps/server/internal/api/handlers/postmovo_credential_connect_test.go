package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humaecho"
	"github.com/labstack/echo/v4"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/platform"
	"github.com/openpost/backend/internal/services/account_saver"
	"github.com/openpost/backend/internal/services/crypto"
	"github.com/openpost/backend/internal/services/providerreadiness"
	"github.com/stretchr/testify/require"
)

type fakeWordPress struct{ *platform.WordPressAdapter }

func (fakeWordPress) ConnectWithCredentials(_ context.Context, values map[string]string) (*platform.CredentialConnection, error) {
	if values["application_password"] != "good password" {
		return nil, &platform.CredentialError{Message: "WordPress refused the sign-in."}
	}
	return &platform.CredentialConnection{
		InstanceURL: values["site_url"], Token: &platform.TokenResult{AccessToken: "basic-pair", TokenType: "Basic"},
		Profile: &platform.UserProfile{ID: "example.com:3", Username: "example.com"},
	}, nil
}

func TestConnectWithCredentials(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	db := newMCPTestServer(t).db
	e := echo.New()
	api := humaecho.NewV4WithGroup(e, e.Group("/api/v1"), huma.DefaultConfig("Test", "1"))
	apps := []platform.AppConfig{{Provider: "wordpress"}, {Provider: "devto"}, {Provider: "nostr"}}
	providers, _, err := platform.BuildAdapterRegistry(apps, platform.RegistryOptions{})
	require.NoError(t, err)
	providers["wordpress"] = fakeWordPress{platform.NewWordPressAdapter("")}
	runtime, err := providerreadiness.NewConfigurationCatalog(providerreadiness.OperatorRuntimeApps(apps, providerreadiness.ProviderEnvironmentProduction))
	require.NoError(t, err)
	readiness := providerreadiness.NewService(providerreadiness.NewRepository(db), providerreadiness.ServiceOptions{ManagedProduction: true, Configurations: runtime, DefaultControl: providerreadiness.RuntimeControlStateEnabled})
	encryptor := crypto.NewTokenEncryptor("test-master-key")
	h := NewOAuthHandler(db, encryptor, providers, browserSessionTestAuthenticator(), false, "")
	h.SetProviderReadiness(readiness)
	h.ListProviders(api)
	h.RegisterCredentialConnect(api)

	listed := publicationApplicationRequest(ctx, t, e, http.MethodGet, "/api/v1/accounts/providers?workspace_id=ws-1", nil)
	require.Equal(t, http.StatusOK, listed.Code)
	var infos []ProviderInfo
	require.NoError(t, json.Unmarshal(listed.Body.Bytes(), &infos))
	found := map[string]ProviderInfo{}
	for _, info := range infos {
		if info.AuthMode == authModeCredentials {
			found[info.Platform] = info
		}
	}
	require.Len(t, found, 3)
	require.True(t, found["wordpress"].Readiness.Connectable, "%+v", found["wordpress"].Readiness)
	require.Equal(t, []platform.CredentialField{{Key: "site_url", Kind: "url"}, {Key: "username", Kind: "text"}, {Key: "application_password", Kind: "password"}}, found["wordpress"].CredentialFields)

	connect := func(network, password string) (int, string) {
		response := publicationApplicationRequest(ctx, t, e, http.MethodPost, "/api/v1/accounts/credentials", map[string]any{
			"workspace_id": "ws-1", "platform": network,
			"values": map[string]string{"site_url": "https://example.com", "username": "ana", "application_password": password, "undeclared": "x"},
		})
		return response.Code, response.Body.String()
	}
	code, body := connect("wordpress", "wrong password")
	require.Equal(t, http.StatusBadRequest, code)
	require.Contains(t, body, "WordPress refused the sign-in.")
	require.NotContains(t, body, "wrong password")
	code, _ = connect("youtube", "good password")
	require.Equal(t, http.StatusBadRequest, code)

	code, body = connect("wordpress", "good password")
	require.Equal(t, http.StatusOK, code, body)
	require.NotContains(t, body, "basic-pair")
	var account models.SocialAccount
	require.NoError(t, db.NewSelect().Model(&account).Where("workspace_id='ws-1' AND platform='wordpress'").Scan(ctx))
	require.Equal(t, "https://example.com", account.InstanceURL)
	require.Equal(t, "example.com:3", account.AccountID)
	var grant models.OAuthGrant
	require.NoError(t, db.NewSelect().Model(&grant).Where("id = ?", account.OAuthGrantID).Scan(ctx))
	token, err := encryptor.Decrypt(grant.AccessTokenEnc)
	require.NoError(t, err)
	require.Equal(t, "basic-pair", token)
	saved, ok := h.provider("wordpress:https://example.com")
	require.True(t, ok, "the site's own adapter is ready to publish")
	require.IsType(t, &platform.WordPressAdapter{}, saved)

	_, err = db.ExecContext(ctx, "UPDATE workspace_members SET role='viewer' WHERE user_id='user-1' AND workspace_id='ws-1'")
	require.NoError(t, err)
	code, _ = connect("wordpress", "good password")
	require.Equal(t, http.StatusForbidden, code)
}

func TestAccountConnectionErrorKeepsThePlansWords(t *testing.T) {
	t.Parallel()
	const words = "Your plan connects 3 channels. Start the free trial or upgrade to connect more."
	for _, test := range []struct {
		err    error
		status int
		detail string
	}{
		{fmt.Errorf("saving: %w", account_saver.SocialAccountLimitError(words)), http.StatusPaymentRequired, words},
		{account_saver.SocialAccountLimitError("social account limit exceeded"), http.StatusForbidden, "Social account limit reached for this workspace. Upgrade your plan or disconnect an account, then try again."},
		{errors.New("pq: duplicate key value"), http.StatusForbidden, "Failed to save account"},
	} {
		var problem huma.StatusError
		require.ErrorAs(t, accountConnectionError(test.err), &problem)
		require.Equal(t, test.status, problem.GetStatus())
		require.Contains(t, problem.Error(), test.detail)
	}
}
