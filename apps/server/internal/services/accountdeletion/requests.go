package accountdeletion

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"

	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/jobregistry"
	"github.com/openpost/backend/internal/models"
)

// Schedule starts the recurring look for requested deletions.
func Schedule(ctx context.Context, db *bun.DB) error {
	_, _, err := jobregistry.Enqueue(ctx, db, jobregistry.Spec{
		Type: jobregistry.TypePostmovoAccountDeletion, Payload: "{}",
		Identity: jobregistry.Identity{ScopeID: "global", DedupeKey: "account-deletion"}, Coalesce: true,
	})
	return err
}

// RunRequested deletes the accounts an operator asked for. A request that
// cannot be carried out is withdrawn and its reason kept, so the operator can
// settle it and ask again. Any other failure leaves the request for the next run.
func (s *Service) RunRequested(ctx context.Context) error {
	var userIDs []string
	if err := s.db.NewSelect().Model((*models.User)(nil)).Column("id").
		Where("deletion_requested_at IS NOT NULL").
		Order("deletion_requested_at ASC").
		Scan(ctx, &userIDs); !noRowsOrNil(err) {
		return fmt.Errorf("list requested account deletions: %w", err)
	}
	var failures []error
	for _, userID := range userIDs {
		if err := s.runRequest(ctx, userID); err != nil {
			failures = append(failures, fmt.Errorf("account %s: %w", userID, err))
		}
	}
	return errors.Join(failures...)
}

func (s *Service) runRequest(ctx context.Context, userID string) error {
	// Read again: the operator can take a request back while others are carried out.
	var user models.User
	err := s.db.NewSelect().Model(&user).
		Where("id = ? AND deletion_requested_at IS NOT NULL", userID).
		Scan(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	err = s.Delete(ctx, &user)
	var blocked *BlockedError
	if errors.As(err, &blocked) {
		return s.refuse(ctx, userID, blocked.Blockers[0].Code)
	}
	if err != nil {
		return err
	}
	log.Printf("account %s deleted at an operator's request", userID)
	return nil
}

func (s *Service) refuse(ctx context.Context, userID, reason string) error {
	_, err := s.db.NewUpdate().Model((*models.User)(nil)).
		Set("deletion_requested_at = NULL").
		Set("deletion_refusal = ?", reason).
		Where("id = ?", userID).
		Exec(ctx)
	return err
}
