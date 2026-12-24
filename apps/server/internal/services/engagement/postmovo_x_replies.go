package engagement

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/capabilities"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/platform"
	"github.com/openpost/backend/internal/services/postmovoplans"
)

// X bills every reply that is read there, so a plan holds a number of them
// (PostMovo). The ones that come after that stay on X.

const (
	// xSmallestPage is the fewest replies X answers at a time.
	xSmallestPage = 10
	// xPageLives is how long the place in a long list of replies is kept.
	xPageLives = 24 * time.Hour
)

// xRepliesLeft is how many replies the workspace's plan still reads.
func (s *Service) xRepliesLeft(ctx context.Context, workspaceID string) (int64, error) {
	plans := plansOf(s.featureGate)
	if plans == nil {
		return postmovoplans.Unlimited, nil
	}
	return plans.XRepliesLeft(ctx, workspaceID)
}

func xPageSize(left int64) int {
	if left == postmovoplans.Unlimited {
		return xCommentPageSize
	}
	return int(min(max(left, xSmallestPage), xCommentPageSize))
}

func (s *Service) countXReplies(ctx context.Context, tx bun.Tx, workspaceID string, replies int64) error {
	plans := plansOf(s.featureGate)
	if plans == nil {
		return nil
	}
	return plans.CountXReplies(ctx, tx, workspaceID, replies)
}

// afterPause lets go of a place in a long list of replies that is too old for
// X to know. What was not read behind it stays there.
func (cursor xCommentCursor) afterPause(state *models.EngagementSyncState, now time.Time) xCommentCursor {
	if cursor.NextToken == "" || now.Sub(state.LastAttemptedAt) < xPageLives {
		return cursor
	}
	return xCommentCursor{SinceID: maxProviderID(cursor.SinceID, cursor.PendingHighID)}
}

// ListPostComments lists the comments on a post for somebody who asks for them.
// Where a plan counts the replies that are read from X, these are the ones the
// inbox has.
func ListPostComments(ctx context.Context, db bun.IDB, gate FeatureGate, commenter platform.CommentAdapter, token string, account *models.SocialAccount, rendition *models.Rendition) ([]platform.Comment, error) {
	if account.Platform != capabilities.ProviderX || plansOf(gate) == nil {
		return commenter.ListComments(ctx, token, account.AccountID, rendition.ExternalID)
	}
	var items []models.EngagementItem
	err := db.NewSelect().Model(&items).
		Where("rendition_id = ? AND social_account_id = ? AND deleted_at IS NULL", rendition.ID, account.ID).
		OrderExpr("remote_created_at DESC NULLS LAST, remote_id DESC").Limit(xCommentPageSize).Scan(ctx)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	comments := make([]platform.Comment, 0, len(items))
	for _, item := range items {
		comment := platform.Comment{
			ID: item.RemoteID, ParentID: item.ParentRemoteID, ConversationID: item.ConversationRemoteID,
			AuthorID: item.AuthorRemoteID, AuthorName: item.AuthorName, AuthorHandle: item.AuthorHandle, AuthorAvatarURL: item.AuthorAvatarURL,
			Text: item.Body, IsOurs: item.IsOurs, Hidden: item.Hidden, CanReply: item.CanReply, CanHide: item.CanHide, CanDelete: item.CanDelete,
		}
		if !item.RemoteCreatedAt.IsZero() {
			comment.CreatedAt = item.RemoteCreatedAt.UTC().Format(time.RFC3339)
		}
		comments = append(comments, comment)
	}
	return comments, nil
}
