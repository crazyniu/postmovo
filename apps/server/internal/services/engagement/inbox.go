package engagement

import (
	"context"
	"time"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/inboxchanges"
	"github.com/openpost/backend/internal/services/workspaceaccess"
)

// InboxChanges waits for stored comment changes after cursor. The credential
// and Workspace access are checked again after the wait.
func (s *Service) InboxChanges(ctx context.Context, actor Actor, workspaceID, cursor string, wait time.Duration) (inboxchanges.Page, error) {
	return inboxchanges.Wait(ctx, s.db, workspaceID, cursor, wait, func(checkCtx context.Context) error {
		if err := s.credentialAlive(checkCtx, actor); err != nil {
			return err
		}
		return s.authorize(checkCtx, workspaceID, actor, workspaceaccess.LevelRead)
	})
}

func (s *Service) credentialAlive(ctx context.Context, actor Actor) error {
	var valid bool
	var err error
	switch {
	case actor.SessionID != "":
		valid, err = s.db.NewSelect().Model((*models.UserSession)(nil)).Where("id=? AND user_id=? AND revoked_at IS NULL AND expires_at>?", actor.SessionID, actor.UserID, s.now()).Exists(ctx)
	case actor.TokenID != "":
		valid, err = s.db.NewSelect().Model((*models.APIToken)(nil)).Where("id=? AND user_id=? AND revoked_at IS NULL AND (expires_at IS NULL OR expires_at>?)", actor.TokenID, actor.UserID, s.now()).Exists(ctx)
	default:
		// Trusted internal service actors, HTTP always has a credential.
		return nil
	}
	if err != nil {
		return err
	}
	if !valid {
		return ErrAccessDenied
	}
	return nil
}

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
