package postmovoplans

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/models"
)

// X bills PostMovo for what it reads there too: for every reply and its author,
// and for the numbers of every post and channel. A plan therefore holds a
// number of replies beside its posts, in the same time, and nothing is read
// from X for a plan without posts there.

// XRepliesLeft returns how many more replies may be read from X for the
// workspace, or Unlimited.
func (s *Service) XRepliesLeft(ctx context.Context, workspaceID string) (int64, error) {
	standing, err := s.StandingOfWorkspace(ctx, workspaceID)
	if errors.Is(err, ErrNoOrganization) {
		return Unlimited, nil
	}
	if err != nil {
		return 0, err
	}
	window := standing.xWindow(s.now())
	read, err := repliesFromX(ctx, s.db, standing.OrganizationID, window)
	if err != nil {
		return 0, err
	}
	return max(window.replies-read, 0), nil
}

// CountXReplies counts new replies that were read from X.
func (s *Service) CountXReplies(ctx context.Context, db bun.IDB, workspaceID string, replies int64) error {
	if replies <= 0 {
		return nil
	}
	organizationID, err := organizationOfWorkspaceWithDB(ctx, db, workspaceID)
	if errors.Is(err, ErrNoOrganization) {
		return nil
	}
	if err != nil {
		return err
	}
	_, err = db.NewInsert().Model(&models.XReplyRead{OrganizationID: organizationID, Day: dayOf(s.now()), Replies: replies}).
		On("CONFLICT (organization_id, day) DO UPDATE").
		Set("replies = x_reply_read.replies + EXCLUDED.replies").Exec(ctx)
	if err != nil {
		return fmt.Errorf("counting replies from X: %w", err)
	}
	return nil
}

func repliesFromX(ctx context.Context, db bun.IDB, organizationID string, window xWindow) (int64, error) {
	var read int64
	err := db.NewSelect().Model((*models.XReplyRead)(nil)).ColumnExpr("COALESCE(SUM(replies), 0)").
		Where("organization_id = ? AND day >= ?", organizationID, dayOf(window.from)).Scan(ctx, &read)
	if err != nil {
		return 0, fmt.Errorf("counting replies from X: %w", err)
	}
	return read, nil
}

func dayOf(at time.Time) time.Time { return at.UTC().Truncate(24 * time.Hour) }

// ReadsX reports whether the numbers of the workspace's posts and channels on
// X are read.
func (s *Service) ReadsX(ctx context.Context, workspaceID string) (bool, error) {
	standing, err := s.StandingOfWorkspace(ctx, workspaceID)
	if errors.Is(err, ErrNoOrganization) {
		return true, nil
	}
	return standing.Limits.XPosts > 0, err
}
