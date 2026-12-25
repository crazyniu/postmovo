package handlers

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/openpost/backend/internal/api/middleware"
	"github.com/openpost/backend/internal/capabilities"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/platform"
	"github.com/openpost/backend/internal/services/workspaceaccess"
)

// What a channel can do on its network besides publishing: pin a post, say who
// follows it, and run the events and roles of a Discord server.

type PinPostInput struct {
	PathID    string `path:"id" doc:"Publication ID"`
	AccountID string `path:"account_id" doc:"Connected social account the post was published to"`
	Body      struct {
		Pinned bool `json:"pinned" doc:"true pins the post, false takes the pin away"`
	}
}

type PinPostOutput struct {
	Body PinnedPost
}

type PinnedPost struct {
	PublicationID string `json:"publication_id"`
	AccountID     string `json:"account_id"`
	Pinned        bool   `json:"pinned"`
}

type AudienceInput struct {
	AccountID string `path:"account_id" doc:"Connected social account ID"`
}

type AudienceOutput struct {
	Body platform.Audience
}

type DiscordServerInput struct {
	AccountID string `path:"account_id" doc:"Connected Discord account ID"`
}

type DiscordEventList struct {
	Events []platform.DiscordEvent `json:"events"`
}

type DiscordEventsOutput struct {
	Body DiscordEventList
}

type DiscordEventOutput struct {
	Body platform.DiscordEvent
}

type CreateDiscordEventInput struct {
	DiscordServerInput
	Body platform.DiscordEventChange
}

type DiscordEventInput struct {
	DiscordServerInput
	EventID string `path:"event_id" doc:"ID from the list of events"`
}

type UpdateDiscordEventInput struct {
	DiscordEventInput
	Body platform.DiscordEventChange
}

type DiscordRoleList struct {
	Roles []platform.DiscordRole `json:"roles"`
}

type DiscordRolesOutput struct {
	Body DiscordRoleList
}

type DiscordMemberRoleInput struct {
	DiscordServerInput
	UserID string `path:"user_id" doc:"Member, a value of the publishing option source discord_members"`
	RoleID string `path:"role_id" doc:"ID from the list of roles"`
}

func (h *DestinationOptionsHandler) registerNetworkActions(api huma.API) {
	operation := func(id, method, path, summary, description string, status int, tag string) huma.Operation {
		return huma.Operation{
			OperationID: id, Method: method, Path: path, Summary: summary, Description: description, Tags: []string{tag},
			Middlewares: huma.Middlewares{middleware.AuthMiddleware(api, h.auth)}, DefaultStatus: status, Errors: []int{400, 403, 404, 409, 502},
		}
	}
	const events = "/accounts/{account_id}/discord/events"
	const memberRole = "/accounts/{account_id}/discord/members/{user_id}/roles/{role_id}"
	huma.Register(api, operation("pin-publication-rendition", http.MethodPut, "/publications/{id}/renditions/{account_id}/pin",
		"Pin or unpin a published post", "Pins a published post on Mastodon, Bluesky, WordPress, Discord or Telegram, or takes the pin away. Bluesky keeps one pinned post, so a new pin replaces the old one.", http.StatusOK, tagPublications), h.pinPost)
	huma.Register(api, operation("get-account-audience", http.MethodGet, "/accounts/{account_id}/audience",
		"Get who follows an account", "Reads the age, gender, country and city of the followers of an Instagram or Threads account from the network. The network gives no numbers below 100 followers.", http.StatusOK, tagAccounts), h.readAudience)
	huma.Register(api, operation("list-discord-events", http.MethodGet, events,
		"List the events of a Discord server", "Lists the coming and running events of the server, first one first.", http.StatusOK, tagAccounts), h.listDiscordEvents)
	huma.Register(api, operation("create-discord-event", http.MethodPost, events,
		"Create an event in a Discord server", "Members see the event at once. Give a location and an end, or a voice or stage channel. List the events before you repeat a request that got no answer.", http.StatusCreated, tagAccounts), h.createDiscordEvent)
	huma.Register(api, operation("update-discord-event", http.MethodPatch, events+"/{event_id}",
		"Change an event of a Discord server", "Changes only the fields you send.", http.StatusOK, tagAccounts), h.updateDiscordEvent)
	huma.Register(api, operation("delete-discord-event", http.MethodDelete, events+"/{event_id}",
		"Delete an event of a Discord server", "Takes the event off the server for good. An event that is already gone counts as deleted.", http.StatusNoContent, tagAccounts), h.deleteDiscordEvent)
	huma.Register(api, operation("list-discord-roles", http.MethodGet, "/accounts/{account_id}/discord/roles",
		"List the roles of a Discord server", "Lists the server's roles, highest first, and whether PostMovo can give each one.", http.StatusOK, tagAccounts), h.listDiscordRoles)
	huma.Register(api, operation("add-discord-member-role", http.MethodPut, memberRole,
		"Give a Discord member a role", "Needs a workspace admin. PostMovo never gives a role that can run the server.", http.StatusNoContent, tagAccounts), h.addDiscordRole)
	huma.Register(api, operation("remove-discord-member-role", http.MethodDelete, memberRole,
		"Take a role from a Discord member", "Needs a workspace admin.", http.StatusNoContent, tagAccounts), h.removeDiscordRole)
}

// authorizeNetworkAction loads an account the caller may act for.
func (h *DestinationOptionsHandler) authorizeNetworkAction(ctx context.Context, accountID string, level workspaceaccess.Level) (models.SocialAccount, error) {
	account, err := h.loadDestinationAccount(ctx, accountID)
	if err != nil {
		return account, err
	}
	if err := requireWorkspaceLevel(ctx, h.db, account.WorkspaceID, middleware.GetUserID(ctx), level); err != nil {
		return account, err
	}
	return account, requireExternalAccountGrants(ctx, h.db, account.WorkspaceID, []string{account.ID})
}

func (h *DestinationOptionsHandler) networkToken(ctx context.Context, account models.SocialAccount) (string, error) {
	if h.tokenSource == nil {
		return "", huma.Error502BadGateway("provider access token service is unavailable")
	}
	token, err := h.tokenSource.GetValidAccessToken(ctx, account.ID)
	if err != nil {
		return "", huma.Error502BadGateway("failed to authorize the network")
	}
	return token, nil
}

func networkActionError(account models.SocialAccount, action string, err error) error {
	var refused *platform.RefusedError
	var analytics *platform.AnalyticsError
	var answer *platform.HTTPError
	switch {
	case err == nil:
		return nil
	case errors.As(err, &refused):
		return huma.Error409Conflict(refused.Message)
	case errors.Is(err, platform.ErrOptionInput):
		return huma.Error400BadRequest(strings.TrimPrefix(err.Error(), platform.ErrOptionInput.Error()+": "))
	case errors.As(err, &analytics) && analytics.Status == platform.AnalyticsStatusPermissionRequired:
		return huma.Error403Forbidden("Reconnect this channel to allow PostMovo to read its insights")
	}
	log.Printf("failed network action=%s account=%s provider=%s: %v", action, account.ID, account.Platform, err)
	if errors.As(err, &answer) && answer.StatusCode == http.StatusTooManyRequests {
		return huma.Error409Conflict("The network asks PostMovo to wait. Try again in a few minutes")
	}
	return huma.Error502BadGateway("The network did not confirm this. Look at it there before you try again")
}

func (h *DestinationOptionsHandler) pinPost(ctx context.Context, input *PinPostInput) (*PinPostOutput, error) {
	account, err := h.authorizeNetworkAction(ctx, input.AccountID, workspaceaccess.LevelEdit)
	if err != nil {
		return nil, err
	}
	publicationID := publicationPathID(input.PathID)
	var rendition models.Rendition
	err = h.db.NewSelect().Model(&rendition).Column("rendition.status", "rendition.external_id", "rendition.external_url").
		Join("JOIN publications ON publications.id = rendition.publication_id").
		Where("rendition.publication_id = ? AND rendition.social_account_id = ? AND publications.workspace_id = ?", publicationID, account.ID, account.WorkspaceID).
		Limit(1).Scan(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, huma.Error404NotFound("publication destination not found")
	}
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to load the post")
	}
	if rendition.Status != models.RenditionStatusPublished || rendition.ExternalID == "" {
		return nil, huma.Error409Conflict("Only published posts can be pinned.")
	}
	var pinner platform.PublishedPostPinner
	var ok bool
	var token string
	if account.Platform == capabilities.ProviderTelegram {
		pinner, ok = h.telegram.(platform.PublishedPostPinner)
	} else if pinner, ok = h.adapterForDestinationAccount(account).(platform.PublishedPostPinner); ok {
		if token, err = h.networkToken(ctx, account); err != nil {
			return nil, err
		}
	}
	if !ok {
		return nil, huma.Error400BadRequest("PostMovo can pin posts on Mastodon, Bluesky, WordPress, Discord and Telegram only")
	}
	post := platform.PublishedPost{AccountID: account.AccountID, ExternalID: rendition.ExternalID, ExternalURL: rendition.ExternalURL}
	if err := networkActionError(account, "pin", pinner.PinPublishedPost(ctx, token, post, input.Body.Pinned)); err != nil {
		return nil, err
	}
	return &PinPostOutput{Body: PinnedPost{PublicationID: publicationID, AccountID: account.ID, Pinned: input.Body.Pinned}}, nil
}

func (h *DestinationOptionsHandler) readAudience(ctx context.Context, input *AudienceInput) (*AudienceOutput, error) {
	account, err := h.authorizeNetworkAction(ctx, input.AccountID, workspaceaccess.LevelRead)
	if err != nil {
		return nil, err
	}
	provider, ok := h.adapterForDestinationAccount(account).(platform.AudienceProvider)
	if !ok {
		return nil, huma.Error400BadRequest("PostMovo can read who follows Instagram and Threads channels only")
	}
	token, err := h.networkToken(ctx, account)
	if err != nil {
		return nil, err
	}
	state := map[string]string{}
	_ = json.Unmarshal([]byte(account.CapabilityState), &state)
	audience, err := provider.FetchAudience(ctx, token, platform.AccountAnalyticsRequest{
		AccountID: account.AccountID, GrantedScopes: strings.Fields(account.GrantedScopes), CapabilityState: state,
	})
	if err := networkActionError(account, "audience", err); err != nil {
		return nil, err
	}
	return &AudienceOutput{Body: audience}, nil
}

// discordServer finds the server an account stands for. The ID comes from the
// stored credential, never from the caller.
func (h *DestinationOptionsHandler) discordServer(ctx context.Context, accountID string, level workspaceaccess.Level) (models.SocialAccount, platform.DiscordServer, string, error) {
	account, err := h.authorizeNetworkAction(ctx, accountID, level)
	if err != nil {
		return account, nil, "", err
	}
	server, ok := h.adapterForDestinationAccount(account).(platform.DiscordServer)
	if !ok {
		return account, nil, "", huma.Error400BadRequest("Events and roles need a Discord channel connected with the PostMovo bot")
	}
	credential, err := h.networkToken(ctx, account)
	if err != nil {
		return account, nil, "", err
	}
	guildID, err := platform.DiscordServerOf(credential)
	return account, server, guildID, networkActionError(account, "discord-server", err)
}

func (h *DestinationOptionsHandler) listDiscordEvents(ctx context.Context, input *DiscordServerInput) (*DiscordEventsOutput, error) {
	account, server, guildID, err := h.discordServer(ctx, input.AccountID, workspaceaccess.LevelRead)
	if err != nil {
		return nil, err
	}
	events, err := server.ListEvents(ctx, guildID)
	if err := networkActionError(account, "discord-events", err); err != nil {
		return nil, err
	}
	return &DiscordEventsOutput{Body: DiscordEventList{Events: events}}, nil
}

func (h *DestinationOptionsHandler) createDiscordEvent(ctx context.Context, input *CreateDiscordEventInput) (*DiscordEventOutput, error) {
	account, server, guildID, err := h.discordServer(ctx, input.AccountID, workspaceaccess.LevelEdit)
	if err != nil {
		return nil, err
	}
	event, err := server.CreateEvent(ctx, guildID, input.Body)
	if err := networkActionError(account, "discord-event-create", err); err != nil {
		return nil, err
	}
	return &DiscordEventOutput{Body: event}, nil
}

func (h *DestinationOptionsHandler) updateDiscordEvent(ctx context.Context, input *UpdateDiscordEventInput) (*DiscordEventOutput, error) {
	account, server, guildID, err := h.discordServer(ctx, input.AccountID, workspaceaccess.LevelEdit)
	if err != nil {
		return nil, err
	}
	event, err := server.UpdateEvent(ctx, guildID, input.EventID, input.Body)
	if err := networkActionError(account, "discord-event-update", err); err != nil {
		return nil, err
	}
	return &DiscordEventOutput{Body: event}, nil
}

func (h *DestinationOptionsHandler) deleteDiscordEvent(ctx context.Context, input *DiscordEventInput) (*struct{}, error) {
	account, server, guildID, err := h.discordServer(ctx, input.AccountID, workspaceaccess.LevelEdit)
	if err != nil {
		return nil, err
	}
	return nil, networkActionError(account, "discord-event-delete", server.DeleteEvent(ctx, guildID, input.EventID))
}

func (h *DestinationOptionsHandler) listDiscordRoles(ctx context.Context, input *DiscordServerInput) (*DiscordRolesOutput, error) {
	account, server, guildID, err := h.discordServer(ctx, input.AccountID, workspaceaccess.LevelRead)
	if err != nil {
		return nil, err
	}
	roles, err := server.ListRoles(ctx, guildID)
	if err := networkActionError(account, "discord-roles", err); err != nil {
		return nil, err
	}
	return &DiscordRolesOutput{Body: DiscordRoleList{Roles: roles}}, nil
}

func (h *DestinationOptionsHandler) addDiscordRole(ctx context.Context, input *DiscordMemberRoleInput) (*struct{}, error) {
	return nil, h.setDiscordRole(ctx, input, true)
}

func (h *DestinationOptionsHandler) removeDiscordRole(ctx context.Context, input *DiscordMemberRoleInput) (*struct{}, error) {
	return nil, h.setDiscordRole(ctx, input, false)
}

func (h *DestinationOptionsHandler) setDiscordRole(ctx context.Context, input *DiscordMemberRoleInput, member bool) error {
	account, server, guildID, err := h.discordServer(ctx, input.AccountID, workspaceaccess.LevelAdminister)
	if err != nil {
		return err
	}
	return networkActionError(account, "discord-role", server.SetMemberRole(ctx, guildID, input.UserID, input.RoleID, member))
}
