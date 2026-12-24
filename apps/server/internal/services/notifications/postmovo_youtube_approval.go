package notifications

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/disabledaccounts"
	"github.com/openpost/backend/internal/youtubepolicy"
)

// PostMovo: what a program prepares for YouTube waits for a person (package
// youtubepolicy). These notices are how they learn of it. They belong to the
// topic of posts that need someone's OK.

const (
	reviewStateYouTubeVideo = "youtube_video"
	reviewStateYouTubeReply = "youtube_reply"
)

// AskToApproveVideo tells the post's author that a video planned for them
// waits for their approval, and once more when its time has come. receipt is
// the version that waits.
func (s *Service) AskToApproveVideo(ctx context.Context, db bun.IDB, post *models.Publication, receipt models.PublicationAuthorization, due bool) error {
	event := strings.Join([]string{post.ID, receipt.SocialAccountID, receipt.ContentHash, receipt.MediaHash, receipt.SettingsHash}, ":")
	if due {
		event += ":due:" + pushClock(receipt.ScheduledAt).Format(time.RFC3339)
	}
	return s.askForYouTube(ctx, db, post.WorkspaceID, post.CreatedByID, event, map[string]any{
		"publication_id": post.ID, "account_id": receipt.SocialAccountID,
		"state": reviewStateYouTubeVideo, "due": due,
	})
}

// AskToSendReply tells the person that a reply written for them waits under
// its comment.
func (s *Service) AskToSendReply(ctx context.Context, db bun.IDB, userID string, comment models.EngagementItem, version string) error {
	path, err := CommentPath(ctx, db, comment)
	if err != nil {
		return err
	}
	return s.askForYouTube(ctx, db, comment.WorkspaceID, userID, comment.ID+":"+version, map[string]any{
		"engagement_id": comment.ID, "account_id": comment.SocialAccountID, "state": reviewStateYouTubeReply,
		"path": path,
	})
}

// VideoPath is where the web app shows a video that waits, with its button.
func VideoPath(workspaceID, publicationID string) string {
	return "/publications?tab=approvals&open=" + url.QueryEscape(publicationID) + "&workspace_id=" + url.QueryEscape(workspaceID)
}

// CommentPath is where Community shows a comment: the post it is on, opened.
func CommentPath(ctx context.Context, db bun.IDB, comment models.EngagementItem) (string, error) {
	if comment.RenditionID == "" {
		return "/community?post=" + url.QueryEscape("item:"+comment.ID), nil
	}
	var post models.Rendition
	if err := db.NewSelect().Model(&post).Column("id", "publication_id").
		Where("id = ?", comment.RenditionID).Scan(ctx); err != nil {
		return "", fmt.Errorf("load the post of a comment: %w", err)
	}
	return CommentsPath(post), nil
}

// CommentsPath is where Community shows the comments on a post.
func CommentsPath(post models.Rendition) string {
	return "/community?post=" + url.QueryEscape(post.ID) + "&publication=" + url.QueryEscape(post.PublicationID)
}

func (s *Service) askForYouTube(ctx context.Context, db bun.IDB, workspaceID, userID, event string, payload map[string]any) error {
	if strings.TrimSpace(userID) == "" {
		return nil
	}
	disabled, err := disabledaccounts.Workspace(ctx, db, workspaceID)
	if err != nil || disabled {
		return err
	}
	payload["provider"] = youtubepolicy.Platform
	outcome, err := newOutcome(semanticOutcome{
		recipientID: userID, workspaceID: workspaceID, topic: TypePostReview,
		eventID: "youtube:" + event, payload: payload,
	})
	if err != nil {
		return err
	}
	return s.RecordWithDB(ctx, db, outcome)
}

// materializeYouTubeApproval writes the notice, or reports that the review
// notice is about something else.
func materializeYouTubeApproval(value semanticOutcome) (createInput, bool) {
	input := baseOutcomeInput(value)
	label := "Look at the video"
	switch value.payload["state"] {
	case reviewStateYouTubeVideo:
		post, _ := value.payload["publication_id"].(string)
		input.Title = "A YouTube video needs your OK"
		input.Body = "Look at it and approve it. It then goes out at its time."
		if due, _ := value.payload["due"].(bool); due {
			input.Title = "A YouTube video is waiting for your OK"
			input.Body = "Its time has come. Approve it, and it goes out right away."
		}
		input.Href = VideoPath(value.workspaceID, post)
	case reviewStateYouTubeReply:
		label = "Look at the reply"
		input.Title = "A YouTube reply needs your OK"
		input.Body = "It waits under the comment in Community until you send it."
		input.Href, _ = value.payload["path"].(string)
	default:
		return createInput{}, false
	}
	input.Actions = []models.NotificationAction{{Label: label, Href: input.Href, Kind: "primary"}}
	return input, true
}
