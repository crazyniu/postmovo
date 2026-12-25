package handlers

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/deliveryfailure"
	"github.com/openpost/backend/internal/jobregistry"
	"github.com/openpost/backend/internal/models"
)

// ReleaseReconnected gives the posts that waited for their channel to be
// reconnected its next free times, now that it works again
// (publisher.waitsForReconnect). Those of a paused queue go on with the queue.
// A post that cannot be moved keeps waiting and holds up no other.
func (h *PublicationHandler) ReleaseReconnected(ctx context.Context) error {
	now := time.Now().UTC()
	var waiting []struct {
		AccountID string `bun:"account_id"`
		PostID    string `bun:"post_id"`
	}
	if err := h.db.NewSelect().TableExpr("renditions AS r").
		Join("JOIN publications AS p ON p.id = r.publication_id").
		Join("JOIN social_accounts AS account ON account.id = r.social_account_id").
		ColumnExpr("r.social_account_id AS account_id, p.id AS post_id").
		Where("r.reconnect_wait_at IS NOT NULL AND r.status = ?", models.RenditionStatusScheduled).
		Where("COALESCE(r.schedule_override, p.scheduled_at) <= ?", now).
		Where("p.status IN (?)", bun.List(append([]string{models.PublicationStatusScheduled}, waitingDestinationPostStatuses...))).
		Where("account.is_active = ? AND COALESCE(account.preflight_failure, '') NOT IN (?)", true, bun.List(deliveryfailure.ReconnectKinds)).
		Where("NOT EXISTS (?)", h.db.NewSelect().Model((*models.ChannelQueuePause)(nil)).ColumnExpr("1").
			Where("channel_queue_pause.social_account_id = r.social_account_id")).
		// Somebody sends it at this moment.
		Where("NOT EXISTS (?)", h.db.NewSelect().TableExpr("jobs AS j").ColumnExpr("1").
			Where("j.type = ? AND j.scope_id = p.id", jobTypePublishPublication).
			Where("j.status = ? OR (j.status = ? AND j.run_at <= ?)", jobregistry.StatusProcessing, jobregistry.StatusPending, now)).
		OrderExpr("COALESCE(r.schedule_override, p.scheduled_at) ASC, p.id ASC, r.id ASC").
		Scan(ctx, &waiting); err != nil {
		return fmt.Errorf("loading posts whose channel works again: %w", err)
	}
	var failed error
	for _, row := range waiting {
		if err := h.releaseReconnected(ctx, row.AccountID, row.PostID); err != nil {
			failed = errors.Join(failed, fmt.Errorf("post %s: %w", row.PostID, err))
		}
	}
	return failed
}

func (h *PublicationHandler) releaseReconnected(ctx context.Context, accountID, postID string) error {
	ctx, adminID, err := h.asWorkspaceAdmin(ctx, accountID)
	if err != nil || adminID == "" {
		return err
	}
	// Moving the post moved every destination of it whose time had passed.
	waits, err := h.db.NewSelect().Model((*models.Rendition)(nil)).
		Where("publication_id = ? AND social_account_id = ? AND reconnect_wait_at IS NOT NULL", postID, accountID).Exists(ctx)
	if err != nil || !waits {
		return err
	}
	if err := h.moveOverduePost(ctx, adminID, postID); err != nil {
		return err
	}
	_, err = h.db.NewUpdate().Model((*models.Rendition)(nil)).Set("reconnect_wait_at = NULL").
		Where("publication_id = ?", postID).Exec(ctx)
	return err
}
