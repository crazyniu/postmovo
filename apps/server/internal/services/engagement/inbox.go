package engagement

import (
	"context"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/workspaceaccess"
)

// InboxSummary counts what a Workspace has not read yet.
type InboxSummary struct {
	UnreadComments int `json:"unread_comments"`
}

func (s *Service) InboxSummary(ctx context.Context, actor Actor, workspaceID string) (InboxSummary, error) {
	if err := s.authorize(ctx, workspaceID, actor, workspaceaccess.LevelRead); err != nil {
		return InboxSummary{}, err
	}
	comments, err := s.db.NewSelect().Model((*models.EngagementItem)(nil)).Where("workspace_id=? AND archived_at IS NULL AND read_at IS NULL AND deleted_at IS NULL AND is_ours=?", workspaceID, false).Count(ctx)
	return InboxSummary{UnreadComments: int(comments)}, err
}
