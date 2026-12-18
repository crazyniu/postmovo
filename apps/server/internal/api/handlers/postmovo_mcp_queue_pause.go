package handlers

import (
	"context"
	"fmt"
	"strings"
)

// Buffer's "Pause queue" for AI clients.
const (
	mcpToolPauseQueue  = "pause_channel_queue"
	mcpToolResumeQueue = "resume_channel_queue"
)

func mcpQueuePauseTool(name, title, description string) mcpOperationDefinition {
	return mcpOperationDescriptor(map[string]any{
		"name":        name,
		"title":       title,
		"description": description,
		"inputSchema": map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account_id": map[string]any{"type": "string", "description": "Channel (social account) ID returned by list_accounts."},
			},
			"required":             []string{"account_id"},
			"additionalProperties": false,
		},
	}, mcpOperationExecute, false, false)
}

func mcpPauseQueueTool() mcpOperationDefinition {
	return mcpQueuePauseTool(mcpToolPauseQueue, "Pause channel queue",
		"Hold a channel's scheduled posts until its queue resumes; publish_post_now still publishes. Returns the channel's queue state.")
}

func mcpResumeQueueTool() mcpOperationDefinition {
	return mcpQueuePauseTool(mcpToolResumeQueue, "Resume channel queue",
		"Resume a paused channel's queue. Posts whose time passed while it was paused move to the channel's next free posting times in their original order; later posts keep their times. Returns the queue state and how many posts moved.")
}

func (h *MCPHandler) callQueuePauseTool(ctx context.Context, userID, toolName string, args map[string]any) (any, *mcpError) {
	var input struct {
		AccountID string `json:"account_id"`
	}
	if err := decodeMCPArguments(args, &input); err != nil || strings.TrimSpace(input.AccountID) == "" {
		return nil, &mcpError{Code: -32602, Message: fmt.Sprintf("invalid %s arguments: account_id is required", toolName)}
	}
	handler := h.publicationHandler()
	var (
		state ChannelQueueState
		err   error
	)
	if toolName == mcpToolPauseQueue {
		state, err = handler.pauseQueue(ctx, userID, input.AccountID)
	} else {
		state, err = handler.resumeQueue(ctx, userID, input.AccountID)
	}
	if err != nil {
		return nil, publicationMutationMCPError(err, "failed to change the queue")
	}
	message := "Queue paused."
	if !state.Paused {
		message = fmt.Sprintf("Queue resumed; %d post(s) moved to new posting times.", state.Moved)
		if state.NotMoved > 0 {
			message += fmt.Sprintf(" %d overdue post(s) could not be moved; reschedule them.", state.NotMoved)
		}
	}
	return map[string]any{
		"content":           []mcpContent{{Type: "text", Text: message}},
		"structuredContent": state,
	}, nil
}
