package publisher

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/deliveryfailure"
	"github.com/openpost/backend/internal/jobregistry"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/lifecycle"
	"github.com/openpost/backend/internal/services/publishrecovery"
)

// reconnectWait is how long after its time a planned post waits for its channel
// to be reconnected. An older one would surprise its author, so it fails.
const reconnectWait = 7 * 24 * time.Hour

// ScheduleReconnectSweep makes sure that the regular look at waiting posts is
// planned.
func ScheduleReconnectSweep(ctx context.Context, db *bun.DB) error {
	_, _, err := jobregistry.Enqueue(ctx, db, jobregistry.Spec{
		Type: jobregistry.TypePostmovoReconnectSweep, Payload: "{}",
		Identity: jobregistry.Identity{ScopeID: "global", DedupeKey: "reconnect-sweep"}, Coalesce: true,
	})
	return err
}

// waitsForReconnect reports whether a planned post waits because its channel
// is known to need reconnecting. It stays scheduled, and goes on once the
// channel works again (PublicationHandler.ReleaseReconnected). A post shared
// now fails instead, and so does one that failed before and is tried again.
func (s *Service) waitsForReconnect(ctx context.Context, rendition *models.Rendition, receipt *models.PublicationAuthorization) (bool, error) {
	if rendition.Status != models.RenditionStatusScheduled || sharedNow(receipt) {
		return false, nil
	}
	broken, err := s.db.NewSelect().Model((*models.SocialAccount)(nil)).
		Where("id = ? AND is_active = ? AND preflight_failure IN (?)", rendition.SocialAccountID, true, bun.List(deliveryfailure.ReconnectKinds)).
		Exists(ctx)
	if err != nil || !broken {
		return false, err
	}
	log.Printf("[Publisher] Holding rendition %s: its channel needs reconnecting", rendition.ID)
	return true, s.fencedTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		_, err := tx.NewUpdate().Model((*models.Rendition)(nil)).
			Set("reconnect_wait_at = COALESCE(reconnect_wait_at, ?)", time.Now().UTC()).
			Where("id = ? AND status = ?", rendition.ID, models.RenditionStatusScheduled).Exec(ctx)
		return err
	})
}

// FailNotReconnected ends the wait of the posts whose channel nobody
// reconnected in time. One that cannot be ended holds up no other.
func (s *Service) FailNotReconnected(ctx context.Context) error {
	var late []models.Rendition
	if err := s.db.NewSelect().Model(&late).Column("rendition.id", "rendition.publication_id").
		Join("JOIN publications AS post ON post.id = rendition.publication_id").
		Where("rendition.status = ? AND rendition.reconnect_wait_at IS NOT NULL", models.RenditionStatusScheduled).
		Where("COALESCE(rendition.schedule_override, post.scheduled_at) <= ?", time.Now().UTC().Add(-reconnectWait)).
		Order("rendition.publication_id ASC", "rendition.id ASC").Scan(ctx); err != nil {
		return fmt.Errorf("loading posts that waited too long for a channel: %w", err)
	}
	var failed error
	for len(late) > 0 {
		postID := late[0].PublicationID
		var receipts []models.PublicationAuthorization
		for len(late) > 0 && late[0].PublicationID == postID {
			receipts = append(receipts, models.PublicationAuthorization{RenditionID: late[0].ID})
			late = late[1:]
		}
		if err := s.failNotReconnected(ctx, postID, receipts); err != nil {
			failed = errors.Join(failed, fmt.Errorf("post %s: %w", postID, err))
		}
	}
	return failed
}

func (s *Service) failNotReconnected(ctx context.Context, postID string, receipts []models.PublicationAuthorization) error {
	var publication models.Publication
	if err := s.db.NewSelect().Model(&publication).Where("id = ?", postID).Scan(ctx); err != nil {
		return err
	}
	failure := deliveryfailure.NotReconnected()
	var failed []string
	if err := s.fencedTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		// The snapshot can be stale after a concurrent reschedule or queue
		// release. Re-read the current wait and due time under the post lock.
		if err := publishrecovery.LockPublicationRow(ctx, tx, postID); err != nil {
			return err
		}
		ids := make([]string, 0, len(receipts))
		for _, receipt := range receipts {
			ids = append(ids, receipt.RenditionID)
		}
		var current []models.Rendition
		if err := tx.NewSelect().Model(&current).Column("rendition.id").
			Join("JOIN publications AS post ON post.id = rendition.publication_id").
			Join("JOIN social_accounts AS account ON account.id = rendition.social_account_id").
			Where("rendition.publication_id = ? AND rendition.id IN (?)", postID, bun.List(ids)).
			Where("rendition.status = ? AND rendition.reconnect_wait_at IS NOT NULL", models.RenditionStatusScheduled).
			Where("COALESCE(rendition.schedule_override, post.scheduled_at) <= ?", time.Now().UTC().Add(-reconnectWait)).
			Where("NOT (account.is_active = ? AND COALESCE(account.preflight_failure, '') NOT IN (?))", true, bun.List(deliveryfailure.ReconnectKinds)).
			Scan(ctx); err != nil {
			return err
		}
		eligible := make([]models.PublicationAuthorization, 0, len(current))
		for _, rendition := range current {
			eligible = append(eligible, models.PublicationAuthorization{RenditionID: rendition.ID})
		}
		if len(eligible) == 0 {
			return nil
		}
		var err error
		failed, _, err = s.failScheduledRenditionsTx(ctx, tx, &publication, eligible, failure)
		return err
	}); err != nil {
		return err
	}
	for _, renditionID := range failed {
		s.recordPublicationLifecycleEvent(ctx, publication.WorkspaceID, publication.ID, renditionID,
			lifecycle.EventFailed, lifecycle.StatusFailed, failure.Message,
			map[string]any{"error_kind": failure.Kind, "error_code": failure.Code, "retryable": false})
	}
	return nil
}
