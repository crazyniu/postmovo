package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humaecho"
	"github.com/labstack/echo/v4"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/platform"
	"github.com/openpost/backend/internal/services/crypto"
	"github.com/openpost/backend/internal/services/providerreadiness"
	"github.com/stretchr/testify/require"
)

const slackTestBotToken = "xoxb-unit-fake"

type slackTestProvider struct{ *platform.SlackAdapter }

func (slackTestProvider) ExchangeCode(context.Context, string, map[string]string) (*platform.TokenResult, error) {
	return &platform.TokenResult{AccessToken: slackTestBotToken, TokenType: "Bearer", Extra: map[string]string{"scope": "chat:write", "_grant_subject": "T01:U01"}}, nil
}

func (slackTestProvider) GetProfile(context.Context, string) (*platform.UserProfile, error) {
	return &platform.UserProfile{ID: "T01:U01", Username: "postmovo"}, nil
}

func (slackTestProvider) ListAccountSelections(context.Context, *platform.TokenResult) ([]platform.AccountSelectionOption, error) {
	return []platform.AccountSelectionOption{{ID: "C1234567", DisplayName: "#updates"}, {ID: "C7654321", DisplayName: "#sales"}}, nil
}

func (slackTestProvider) SelectAccount(_ context.Context, token *platform.TokenResult, id string) (*platform.SelectedAccount, error) {
	return &platform.SelectedAccount{AccountID: id, AccountUsername: "#" + id, Token: token, CapabilityState: map[string]string{"slack_bot": "T01:U01"}}, nil
}

func TestSlackSignInConnectsSeveralChannelsAndSchedules(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	db := newMCPTestServer(t).db
	e := echo.New()
	api := humaecho.NewV4WithGroup(e, e.Group("/api/v1"), huma.DefaultConfig("Test", "1"))
	apps := []platform.AppConfig{{Provider: "slack", ClientID: "1.2", ClientSecret: "app-secret", RedirectURI: "https://openpost.test/api/v1/accounts/slack/callback"}}
	providers, _, err := platform.BuildAdapterRegistry(apps, platform.RegistryOptions{})
	require.NoError(t, err)
	adapter, ok := providers["slack"].(*platform.SlackAdapter)
	require.True(t, ok)
	providers["slack"] = slackTestProvider{adapter}
	runtime, err := providerreadiness.NewConfigurationCatalog(providerreadiness.OperatorRuntimeApps(apps, providerreadiness.ProviderEnvironmentProduction))
	require.NoError(t, err)
	readiness := providerreadiness.NewService(providerreadiness.NewRepository(db), providerreadiness.ServiceOptions{ManagedProduction: true, Configurations: runtime, DefaultControl: providerreadiness.RuntimeControlStateEnabled})
	encryptor := crypto.NewTokenEncryptor("test-master-key")
	h := NewOAuthHandler(db, encryptor, providers, browserSessionTestAuthenticator(), false, "https://openpost.test")
	h.SetProviderReadiness(readiness)
	h.ListProviders(api)
	h.GetAuthURL(api)
	h.Callback(api)
	h.CompleteAccountSelection(api)

	listed := publicationApplicationRequest(ctx, t, e, http.MethodGet, "/api/v1/accounts/providers?workspace_id=ws-1", nil)
	require.Equal(t, http.StatusOK, listed.Code)
	var infos []ProviderInfo
	require.NoError(t, json.Unmarshal(listed.Body.Bytes(), &infos))
	var offered []ProviderInfo
	for _, info := range infos {
		if info.Platform == "slack" {
			offered = append(offered, info)
		}
	}
	require.Len(t, offered, 1)
	require.Equal(t, "oauth", offered[0].AuthMode)
	require.True(t, offered[0].Readiness.Connectable, "%+v", offered[0].Readiness)

	started := publicationApplicationRequest(ctx, t, e, http.MethodGet, "/api/v1/accounts/slack/auth-url?workspace_id=ws-1", nil)
	require.Equal(t, http.StatusOK, started.Code, started.Body.String())
	var auth struct {
		URL string `json:"url"`
	}
	require.NoError(t, json.Unmarshal(started.Body.Bytes(), &auth))
	approval, err := url.Parse(auth.URL)
	require.NoError(t, err)
	require.Equal(t, "slack.com", approval.Host)
	returned := publicationApplicationRequest(ctx, t, e, http.MethodGet, "/api/v1/accounts/slack/callback?code=granted&state="+url.QueryEscape(approval.Query().Get("state")), nil)
	require.Equal(t, http.StatusTemporaryRedirect, returned.Code, returned.Body.String())
	location, err := url.Parse(returned.Header().Get("Location"))
	require.NoError(t, err)
	require.Equal(t, "selection_required", location.Query().Get("status"))
	saved := publicationApplicationRequest(ctx, t, e, http.MethodPost, "/api/v1/accounts/selections/"+location.Query().Get("connection_id")+"/complete", map[string]any{"selection_ids": []string{"C1234567", "C7654321"}})
	require.Equal(t, http.StatusOK, saved.Code, saved.Body.String())
	require.NotContains(t, saved.Body.String(), slackTestBotToken)

	var accounts []models.SocialAccount
	require.NoError(t, db.NewSelect().Model(&accounts).Where("workspace_id='ws-1' AND platform='slack'").Order("account_id").Scan(ctx))
	require.Len(t, accounts, 2)
	require.Equal(t, "C1234567", accounts[0].AccountID)
	require.Equal(t, "C7654321", accounts[1].AccountID)
	require.NotEmpty(t, accounts[0].OAuthGrantID)
	require.Equal(t, accounts[0].OAuthGrantID, accounts[1].OAuthGrantID, "one approval serves every channel of the workspace")
	var grant models.OAuthGrant
	require.NoError(t, db.NewSelect().Model(&grant).Where("id = ?", accounts[0].OAuthGrantID).Scan(ctx))
	require.NotContains(t, string(grant.AccessTokenEnc), slackTestBotToken)
	decrypted, err := encryptor.Decrypt(grant.AccessTokenEnc)
	require.NoError(t, err)
	require.Equal(t, slackTestBotToken, decrypted)

	handler := NewPublicationHandler(db, testAuthenticator{}, nil)
	handler.SetProviderReadiness(readiness)
	handler.RegisterRoutes(api)
	draft := publicationApplicationRequest(ctx, t, e, http.MethodPost, "/api/v1/publications", map[string]any{
		"workspace_id": "ws-1", "content_profile": "short_text", "title": "Orchard", "source_text": "Orchard in bloom", "segments": []map[string]any{{"body": "Orchard in bloom"}}, "scheduled_at": time.Now().UTC().Add(time.Hour),
		"renditions": []map[string]any{{"social_account_id": accounts[0].ID}, {"social_account_id": accounts[1].ID}},
	})
	require.Equal(t, 200, draft.Code, draft.Body.String())
	var pub PublicationResponse
	require.NoError(t, json.Unmarshal(draft.Body.Bytes(), &pub))
	scheduled := publicationApplicationRequest(ctx, t, e, http.MethodPost, "/api/v1/publications/"+pub.ID+"/schedule", map[string]any{"expected_revision": pub.Revision})
	require.Equal(t, 200, scheduled.Code, scheduled.Body.String())
}
