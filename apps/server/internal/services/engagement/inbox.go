package engagement

import (
	"context"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/workspaceaccess"
	"github.com/openpost/backend/internal/youtubepolicy"
)

// InboxSummary counts what a Workspace has not read yet.
type InboxSummary struct {
	UnreadComments int `json:"unread_comments"`
}

func (s *Service) InboxSummary(ctx context.Context, actor Actor, workspaceID string) (InboxSummary, error) {
	if err := s.authorize(ctx, workspaceID, actor, workspaceaccess.LevelRead); err != nil {
		return InboxSummary{}, err
	}
	// Community lists comments and mentions; anything else could never be read there.
	query := s.db.NewSelect().Model((*models.EngagementItem)(nil)).
		Where("workspace_id=? AND archived_at IS NULL AND read_at IS NULL AND deleted_at IS NULL AND is_ours=?", workspaceID, false).
		Where("kind IN ('comment', 'mention')")
	if youtubepolicy.Outside(ctx) {
		query = query.Where("platform <> ?", youtubepolicy.Platform)
	}
	comments, err := query.Count(ctx)
	return InboxSummary{UnreadComments: int(comments)}, err
}
