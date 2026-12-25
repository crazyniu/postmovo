package handlers

import (
	"context"
	"fmt"

	"github.com/openpost/backend/internal/platform"
)

type mcpDiscordMemberRole struct {
	UserID string `json:"user_id"`
	RoleID string `json:"role_id"`
	Member bool   `json:"member"`
}

func mcpNetworkActionTools() []mcpPostMovoTool {
	account := mcpTextProperty("Channel, by its ID from list_accounts.")
	server := mcpTextProperty("Discord channel connected with the PostMovo bot, by its ID from list_accounts.")
	moment := func(description string) map[string]any {
		return map[string]any{"type": "string", "format": "date-time", "description": description}
	}
	return []mcpPostMovoTool{
		{
			name: "pin_post", title: "Pin post", mode: mcpOperationExecute, openWorld: true,
			description: "Pin a published post to the top of its profile, site or channel, or take the pin away. Works on Mastodon, Bluesky, WordPress, Discord and Telegram. Bluesky keeps one pinned post, so a new pin replaces the old one.",
			status:      mcpToolStatus{Invoking: "Changing the pin", Invoked: "Pin changed"},
			properties: map[string]any{
				"post_id":    mcpTextProperty("Post ID returned by list_posts."),
				"account_id": mcpTextProperty("Channel the post was published to, by its ID from list_accounts."),
				"pinned":     map[string]any{"type": "boolean", "description": "true pins the post, false takes the pin away."},
			},
			required: []string{"post_id", "account_id", "pinned"},
			output:   mcpAuthoringSchema[PinnedPost],
			run:      (*MCPHandler).pinMCPPost,
		},
		{
			name: "get_audience", title: "Get audience", mode: mcpOperationQuery, openWorld: true,
			description: "Read who follows an Instagram or Threads channel: age, gender, country and city, with counts and percentages. The network gives nothing below 100 followers; breakdowns is then empty. For follower counts and results of posts use get_analytics.",
			status:      mcpToolStatus{Invoking: "Loading the audience", Invoked: "Audience loaded"},
			properties:  map[string]any{"account_id": account},
			required:    []string{"account_id"},
			output:      mcpAuthoringSchema[platform.Audience],
			run:         (*MCPHandler).readMCPAudience,
		},
		{
			name: "list_discord_events", title: "List Discord events", mode: mcpOperationQuery, openWorld: true,
			description: "List the coming and running events of a Discord server, with how many members are interested.",
			status:      mcpToolStatus{Invoking: "Loading events", Invoked: "Events loaded"},
			properties:  map[string]any{"account_id": server},
			required:    []string{"account_id"},
			output:      mcpAuthoringSchema[DiscordEventList],
			run:         (*MCPHandler).listMCPDiscordEvents,
		},
		{
			name: "save_discord_event", title: "Save Discord event", mode: mcpOperationExecute, openWorld: true,
			description: "Create an event in a Discord server, or change one by its event_id. Members see it at once, so agree on it with the person first. A new event needs name, starts_at, and either location with ends_at or channel_id. After a failed call look with list_discord_events before you repeat it.",
			status:      mcpToolStatus{Invoking: "Saving the event", Invoked: "Event saved"},
			properties: map[string]any{
				"account_id":  server,
				"event_id":    mcpTextProperty("Event to change, from list_discord_events. Leave it out to create one."),
				"name":        map[string]any{"type": "string", "maxLength": 100, "description": "Name members see."},
				"description": map[string]any{"type": "string", "maxLength": 1000, "description": "What the event is about."},
				"starts_at":   moment("Start, RFC3339 with offset, in the future."),
				"ends_at":     moment("End, RFC3339 with offset. An event with a location needs one."),
				"location":    map[string]any{"type": "string", "maxLength": 100, "description": "Place or link of an event outside Discord."},
				"channel_id":  mcpTextProperty("Voice or stage channel to hold the event in, as its Discord ID, instead of a location."),
			},
			required: []string{"account_id"},
			output:   mcpAuthoringSchema[platform.DiscordEvent],
			run:      (*MCPHandler).saveMCPDiscordEvent,
		},
		{
			name: "delete_discord_event", title: "Delete Discord event", mode: mcpOperationExecute, openWorld: true,
			description: "Take an event off a Discord server for good. Needs confirm=true.",
			status:      mcpToolStatus{Invoking: "Deleting the event", Invoked: "Event deleted"},
			properties: map[string]any{
				"account_id": server,
				"event_id":   mcpTextProperty("Event to delete, from list_discord_events."),
				"confirm":    mcpConfirmSchema("Must be true: a deleted event and its list of interested members cannot be brought back."),
			},
			required: []string{"account_id", "event_id"},
			output:   mcpAuthoringSchema[mcpDeleted],
			run:      (*MCPHandler).deleteMCPDiscordEvent,
		},
		{
			name: "list_discord_roles", title: "List Discord roles", mode: mcpOperationQuery, openWorld: true,
			description: "List the roles of a Discord server and whether PostMovo can give each one, with the reason when it can't.",
			status:      mcpToolStatus{Invoking: "Loading roles", Invoked: "Roles loaded"},
			properties:  map[string]any{"account_id": server},
			required:    []string{"account_id"},
			output:      mcpAuthoringSchema[DiscordRoleList],
			run:         (*MCPHandler).listMCPDiscordRoles,
		},
		{
			name: "set_discord_member_role", title: "Set Discord member role", mode: mcpOperationExecute, openWorld: true,
			description: "Give a member of a Discord server a role, or take it away. Only for workspace admins, and only roles list_discord_roles calls assignable. Find the member with list_channel_options and source discord_members. A role can open private channels, so ask the person first.",
			status:      mcpToolStatus{Invoking: "Changing the role", Invoked: "Role changed"},
			properties: map[string]any{
				"account_id": server,
				"user_id":    mcpTextProperty("Member, a value of discord_members."),
				"role_id":    mcpTextProperty("Role, from list_discord_roles."),
				"member":     map[string]any{"type": "boolean", "description": "true gives the role, false takes it away."},
			},
			required: []string{"account_id", "user_id", "role_id", "member"},
			output:   mcpAuthoringSchema[mcpDiscordMemberRole],
			run:      (*MCPHandler).setMCPDiscordRole,
		},
	}
}

// mcpNetworkAction reads the arguments of a tool that acts through a channel.
func mcpNetworkAction[T any](ctx context.Context, h *MCPHandler, args map[string]any) (T, error) {
	input, err := mcpToolInput[T](args)
	if err != nil {
		return input, err
	}
	if h.channelOptions == nil {
		return input, errMCPChannelSettingsUnavailable()
	}
	accountID, _ := args["account_id"].(string)
	return input, h.requireMCPChannel(ctx, workspaceIDFromMCPArguments(args), accountID)
}

type mcpChannelActionInput struct {
	WorkspaceID string `json:"workspace_id"`
	AccountID   string `json:"account_id"`
	EventID     string `json:"event_id"`
	Confirm     bool   `json:"confirm"`
	UserID      string `json:"user_id"`
	RoleID      string `json:"role_id"`
	Member      bool   `json:"member"`
	platform.DiscordEventChange
}

func (h *MCPHandler) pinMCPPost(ctx context.Context, args map[string]any) (any, string, error) {
	input, err := mcpNetworkAction[struct {
		WorkspaceID string `json:"workspace_id"`
		PostID      string `json:"post_id"`
		AccountID   string `json:"account_id"`
		Pinned      bool   `json:"pinned"`
	}](ctx, h, args)
	if err != nil {
		return nil, "", err
	}
	request := &PinPostInput{PathID: input.PostID, AccountID: input.AccountID}
	request.Body.Pinned = input.Pinned
	out, err := h.channelOptions.pinPost(ctx, request)
	if err != nil {
		return nil, "", err
	}
	if input.Pinned {
		return out.Body, "The post is pinned.", nil
	}
	return out.Body, "The post is no longer pinned.", nil
}

func (h *MCPHandler) readMCPAudience(ctx context.Context, args map[string]any) (any, string, error) {
	input, err := mcpNetworkAction[mcpChannelActionInput](ctx, h, args)
	if err != nil {
		return nil, "", err
	}
	out, err := h.channelOptions.readAudience(ctx, &AudienceInput{AccountID: input.AccountID})
	if err != nil {
		return nil, "", err
	}
	if len(out.Body.Breakdowns) == 0 {
		return out.Body, fmt.Sprintf("The network gives no audience numbers for this channel. It needs at least %d followers.", platform.AudienceMinimum), nil
	}
	return out.Body, fmt.Sprintf("%d breakdown(s).", len(out.Body.Breakdowns)), nil
}

func (h *MCPHandler) listMCPDiscordEvents(ctx context.Context, args map[string]any) (any, string, error) {
	input, err := mcpNetworkAction[mcpChannelActionInput](ctx, h, args)
	if err != nil {
		return nil, "", err
	}
	out, err := h.channelOptions.listDiscordEvents(ctx, &DiscordServerInput{AccountID: input.AccountID})
	if err != nil {
		return nil, "", err
	}
	return out.Body, fmt.Sprintf("%d event(s).", len(out.Body.Events)), nil
}

func (h *MCPHandler) saveMCPDiscordEvent(ctx context.Context, args map[string]any) (any, string, error) {
	input, err := mcpNetworkAction[mcpChannelActionInput](ctx, h, args)
	if err != nil {
		return nil, "", err
	}
	server := DiscordServerInput{AccountID: input.AccountID}
	if input.EventID == "" {
		out, err := h.channelOptions.createDiscordEvent(ctx, &CreateDiscordEventInput{DiscordServerInput: server, Body: input.DiscordEventChange})
		if err != nil {
			return nil, "", err
		}
		return out.Body, "Created the event " + out.Body.URL, nil
	}
	out, err := h.channelOptions.updateDiscordEvent(ctx, &UpdateDiscordEventInput{DiscordEventInput: DiscordEventInput{DiscordServerInput: server, EventID: input.EventID}, Body: input.DiscordEventChange})
	if err != nil {
		return nil, "", err
	}
	return out.Body, "Changed the event " + out.Body.URL, nil
}

func (h *MCPHandler) deleteMCPDiscordEvent(ctx context.Context, args map[string]any) (any, string, error) {
	input, err := mcpNetworkAction[mcpChannelActionInput](ctx, h, args)
	if err != nil {
		return nil, "", err
	}
	if err := mcpRequireConfirmation(input.Confirm, "This deletes the event on Discord for good."); err != nil {
		return nil, "", err
	}
	request := &DiscordEventInput{DiscordServerInput: DiscordServerInput{AccountID: input.AccountID}, EventID: input.EventID}
	if _, err := h.channelOptions.deleteDiscordEvent(ctx, request); err != nil {
		return nil, "", err
	}
	return mcpDeleted{ID: input.EventID, Deleted: true}, "Deleted the event.", nil
}

func (h *MCPHandler) listMCPDiscordRoles(ctx context.Context, args map[string]any) (any, string, error) {
	input, err := mcpNetworkAction[mcpChannelActionInput](ctx, h, args)
	if err != nil {
		return nil, "", err
	}
	out, err := h.channelOptions.listDiscordRoles(ctx, &DiscordServerInput{AccountID: input.AccountID})
	if err != nil {
		return nil, "", err
	}
	return out.Body, fmt.Sprintf("%d role(s).", len(out.Body.Roles)), nil
}

func (h *MCPHandler) setMCPDiscordRole(ctx context.Context, args map[string]any) (any, string, error) {
	input, err := mcpNetworkAction[mcpChannelActionInput](ctx, h, args)
	if err != nil {
		return nil, "", err
	}
	request := &DiscordMemberRoleInput{DiscordServerInput: DiscordServerInput{AccountID: input.AccountID}, UserID: input.UserID, RoleID: input.RoleID}
	if err := h.channelOptions.setDiscordRole(ctx, request, input.Member); err != nil {
		return nil, "", err
	}
	answer := mcpDiscordMemberRole{UserID: input.UserID, RoleID: input.RoleID, Member: input.Member}
	if input.Member {
		return answer, "The member has the role.", nil
	}
	return answer, "The member no longer has the role.", nil
}
