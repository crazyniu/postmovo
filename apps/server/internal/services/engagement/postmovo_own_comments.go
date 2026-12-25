package engagement

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/inboxactivity"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/platform"
	"github.com/openpost/backend/internal/textutil"
)

// PostMovo: what we write under a post is kept beside the comments of others,
// marked is_ours and always read. The inbox counts and lists only what others
// wrote; an open post shows both, so that our own answers can be deleted.

// writesText reports whether an action puts a new text on the network.
func writesText(action string) bool { return action == "reply" || action == "comment" }

// storeOwnComment keeps a comment of ours that a network listed.
func (s *Service) storeOwnComment(ctx context.Context, tx bun.Tx, rendition models.Rendition, account models.SocialAccount, comment platform.Comment, now time.Time) error {
	existing, err := findEngagementIdentity(ctx, tx, account, comment.ID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	// A list that was read before we deleted it does not bring it back.
	if comment.Deleted || !existing.DeletedAt.IsZero() {
		return nil
	}
	if err := markAnsweredByOwn(ctx, tx, account, comment, now); err != nil {
		return err
	}
	if existing.ID != "" && existing.RemoteID != comment.ID {
		// Some networks name a new comment shorter than they list it, and the
		// answers to it use the listed name.
		if _, err := tx.NewUpdate().Model((*models.EngagementItem)(nil)).Set("remote_id = ?", comment.ID).
			Where("id = ?", existing.ID).Exec(ctx); err != nil {
			return err
		}
		existing.RemoteID = comment.ID
	}
	item := engagementItemFromComment(rendition, account, existing, comment, now)
	item.IsOurs, item.CanHide = true, false
	item.ReadAt = firstNonZeroTime(existing.ReadAt, item.RemoteCreatedAt, now)
	return s.saveEngagementItem(ctx, tx, item)
}

// markAnsweredByOwn takes a comment that we answered off the waiting list.
func markAnsweredByOwn(ctx context.Context, tx bun.Tx, account models.SocialAccount, comment platform.Comment, now time.Time) error {
	if comment.ParentID == "" {
		return nil
	}
	repliedAt := platform.ProviderTime(comment.CreatedAt)
	if repliedAt.IsZero() || repliedAt.After(now) {
		repliedAt = now
	}
	// Every collection returns the same answer again, so only the first
	// sighting dates it and takes the comment off the waiting list.
	_, err := tx.NewUpdate().Model((*models.EngagementItem)(nil)).
		Set("replied_at = COALESCE(replied_at, ?)", repliedAt).
		Set("read_at = CASE WHEN replied_at IS NULL THEN COALESCE(read_at, ?) ELSE read_at END", repliedAt).
		Set("reply_body = CASE WHEN reply_body = '' THEN ? ELSE reply_body END", boundedText(comment.Text, 10000)).
		Set("prepared_reply = CASE WHEN replied_at IS NULL THEN '' ELSE prepared_reply END").
		Where("social_account_id = ? AND remote_id = ?", account.ID, comment.ParentID).
		Where("(replied_at IS NULL OR reply_body = '')").Exec(ctx)
	return err
}

// markAlreadyAnswered takes a new comment off the waiting list when our answer to
// it was stored first: X lists the newest replies first, and only once.
func markAlreadyAnswered(ctx context.Context, tx bun.Tx, account models.SocialAccount, item models.EngagementItem, now time.Time) error {
	var answer models.EngagementItem
	err := tx.NewSelect().Model(&answer).Column("body", "remote_created_at", "created_at").
		Where("rendition_id = ? AND social_account_id = ? AND parent_remote_id = ?", item.RenditionID, account.ID, item.RemoteID).
		Where("is_ours AND deleted_at IS NULL").
		OrderExpr("COALESCE(remote_created_at, created_at) ASC, id ASC").Limit(1).Scan(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	return markAnsweredByOwn(ctx, tx, account, platform.Comment{
		ParentID: item.RemoteID, Text: answer.Body,
		CreatedAt: firstNonZeroTime(answer.RemoteCreatedAt, answer.CreatedAt).Format(time.RFC3339Nano),
	}, now)
}

// keepSentComment stores what the network just accepted, so that it is there
// before the next collection.
func (s *Service) keepSentComment(ctx context.Context, tx bun.Tx, account models.SocialAccount, item models.EngagementItem, input engagementActionJob, externalID string) error {
	externalID = strings.TrimSpace(externalID)
	if item.RenditionID == "" || externalID == "" || externalID == item.RemoteID {
		return nil
	}
	// A collection that ran meanwhile may have stored it already.
	if _, err := findEngagementIdentity(ctx, tx, account, externalID); !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	now, parentID := s.now(), ""
	if input.Action == "reply" {
		parentID = item.RemoteID
	}
	support := s.adapter(account)
	_, err := tx.NewInsert().Model(&models.EngagementItem{
		ID: uuid.NewString(), WorkspaceID: item.WorkspaceID, RenditionID: item.RenditionID, Kind: "comment", SubjectJSON: "{}",
		SocialAccountID: account.ID, Platform: account.Platform,
		RemoteID: boundedText(externalID, 512), NativeRemoteID: inboxactivity.NativeIdentity(account.Platform, externalID),
		ParentRemoteID: parentID, ConversationRemoteID: item.ConversationRemoteID,
		AuthorRemoteID: boundedText(account.AccountID, 512), AuthorAvatarURL: safeExternalURL(account.AccountAvatarURL),
		AuthorName:   boundedText(textutil.FirstNonEmpty(account.DisplayName, account.AccountUsername), 200),
		AuthorHandle: boundedText(account.AccountUsername, 200),
		Body:         boundedText(input.Message, 10000), AttachmentsJSON: "[]", IsOurs: true,
		CanDelete: support != nil && support.EngagementSupport().CanDelete,
		ReadAt:    now, RemoteCreatedAt: now, LastSeenAt: now, CreatedAt: now, UpdatedAt: now,
	}).Exec(ctx)
	return err
}

// forgetDeletedAnswer keeps a comment from showing an answer that is gone.
func forgetDeletedAnswer(ctx context.Context, tx bun.Tx, item *models.EngagementItem) error {
	if !item.IsOurs || item.ParentRemoteID == "" {
		return nil
	}
	left := tx.NewSelect().Model((*models.EngagementItem)(nil)).ModelTableExpr("engagement_items AS own").
		Where("own.social_account_id = ? AND own.parent_remote_id = ? AND own.is_ours AND own.deleted_at IS NULL AND own.id <> ?", item.SocialAccountID, item.ParentRemoteID, item.ID).
		OrderExpr("own.created_at DESC").Limit(1)
	_, err := tx.NewUpdate().Model((*models.EngagementItem)(nil)).
		Set("reply_body = COALESCE((?), '')", left.Clone().ColumnExpr("own.body")).
		Set("replied_at = (?)", left.Clone().ColumnExpr("COALESCE(own.remote_created_at, own.created_at)")).
		Where("social_account_id = ? AND remote_id = ?", item.SocialAccountID, item.ParentRemoteID).Exec(ctx)
	return err
}

// commentOnPost writes a new comment on the post an item belongs to.
func (s *Service) commentOnPost(ctx context.Context, commenter platform.CommentAdapter, token string, account models.SocialAccount, item *models.EngagementItem, message string) (platform.PublishResult, error) {
	var postID string
	if err := s.db.NewSelect().Model((*models.Rendition)(nil)).Column("external_id").Where("id = ?", item.RenditionID).Scan(ctx, &postID); err != nil {
		return platform.PublishResult{}, fmt.Errorf("load the post of a comment: %w", err)
	}
	externalID, err := platform.CommentOnPost(ctx, commenter, token, account.AccountID, postID, message)
	if err != nil {
		return platform.PublishResult{}, err
	}
	return platform.AcceptedPublishResult(externalID), nil
}

func validateNewComment(item models.EngagementItem, message string) (string, error) {
	if !canCommentOnPost(item) {
		return "", fmt.Errorf("this provider does not allow a new comment on this post")
	}
	if message == "" {
		return "", fmt.Errorf("comment message is required")
	}
	return message, nil
}

func canCommentOnPost(item models.EngagementItem) bool {
	return item.Kind != "mention" && item.RenditionID != "" && platform.CanCommentOnPost(item.Platform)
}

func canUnhide(item models.EngagementItem) bool {
	return item.Hidden && item.CanHide && platform.CanUnhideComments(item.Platform)
}
