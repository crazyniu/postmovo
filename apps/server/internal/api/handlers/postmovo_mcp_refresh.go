package handlers

import (
	"context"
	"fmt"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/openpost/backend/internal/models"
	analyticsservice "github.com/openpost/backend/internal/services/analytics"
)

const (
	mcpToolRefreshAnalytics = "refresh_analytics"
	mcpToolReplyAnalytics   = "get_reply_analytics"
	mcpToolRestoreMedia     = "restore_media"
)

type mcpAnalyticsRefresh struct {
	Queued int `json:"queued" doc:"Collections started; 0 when the numbers are fresh or no channel reports any"`
}

type mcpMediaRestored struct {
	MediaID  string `json:"media_id"`
	Restored bool   `json:"restored"`
}

func mcpRefreshTools() []mcpPostMovoTool {
	return []mcpPostMovoTool{
		{
			name: mcpToolRefreshAnalytics, title: "Refresh analytics", mode: mcpOperationExecute, openWorld: true,
			description: "Ask the networks for new numbers now, for the whole workspace or one post. PostMovo also collects them by itself, so use it only when the person wants the latest. Returns how many collections started; read the numbers a few minutes later with get_analytics or get_post_metrics.",
			status:      mcpToolStatus{Invoking: "Asking for new numbers", Invoked: "Refresh started"},
			properties:  map[string]any{"post_id": mcpTextProperty("Only this post, by its ID from list_posts.")},
			output:      mcpAuthoringSchema[mcpAnalyticsRefresh],
			run:         (*MCPHandler).refreshMCPAnalytics,
		},
		{
			name: mcpToolReplyAnalytics, title: "Get reply analytics", mode: mcpOperationQuery,
			description: "Read how a workspace answers its comments in a period: how many came in, how many were answered and how long answers took, in total, by day and by network. Reads stored comments and calls no network. Use list_inbox for the comments themselves.",
			status:      mcpToolStatus{Invoking: "Loading reply analytics", Invoked: "Reply analytics loaded"},
			properties: map[string]any{
				"days":        map[string]any{"type": "integer", "enum": []int{0, 7, 30, 90, 365}, "description": "Period up to today; 0 is all time. Defaults to 30. Leave out when from and to are given."},
				"from":        mcpTextProperty("First day, YYYY-MM-DD in the workspace time zone. Needs to."),
				"to":          mcpTextProperty("Last day, YYYY-MM-DD in the workspace time zone. Needs from."),
				"account_ids": mcpIDListProperty(100, "Only these channels, by the IDs from list_accounts."),
			},
			output: mcpAuthoringSchema[analyticsservice.InboxAnalytics],
			run:    (*MCPHandler).readMCPReplyAnalytics,
		},
		{
			name: mcpToolRestoreMedia, title: "Restore media", mode: mcpOperationExecute,
			description: "Bring back a file that delete_media moved to the trash, before the trash is emptied. Returns whether it is back in the library.",
			status:      mcpToolStatus{Invoking: "Restoring media", Invoked: "Media restored"},
			properties:  map[string]any{"media_id": mcpTextProperty("ID of the deleted media.")},
			required:    []string{"media_id"},
			output:      mcpAuthoringSchema[mcpMediaRestored],
			run:         (*MCPHandler).restoreMCPMedia,
		},
	}
}

func (h *MCPHandler) refreshMCPAnalytics(ctx context.Context, args map[string]any) (any, string, error) {
	input, err := mcpToolInput[struct {
		WorkspaceID string `json:"workspace_id"`
		PostID      string `json:"post_id"`
	}](args)
	if err != nil {
		return nil, "", err
	}
	if h.analytics == nil {
		return nil, "", errMCPAnalyticsUnavailable()
	}
	if input.PostID != "" {
		if err := h.requireMCPPost(ctx, input.WorkspaceID, input.PostID); err != nil {
			return nil, "", err
		}
	}
	request := &RefreshAnalyticsInput{}
	request.Body.WorkspaceID, request.Body.PublicationID = input.WorkspaceID, input.PostID
	out, err := h.analytics.refresh(ctx, request)
	if err != nil {
		return nil, "", err
	}
	return mcpAnalyticsRefresh{Queued: out.Body.Queued}, fmt.Sprintf("%d collection(s) started.", out.Body.Queued), nil
}

func (h *MCPHandler) readMCPReplyAnalytics(ctx context.Context, args map[string]any) (any, string, error) {
	input, err := mcpToolInput[struct {
		WorkspaceID string   `json:"workspace_id"`
		Days        *int     `json:"days"`
		From        string   `json:"from"`
		To          string   `json:"to"`
		AccountIDs  []string `json:"account_ids"`
	}](args)
	if err != nil {
		return nil, "", err
	}
	if h.analytics == nil {
		return nil, "", errMCPAnalyticsUnavailable()
	}
	days := 30
	if input.Days != nil {
		days = *input.Days
	}
	out, err := h.analytics.getInboxAnalytics(ctx, &GetInboxAnalyticsInput{
		WorkspaceID: input.WorkspaceID, Days: days, From: input.From, To: input.To, AccountIDs: strings.Join(input.AccountIDs, ","),
	})
	if err != nil {
		return nil, "", err
	}
	return out.Body, "Reply analytics loaded.", nil
}

func (h *MCPHandler) restoreMCPMedia(ctx context.Context, args map[string]any) (any, string, error) {
	input, err := mcpToolInput[struct {
		WorkspaceID string `json:"workspace_id"`
		MediaID     string `json:"media_id"`
	}](args)
	if err != nil {
		return nil, "", err
	}
	if h.mediaHandler == nil {
		return nil, "", errMCPUploadsUnavailable()
	}
	found, err := h.db.NewSelect().Model((*models.MediaAttachment)(nil)).
		Where("id = ? AND workspace_id = ?", input.MediaID, input.WorkspaceID).Exists(ctx)
	if err != nil {
		return nil, "", huma.Error500InternalServerError("failed to load the media")
	}
	if !found {
		return nil, "", huma.Error404NotFound("This workspace has no such media, or it is deleted for good.")
	}
	if _, err := h.mediaHandler.restoreMedia(ctx, &RestoreMediaInput{PathID: input.MediaID}); err != nil {
		return nil, "", err
	}
	return mcpMediaRestored{MediaID: input.MediaID, Restored: true}, "Media restored.", nil
}

func errMCPAnalyticsUnavailable() error {
	return huma.Error503ServiceUnavailable("Analytics are unavailable.")
}
