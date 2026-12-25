package handlers

import (
	"context"

	"github.com/danielgtaylor/huma/v2"

	publicationservice "github.com/openpost/backend/internal/services/publications"
)

const (
	mcpToolCreateConnectLink = "create_connect_link"
	mcpToolGetConnectLink    = "get_connect_link"
	// mcpChannelsPage is where a person lands after connecting from a link an
	// AI app gave them.
	mcpChannelsPage = "/settings?tab=channels"
)

// SetConnectLinks gives the tools the REST connect link handler. Without it
// the connect tools report that connecting is unavailable.
func (h *MCPHandler) SetConnectLinks(handler *ConnectLinksHandler) { h.connectLinks = handler }

func mcpConnectLinkTools() []mcpPostMovoTool {
	return []mcpPostMovoTool{
		{
			name: mcpToolCreateConnectLink, title: "Create connect link", mode: mcpOperationExecute,
			description: "Create a page where a person connects a new channel, or reconnects one that list_accounts marks needs_reconnect. Returns the link's id and url once; give the url to the person and never open it yourself. It works for 30 minutes and covers the networks platforms accepts; every other network is connected in the app, at the link get_dashboard_link gives for kind account.",
			status:      mcpToolStatus{Invoking: "Creating connect link", Invoked: "Connect link ready"},
			properties: map[string]any{
				"platforms":  map[string]any{"type": "array", "items": map[string]any{"type": "string", "enum": connectLinkPlatforms}, "description": "Networks the page offers. Leave out to offer every network that is open."},
				"return_url": mcpTextProperty("https page the person returns to. Defaults to the channels page in PostMovo."),
			},
			output: mcpAuthoringSchema[ConnectLink],
			run:    (*MCPHandler).createMCPConnectLink,
		},
		{
			name: mcpToolGetConnectLink, title: "Get connect link", mode: mcpOperationQuery,
			description: "Check whether the person has finished connecting from a link made by create_connect_link. Returns its status and, when connected, the new account_ids. Ask again only after the person says they are done.",
			status:      mcpToolStatus{Invoking: "Checking connect link", Invoked: "Connect link checked"},
			properties:  map[string]any{"connect_link_id": mcpTextProperty("ID returned by create_connect_link.")},
			required:    []string{"connect_link_id"},
			output:      mcpAuthoringSchema[ConnectLink],
			run:         (*MCPHandler).getMCPConnectLink,
		},
	}
}

func (h *MCPHandler) createMCPConnectLink(ctx context.Context, args map[string]any) (any, string, error) {
	input, err := mcpToolInput[struct {
		WorkspaceID string   `json:"workspace_id"`
		Platforms   []string `json:"platforms"`
		ReturnURL   string   `json:"return_url"`
	}](args)
	if err != nil {
		return nil, "", err
	}
	if h.connectLinks == nil {
		return nil, "", errMCPConnectingUnavailable()
	}
	request := &CreateConnectLinkInput{}
	request.Body.WorkspaceID, request.Body.Platforms, request.Body.ReturnURL = input.WorkspaceID, input.Platforms, input.ReturnURL
	if request.Body.ReturnURL == "" {
		request.Body.ReturnURL = h.publicURL + mcpChannelsPage
	}
	out, err := h.connectLinks.create(ctx, request)
	if err != nil {
		return nil, "", err
	}
	return out.Body, "Give the person this link, it works for 30 minutes: " + out.Body.URL, nil
}

func (h *MCPHandler) getMCPConnectLink(ctx context.Context, args map[string]any) (any, string, error) {
	input, err := mcpToolInput[struct {
		WorkspaceID string `json:"workspace_id"`
		ID          string `json:"connect_link_id"`
	}](args)
	if err != nil {
		return nil, "", err
	}
	if h.connectLinks == nil {
		return nil, "", errMCPConnectingUnavailable()
	}
	out, err := h.connectLinks.get(ctx, &GetConnectLinkInput{ID: input.ID, WorkspaceID: input.WorkspaceID})
	if err != nil {
		return nil, "", err
	}
	return out.Body, "Connect link status: " + out.Body.Status, nil
}

func errMCPConnectingUnavailable() error {
	return huma.Error503ServiceUnavailable("Connecting from a link is unavailable.")
}

func mcpNetworkDeletionTool() mcpPostMovoTool {
	return mcpPostMovoTool{
		name: mcpToolDeleteFromNetwork, title: "Delete post from network", mode: mcpOperationExecute, openWorld: true,
		description: "Delete a published post from one network. The post stays in PostMovo, marked deleted. Returns the deletion's state; read it later with get_post and detail full. Not every network allows it, the answer says so. A person deletes YouTube videos in PostMovo. Needs confirm=true. delete_post removes a post from PostMovo only.",
		status:      mcpToolStatus{Invoking: "Deleting from the network", Invoked: "Deletion requested"},
		properties: map[string]any{
			"post_id":    mcpTextProperty("Post ID returned by list_posts."),
			"account_id": mcpTextProperty("Channel the post was published to, by its ID from list_accounts."),
			"confirm":    mcpConfirmSchema("Must be true: a deleted post cannot be brought back on the network."),
		},
		required: []string{"post_id", "account_id"},
		output:   mcpAuthoringSchema[publicationservice.NetworkDeletionResponse],
		run:      (*MCPHandler).deleteMCPPostFromNetwork,
	}
}

func (h *MCPHandler) deleteMCPPostFromNetwork(ctx context.Context, args map[string]any) (any, string, error) {
	input, err := mcpToolInput[struct {
		WorkspaceID string `json:"workspace_id"`
		PostID      string `json:"post_id"`
		AccountID   string `json:"account_id"`
		Confirm     bool   `json:"confirm"`
	}](args)
	if err != nil {
		return nil, "", err
	}
	if err := mcpRequireConfirmation(input.Confirm, "This deletes the post on the network for good."); err != nil {
		return nil, "", err
	}
	out, err := h.publicationHandler().deleteFromNetwork(ctx, &NetworkDeletionInput{PathID: input.PostID, AccountID: input.AccountID})
	if err != nil {
		return nil, "", err
	}
	return out.Body, "Deletion: " + out.Body.State, nil
}
