package engagement

import (
	"context"
	"database/sql"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/notifications"
	"github.com/openpost/backend/internal/services/organizationguard"
	"github.com/openpost/backend/internal/services/workspaceaccess"
	"github.com/openpost/backend/internal/youtubepolicy"
	"github.com/uptrace/bun"
)

// MarkAllRead marks every matching inbound item, including unloaded pages.
// The same filters own listing and mutation. Read state and the notifications
// about it commit together. It returns the items it changed, so the caller can
// bring exactly those back.
func (s *Service) MarkAllRead(ctx context.Context, actor Actor, input Query) ([]string, error) {
	if err := s.authorize(ctx, input.WorkspaceID, actor, workspaceaccess.LevelEdit); err != nil {
		return nil, err
	}
	input.withoutYouTube = youtubepolicy.Outside(ctx)
	var changed []string
	err := s.db.RunInTx(ctx, &sql.TxOptions{}, func(ctx context.Context, tx bun.Tx) error {
		if err := organizationguard.LockWorkspace(ctx, tx, input.WorkspaceID); err != nil {
			return err
		}
		decision, err := workspaceaccess.NewAuthorizer(tx).Authorize(ctx, input.WorkspaceID, actor, workspaceaccess.LevelEdit)
		if err != nil {
			return err
		}
		if !decision.Allowed {
			return ErrAccessDenied
		}
		matching := tx.NewSelect().Model((*models.EngagementItem)(nil)).Column("id").Where("workspace_id = ?", input.WorkspaceID)
		input.UnreadOnly = true
		matching = engagementFilters(matching, input)
		if err := tx.NewUpdate().Model((*models.EngagementItem)(nil)).
			Set("read_at = ?", s.now()).Where("workspace_id = ? AND read_at IS NULL", input.WorkspaceID).
			Where("id IN (?)", matching).Returning("id").Scan(ctx, &changed); err != nil {
			return err
		}
		return notifications.MarkEngagementRead(ctx, tx, actor.UserID, input.WorkspaceID, changed)
	})
	return changed, err
}
