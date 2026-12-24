package handlers

import (
	"context"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/notifications"
)

// PostMovo: what an AI app does on YouTube waits for the user (package
// youtubepolicy). Its answers say so and link to where the user approves it.

const (
	mcpYouTubeInstructions = " YouTube works like the other networks, except that the user approves every video and every comment reply in PostMovo before it goes out. An answer with awaiting_approval names the link: show it to the user."
	mcpYouTubeVideoRule    = " A YouTube video goes out once the user has approved it in PostMovo."
	mcpYouTubeReplyRule    = " A YouTube reply goes out once the user sends it in PostMovo."
)

// inApp ends a sentence with where the user does it in the web app, if the
// server knows its own address.
func (h *MCPHandler) inApp(sentence, path string) string {
	if h.publicURL == "" {
		return sentence + "."
	}
	return sentence + ": " + h.publicURL + path
}

// withVideoApproval completes the answer about a post whose YouTube video
// waits for the user.
func (h *MCPHandler) withVideoApproval(message string, status *mcpPublicationStatus) string {
	if !status.AwaitingApproval {
		return message
	}
	path := notifications.VideoPath(status.WorkspaceID, status.ID)
	if h.publicURL != "" {
		status.ApprovalURL = h.publicURL + path
	}
	return h.inApp(message+". The YouTube video waits until the user approves it in PostMovo", path)
}

// replyWaits is the answer about a YouTube reply that the user sends
// themselves.
func (h *MCPHandler) replyWaits(path string) string {
	return h.inApp("The YouTube reply waits under its comment until the user sends it in PostMovo", path)
}

// inboxReplyWaits adds the same to an Inbox result when it is about a reply
// that waits.
func (h *MCPHandler) inboxReplyWaits(ctx context.Context, itemID string, result any) []mcpContent {
	action, ok := result.(EngagementActionOutputBody)
	if !ok || !action.AwaitingApproval {
		return nil
	}
	return []mcpContent{{Type: "text", Text: h.replyWaits(h.commentPath(ctx, itemID))}}
}

// commentPath opens a comment named by its ID. Without its post the link opens
// Community itself.
func (h *MCPHandler) commentPath(ctx context.Context, itemID string) string {
	var comment models.EngagementItem
	if err := h.db.NewSelect().Model(&comment).Column("id", "rendition_id").Where("id = ?", itemID).Scan(ctx); err != nil {
		return "/community"
	}
	path, err := notifications.CommentPath(ctx, h.db, comment)
	if err != nil {
		return "/community"
	}
	return path
}

// mcpCommentResult answers a comment action on a post. Without a job, the
// reply waits for the user.
func (h *MCPHandler) mcpCommentResult(message, jobID string, rendition *models.Rendition) map[string]any {
	result := map[string]any{"message": message, "job_id": jobID}
	if jobID == "" {
		message = h.replyWaits(notifications.CommentsPath(*rendition))
		result["message"], result["awaiting_approval"] = message, true
	}
	return map[string]any{"content": []mcpContent{{Type: "text", Text: message}}, "structuredContent": result}
}
