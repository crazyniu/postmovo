package workspacewebhooks

import (
	"context"
	"encoding/json"
	"strconv"
	"time"

	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/youtubepolicy"
)

// EnqueuePostPartial queues a post.partial event: a post finished with some
// channels published and the rest failed, with none still waiting. cohort separates publishing attempts
// of one post, so a retry that ends partial again sends a new event. It runs
// in the writer's transaction and does nothing unless the outcome is mixed.
func EnqueuePostPartial(ctx context.Context, db bun.IDB, publication *models.Publication, renditions []models.Rendition, cohort string, at time.Time) error {
	if publication.WorkspaceID == "" {
		return nil
	}
	published := []map[string]any{}
	failed := []map[string]any{}
	for _, rendition := range renditions {
		switch rendition.Status {
		case models.RenditionStatusPublished:
			published = append(published, map[string]any{
				"variant_id": rendition.ID, "account_id": rendition.SocialAccountID, "url": postURL(rendition),
			})
		case models.RenditionStatusFailed:
			failed = append(failed, map[string]any{
				"variant_id": rendition.ID, "account_id": rendition.SocialAccountID, "message": failureMessage(rendition),
			})
		default:
			return nil
		}
	}
	if len(published) == 0 || len(failed) == 0 {
		return nil
	}
	eventID := "post-partial:" + publication.ID + ":" + cohort
	payload, err := json.Marshal(map[string]any{
		"id": eventID, "type": "post.partial", "created_at": at.UTC().Format(time.RFC3339Nano),
		"workspace_id": publication.WorkspaceID, "post_id": publication.ID, "status": "partial",
		"data": map[string]any{"published": published, "failed": failed},
	})
	if err != nil {
		return err
	}
	return enqueueToSubscribers(ctx, db, publication.WorkspaceID, eventID, "post.partial", string(payload), at)
}

// EnqueueAccountConnected queues an account.connected event: a channel was
// connected, or reconnected after it stopped working. It runs in the writer's
// transaction.
func EnqueueAccountConnected(ctx context.Context, db bun.IDB, account *models.SocialAccount, reconnected bool, at time.Time) error {
	if account.WorkspaceID == "" {
		return nil
	}
	eventID := "account-connected:" + account.ID + ":" + strconv.FormatInt(at.UnixNano(), 10)
	payload, err := json.Marshal(map[string]any{
		"id": eventID, "type": "account.connected", "created_at": at.UTC().Format(time.RFC3339Nano),
		"workspace_id": account.WorkspaceID, "data": map[string]any{
			"account_id": account.ID, "platform": account.Platform, "username": channelName(*account),
			"reconnected": reconnected,
		},
	})
	if err != nil {
		return err
	}
	return enqueueToSubscribers(ctx, db, account.WorkspaceID, eventID, "account.connected", string(payload), at)
}

// EnqueueCommentReceived queues a comment.received event for a comment
// collected for the first time. It runs in the writer's transaction.
func EnqueueCommentReceived(ctx context.Context, db bun.IDB, publicationID string, item models.EngagementItem, at time.Time) error {
	if item.WorkspaceID == "" || item.IsOurs || youtubepolicy.IsYouTube(item.Platform) {
		return nil
	}
	eventID := "comment-received:" + item.ID
	payload, err := json.Marshal(map[string]any{
		"id": eventID, "type": "comment.received", "created_at": at.UTC().Format(time.RFC3339Nano),
		"workspace_id": item.WorkspaceID, "post_id": publicationID, "variant_id": item.RenditionID,
		"data": map[string]any{
			"comment_id": item.ID, "account_id": item.SocialAccountID, "platform": item.Platform,
			"remote_id": item.RemoteID, "parent_remote_id": item.ParentRemoteID,
			"author_name": item.AuthorName, "author_handle": item.AuthorHandle, "text": item.Body,
		},
	})
	if err != nil {
		return err
	}
	return enqueueToSubscribers(ctx, db, item.WorkspaceID, eventID, "comment.received", string(payload), at)
}

// anotherTryFollows reports whether PostMovo publishes a failed post again by
// itself. Subscribers hear of the failure once no try follows it.
func anotherTryFollows(data json.RawMessage) bool {
	var failure struct {
		Retryable bool `json:"retryable"`
	}
	return json.Unmarshal(data, &failure) == nil && failure.Retryable
}

// Webhooks go to other programs, which get nothing that comes from YouTube
// (see internal/youtubepolicy).

// postURL is where the post went out, but not on YouTube.
func postURL(rendition models.Rendition) string {
	if youtubepolicy.IsYouTube(rendition.Platform) {
		return ""
	}
	return rendition.ExternalURL
}

// failureMessage is the network's answer, but not YouTube's.
func failureMessage(rendition models.Rendition) string {
	if youtubepolicy.IsYouTube(rendition.Platform) {
		return youtubepolicy.Failure(rendition.ErrorMessage)
	}
	return rendition.ErrorMessage
}

// channelName is the channel's own name, or only "YouTube".
func channelName(account models.SocialAccount) string {
	if youtubepolicy.IsYouTube(account.Platform) {
		return youtubepolicy.Label
	}
	return account.AccountUsername
}
