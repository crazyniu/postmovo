package handlers

import (
	"context"
	"fmt"
	"strings"
)

// add_post_to_queue is Buffer's "Add to Queue" for AI clients: one call
// schedules every destination of a draft at its channel's next free slot.
const mcpToolAddToQueue = "add_post_to_queue"

func mcpAddToQueueTool() mcpOperationDefinition {
	return mcpOperationDescriptor(map[string]any{
		"name":  mcpToolAddToQueue,
		"title": "Add post to queue",
		"description": "Schedule a draft in its channels' queues: each destination gets its channel's next free posting slot. " +
			"Use this when the user wants to queue a post rather than pick an exact time. Returns the scheduled post and its publishing job ID." + mcpYouTubeVideoRule,
		"inputSchema": map[string]any{
			"type": "object",
			"properties": map[string]any{
				"post_id": map[string]any{"type": "string", "description": "Draft post ID returned by create_post or list_posts."},
				"expected_revision": map[string]any{
					"type":        "integer",
					"minimum":     1,
					"description": "Revision returned by get_post or the last change to the draft.",
				},
				"detail": mcpDetailSchema(),
			},
			"required":             []string{"post_id", "expected_revision"},
			"additionalProperties": false,
		},
	}, mcpOperationExecute, false, true)
}

func (h *MCPHandler) addPostToQueue(ctx context.Context, userID string, args map[string]any) (any, *mcpError) {
	var input struct {
		PublicationID    string `json:"post_id"`
		ExpectedRevision int    `json:"expected_revision"`
		Detail           string `json:"detail"`
	}
	if err := decodeMCPArguments(args, &input); err != nil || strings.TrimSpace(input.PublicationID) == "" || input.ExpectedRevision < 1 {
		return nil, &mcpError{Code: -32602, Message: "invalid add_post_to_queue arguments: post_id and expected_revision are required"}
	}
	_, destinations, jobID, err := h.publicationHandler().queuePublication(ctx, userID, input.PublicationID, input.ExpectedRevision)
	if err != nil {
		return nil, publicationMutationMCPError(err, "failed to add the post to the queue")
	}
	times := make([]string, 0, len(destinations))
	for _, destination := range destinations {
		times = append(times, destination.ScheduledAt)
	}
	message := fmt.Sprintf("Post queued: %s at %s", input.PublicationID, strings.Join(times, ", "))
	return h.mcpPostResult(ctx, userID, input.PublicationID, message, jobID, args)
}
