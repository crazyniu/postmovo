package handlers

// PostMovo fork: one endpoint connects every network whose accounts are a
// typed key, token or application password. The provider list names the
// fields each network needs.

import (
	"context"
	"errors"
	"log"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/openpost/backend/internal/api/middleware"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/platform"
	"github.com/openpost/backend/internal/services/account_saver"
)

const authModeCredentials = "credentials"

// maxCredentialValueLength bounds one typed value. Site addresses and tokens
// stay far below it.
const maxCredentialValueLength = 4096

var chatNetworkCapabilities = []string{"Chat messages", "Scheduling", "MCP workflows"}

var credentialNetworkCapabilities = []string{"Articles", "Scheduling", "Platform variants", "MCP workflows"}

// credentialNetworkCatalog lists these networks for the connect page.
var credentialNetworkCatalog = []ProviderInfo{
	{Platform: "wordpress", DisplayName: "WordPress", Description: "Publish articles to your own WordPress site.", Capabilities: credentialNetworkCapabilities},
	{Platform: "devto", DisplayName: "DEV", Description: "Publish articles to dev.to.", Capabilities: credentialNetworkCapabilities},
	{Platform: "hashnode", DisplayName: "Hashnode", Description: "Publish articles to a Hashnode blog on its Pro plan.", Capabilities: credentialNetworkCapabilities},
	{Platform: "nostr", DisplayName: "Nostr", Description: "Post notes to public Nostr relays.", Capabilities: []string{"Text posts", "Image posts", "Scheduling", "MCP workflows"}},
	{Platform: "listmonk", DisplayName: "listmonk", Description: "Send emails to a list on your own listmonk server.", Capabilities: []string{"Email campaigns", "Scheduling", "MCP workflows"}},
	{Platform: "whop", DisplayName: "Whop", Description: "Post to the forums of your Whop business.", Capabilities: []string{"Forum posts", "Image posts", "Scheduling", "MCP workflows"}},
}

// oauthNetworkCatalog lists the fork's networks that sign in with a redirect.
var oauthNetworkCatalog = []ProviderInfo{
	{Platform: "tumblr", DisplayName: "Tumblr", AuthMode: "oauth", Description: "Post text, photos and videos to your Tumblr blogs.", Capabilities: []string{"Text posts", "Image posts", "Videos", "Scheduling", "MCP workflows"}},
	{Platform: "twitch", DisplayName: "Twitch", AuthMode: "oauth", Description: "Send messages and announcements to your Twitch chat.", Capabilities: chatNetworkCapabilities},
	{Platform: "kick", DisplayName: "Kick", AuthMode: "oauth", Description: "Send messages to your Kick chat.", Capabilities: chatNetworkCapabilities},
	{Platform: "slack", DisplayName: "Slack", AuthMode: "oauth", Description: "Send messages and pictures to your Slack channels.", Capabilities: []string{"Channel messages", "Image posts", "Scheduling", "MCP workflows"}},
	{Platform: "dribbble", DisplayName: "Dribbble", AuthMode: "oauth", Description: "Publish shots to your Dribbble profile.", Capabilities: []string{"Shots", "Scheduling", "MCP workflows"}},
}

func credentialNetworkInfos(providers map[string]platform.Adapter) []ProviderInfo {
	infos := make([]ProviderInfo, 0, len(credentialNetworkCatalog))
	for _, item := range credentialNetworkCatalog {
		connector, ok := providers[item.Platform].(platform.CredentialConnector)
		if !ok {
			continue
		}
		item.AuthMode = authModeCredentials
		item.ConnectionModes = []string{platform.ConnectionModeAppPassword}
		item.CredentialFields = connector.CredentialFields()
		infos = append(infos, providerInfoWithStatus(providers, item))
	}
	return infos
}

type ConnectCredentialsInput struct {
	Body struct {
		WorkspaceID string            `json:"workspace_id" minLength:"1" doc:"Workspace that gets the channel"`
		Platform    string            `json:"platform" minLength:"1" maxLength:"32" doc:"Provider key from the provider list"`
		Values      map[string]string `json:"values" doc:"One value for each of the provider's credential_fields" writeOnly:"true"`
		Intent      string            `json:"intent,omitempty" enum:"production,certification_test" doc:"Typed execution intent; certification_test requires an unscoped instance administrator"`
	}
}

type ConnectCredentialsOutput struct{ Body AccountConnectionResponse }

// Huma may include rejected credentials or malformed request bodies in
// validation details. Suppress those details only on credential routes.
type credentialAPI struct{ huma.API }

func (api credentialAPI) Transform(ctx huma.Context, status string, body any) (any, error) {
	switch problem := body.(type) {
	case *ErrorModel:
		problem.Errors = nil
	case *huma.ErrorModel:
		problem.Errors = nil
	}
	return api.API.Transform(ctx, status, body)
}

func (h *OAuthHandler) RegisterCredentialConnect(api huma.API) {
	api = credentialAPI{api}
	huma.Register(api, huma.Operation{
		OperationID: "connect-account-with-credentials", Method: http.MethodPost, Path: "/accounts/credentials",
		Summary: "Connect a channel with a key, token or application password", Tags: []string{tagAccounts},
		Middlewares: huma.Middlewares{middleware.AuthMiddleware(api, h.auth)}, MaxBodyBytes: 32768, Errors: []int{400, 403, 409},
	}, h.connectWithCredentials)
}

func (h *OAuthHandler) connectWithCredentials(ctx context.Context, input *ConnectCredentialsInput) (*ConnectCredentialsOutput, error) {
	userID := middleware.GetUserID(ctx)
	provider, workspaceID := input.Body.Platform, input.Body.WorkspaceID
	intent, err := h.connectionIntent(ctx, input.Body.Intent)
	if err != nil {
		return nil, err
	}
	if err := h.ensureCanStartAccountConnection(ctx, workspaceID, userID, provider); err != nil {
		return nil, err
	}
	adapter, _ := h.provider(provider)
	connector, ok := adapter.(platform.CredentialConnector)
	if !ok {
		return nil, huma.Error400BadRequest("This network does not connect with typed credentials.")
	}
	if err := h.requireProviderConnection(ctx, provider, "", intent); err != nil {
		return nil, err
	}
	values := make(map[string]string, len(connector.CredentialFields()))
	for _, field := range connector.CredentialFields() {
		value := input.Body.Values[field.Key]
		if len(value) > maxCredentialValueLength {
			return nil, huma.Error400BadRequest("A value is too long. Check the details and try again.")
		}
		values[field.Key] = value
	}
	connection, err := connector.ConnectWithCredentials(ctx, values)
	if err != nil {
		var rejected *platform.CredentialError
		if errors.As(err, &rejected) {
			return nil, huma.Error400BadRequest(rejected.Message)
		}
		log.Printf("[CredentialConnect] provider=%s error=%v", provider, err)
		return nil, huma.Error400BadRequest("Could not connect. Check the details and try again.")
	}
	var account platform.Adapter = connector
	if connection.InstanceURL != "" {
		if account, ok = platform.NewInstanceAdapter(provider, connection.InstanceURL); !ok {
			return nil, huma.Error400BadRequest("Could not connect. Check the details and try again.")
		}
		h.registerProvider(platform.AccountProviderKey(provider, connection.InstanceURL, ""), account)
	}
	if err := h.requireProviderConnectionCompletion(ctx, provider, "", string(intent), userID); err != nil {
		return nil, err
	}
	saved, err := h.accountSaver.SaveAccountFromInput(ctx, account_saver.SaveAccountInput{
		Actor: workspaceActor(ctx, userID), UserID: userID, WorkspaceID: workspaceID, PlatformName: provider,
		AccountID: connection.Profile.ID, AccountUsername: connection.Profile.Username,
		DisplayName: connection.Profile.DisplayName, AccountAvatarURL: connection.Profile.AvatarURL,
		InstanceURL: connection.InstanceURL, Token: connection.Token, CapabilityState: connection.Profile.CapabilityState,
		Grant: authorizationGrantInput(account, connection.Profile.ID),
	})
	if err != nil {
		log.Printf("[CredentialConnect] provider=%s failed to save account: %v", provider, err)
		return nil, accountConnectionError(err)
	}
	return &ConnectCredentialsOutput{Body: h.normalizedAccountConnectionResponse(workspaceID, []*models.SocialAccount{saved}, saved.ClaimedFirst)}, nil
}
