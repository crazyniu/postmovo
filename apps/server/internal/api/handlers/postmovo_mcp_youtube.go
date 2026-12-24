package handlers

import (
	"context"
	"net/url"
	"strings"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/publicationauth"
	"github.com/openpost/backend/internal/youtubepolicy"
)

// PostMovo: AI apps prepare YouTube drafts and the person approves every
// upload in PostMovo. Package youtubepolicy explains the rule.

const (
	mcpYouTubeInstructions = " You can prepare YouTube drafts, but only the user can schedule or publish them, in PostMovo. YouTube comments, numbers and channel details are not available here."
	mcpYouTubeSendRule     = " Refused for a post that goes to YouTube: the user approves every YouTube upload in PostMovo."
	mcpYouTubeDraftRule    = " Make YouTube a post of its own: it stays a draft until the user schedules or publishes it in PostMovo."
)

// refuseYouTubePost gives a dry run the answer the real call would get.
func (h *MCPHandler) refuseYouTubePost(ctx context.Context, publicationID string) *mcpError {
	var renditions []models.Rendition
	if err := h.db.NewSelect().Model(&renditions).Column("platform", "status", "delivery_mode").
		Where("publication_id = ?", publicationID).Scan(ctx); err != nil {
		return &mcpError{Code: -32603, Message: "failed to validate post"}
	}
	if publicationauth.YouTubeNeedsPerson(renditions) {
		return publicationMutationMCPError(knownPublicationApplicationError(youtubepolicy.ErrPersonRequired), "failed to validate post")
	}
	return nil
}

// linkYouTubePost tells the AI app where the user approves the upload.
func (h *MCPHandler) linkYouTubePost(toolErr *mcpError, args map[string]any) *mcpError {
	origin := strings.TrimRight(strings.TrimSpace(h.publicURL), "/")
	postID, _ := args["post_id"].(string)
	if origin == "" || strings.TrimSpace(postID) == "" || !strings.Contains(toolErr.Message, youtubepolicy.ErrPersonRequired.Error()) {
		return toolErr
	}
	linked := *toolErr
	linked.Message += ". The post is here: " + origin + "/publications/" + url.PathEscape(strings.TrimSpace(postID))
	return &linked
}
