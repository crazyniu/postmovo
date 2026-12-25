package engagement

import (
	"context"
	"fmt"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/organizationguard"
	"github.com/uptrace/bun"
)

// The provider write fence has already confirmed the action. Its local state
// and the feed wakeup commit together, including after a fence replay.
func (s *Service) commitEngagementActionReceipt(ctx context.Context, account models.SocialAccount, item *models.EngagementItem, input engagementActionJob, externalID string) error {
	return s.db.RunInTx(ctx, nil, func(txCtx context.Context, tx bun.Tx) error {
		if err := organizationguard.LockWorkspace(txCtx, tx, item.WorkspaceID); err != nil {
			return err
		}
		if err := tx.NewSelect().Model(item).WherePK().Scan(txCtx); err != nil {
			return err
		}
		now := s.now()
		query := tx.NewUpdate().Model(item).Set("updated_at=?", now).WherePK()
		switch action := input.Action; action {
		case "reply":
			if _, err := tx.NewUpdate().Model(item).Set("replied_at = ?", now).
				Set("reply_body = ?", boundedText(input.Message, 10000)).WherePK().Exec(txCtx); err != nil {
				return err
			}
			return s.keepSentComment(txCtx, tx, account, *item, input, externalID)
		case "comment":
			return s.keepSentComment(txCtx, tx, account, *item, input, externalID)
		case "hide", "unhide":
			query = query.Set("hidden=?", action == "hide")
		case "like", "unlike":
			liked := action == "like"
			query = query.Set("liked=?", liked).Set("can_like=?", !liked).Set("can_unlike=?", liked)
			switch {
			case liked && !item.Liked:
				query = query.Set("like_count = like_count + 1")
			case !liked && item.Liked:
				query = query.Set("like_count = GREATEST(like_count - 1, 0)")
			}
		case "delete":
			if err := forgetDeletedAnswer(txCtx, tx, item); err != nil {
				return err
			}
			item.DeletedAt = now
			query = query.Set("body=''").Set("attachments_json='[]'").Set("author_remote_id=''").
				Set("author_name=''").Set("author_handle=''").Set("author_avatar_url=''").
				Set("deleted_at=?", now).Set("read_at=COALESCE(read_at, ?)", now).Set("can_reply=?", false).Set("can_hide=?", false).
				Set("can_delete=?", false).Set("can_like=?", false).Set("can_unlike=?", false)
		default:
			return fmt.Errorf("unsupported engagement action %q", action)
		}
		_, err := query.Exec(txCtx)
		return err
	})
}
