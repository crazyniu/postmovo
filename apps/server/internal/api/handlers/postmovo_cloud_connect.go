package handlers

// PostMovo fork: connecting a channel on a self-hosted server with the API key
// of a PostMovo account. The person signs in on PostMovo's own page, with
// PostMovo's network apps, and comes back with the name of that sign-in. This
// server then asks the cloud which channels were connected and stores their
// names. No token of a network ever reaches it.

import (
	"context"
	"log"
	"net/url"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/openpost/backend/internal/platform"
	"github.com/openpost/backend/internal/postmovocloud"
	"github.com/openpost/backend/internal/services/account_saver"
	"github.com/openpost/backend/internal/services/oauthstate"
	"github.com/openpost/backend/internal/services/providerreadiness"
)

// startCloudSignIn opens PostMovo's sign-in page for one network.
func (h *OAuthHandler) startCloudSignIn(
	ctx context.Context,
	input *GetAuthURLInput,
	userID string,
	cloud *postmovocloud.Cloud,
	intent providerreadiness.ExecutionIntent,
) (*GetAuthURLOutput, error) {
	cloudWorkspaceID, err := cloud.Workspace(ctx)
	if err != nil {
		return nil, huma.Error409Conflict(err.Error())
	}
	connectLinkID, connectAttempt := connectAttemptFromContext(ctx)
	state, err := h.oauthStates.Create(ctx, oauthstate.Payload{
		UserID: userID, WorkspaceID: input.WorkspaceID, Platform: input.Platform, ExecutionIntent: string(intent),
		ConnectLinkID: connectLinkID, ConnectAttempt: connectAttempt, App: input.App, CloudWorkspaceID: cloudWorkspaceID,
	})
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to create oauth state")
	}
	returnURL := h.frontendURL + "/api/v1/accounts/" + input.Platform + "/callback?" + url.Values{"state": {state}}.Encode()
	page, err := cloud.SignInPage(ctx, cloudWorkspaceID, input.Platform, returnURL)
	if err != nil {
		return nil, huma.Error409Conflict(err.Error())
	}
	out := &GetAuthURLOutput{}
	out.Body.URL = page
	return out, nil
}

// finishCloudSignIn saves the channels a person connected on PostMovo's page.
func (h *OAuthHandler) finishCloudSignIn(ctx context.Context, input *OAuthCallbackInput) (*huma.StreamResponse, error) {
	if input.ConnectStatus != connectLinkConnected {
		return h.redirectWithOAuthFeedback("cancelled", "", h.callbackErrorWorkspace(ctx, input))
	}
	session, resp, err := h.resolveOAuthCallbackSession(ctx, input)
	if err != nil || resp != nil {
		return resp, err
	}
	adapter, _ := h.provider(input.Platform + ":" + platform.ConnectionModePostMovo)
	cloud := postmovocloud.Of(adapter)
	if cloud == nil || session.cloudWorkspaceID == "" {
		return h.redirectWithOAuthFailure(input.Platform, "invalid_state", nil, session.workspaceID)
	}
	channels, err := cloud.Connected(ctx, session.cloudWorkspaceID, input.ConnectLinkID, input.State, input.Platform)
	if err != nil {
		return h.redirectWithOAuthFailure(input.Platform, "authorization_failed", err, session.workspaceID)
	}
	accounts, err := h.saveCloudChannels(ctx, session, input.Platform, adapter, channels)
	if err != nil {
		return h.redirectWithOAuthFailure(input.Platform, "account_save_failed", err, session.workspaceID)
	}
	return redirectResponse(h.newChannelURL(session.workspaceID, strings.Join(accounts.ids, ","), accounts.first)), nil
}

type savedChannels struct {
	ids   []string
	first bool
}

func (h *OAuthHandler) saveCloudChannels(
	ctx context.Context,
	session *oauthCallbackSession,
	network string,
	adapter platform.Adapter,
	channels []platform.SelectedAccount,
) (savedChannels, error) {
	inputs := make([]account_saver.SaveAccountInput, 0, len(channels))
	for _, channel := range channels {
		inputs = append(inputs, account_saver.SaveAccountInput{
			Actor: workspaceActor(ctx, session.userID), UserID: session.userID, WorkspaceID: session.workspaceID,
			PlatformName: network, AccountID: channel.AccountID, AccountUsername: channel.AccountUsername, DisplayName: channel.DisplayName,
			AccountAvatarURL: channel.AccountAvatarURL, InstanceURL: channel.InstanceURL,
			Token: channel.Token, CapabilityState: channel.CapabilityState,
			Grant: authorizationGrantInput(adapter, channel.AccountID),
		})
	}
	accounts, err := h.accountSaver.SaveAccountsFromInputs(ctx, inputs)
	if err != nil {
		return savedChannels{}, err
	}
	saved := savedChannels{first: accounts[0].ClaimedFirst}
	for _, account := range accounts {
		recordConnectedAccount(ctx, account.ID)
		saved.ids = append(saved.ids, account.ID)
	}
	return saved, nil
}

// showCloudNetworks keeps the networks a server connects with its PostMovo API
// key in step with what the account behind the key can connect. When the cloud
// can't be asked they stay as they are, and connecting says what is wrong.
func (h *OAuthHandler) showCloudNetworks(ctx context.Context, infos []ProviderInfo) []ProviderInfo {
	var open map[string]bool
	for i := range infos {
		adapter, _ := h.provider(infos[i].Platform)
		cloud := postmovocloud.Of(adapter)
		if cloud == nil {
			continue
		}
		if open == nil {
			var err error
			if open, err = cloud.Networks(ctx); err != nil {
				log.Printf("[PostMovo cloud] %v", err)
				return infos
			}
		}
		if !open[infos[i].Platform] {
			infos[i].plan()
		}
	}
	return infos
}
