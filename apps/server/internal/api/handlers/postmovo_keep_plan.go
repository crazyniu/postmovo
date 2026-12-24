package handlers

import (
	"context"
	"slices"
	"time"

	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/models"
)

// PostMovo: the job of a planned post covers exactly the version it was made
// for, so every edit needs a new one. With an older job the worker refuses the
// post at its time.

// renewPlanTx gives a planned post a new job for the version it has now.
func (h *PublicationHandler) renewPlanTx(ctx context.Context, tx bun.Tx, post *models.Publication, now time.Time) error {
	runAt, delayMinutes, err := h.resolveScheduledPublicationRunAtTx(ctx, tx, post, now)
	if err != nil {
		return err
	}
	post.ActualRunAt, post.RandomDelayMinutes = runAt, delayMinutes
	if _, err := tx.NewUpdate().Model((*models.Publication)(nil)).
		Set("actual_run_at = ?", runAt).
		Set("random_delay_minutes = ?", delayMinutes).
		Where("id = ?", post.ID).Exec(ctx); err != nil {
		return err
	}
	_, err = h.replacePublicationJobTx(ctx, tx, post.ID, runAt)
	return err
}

// keepPlanTx renews the plan after the version of one channel changed or was
// taken out. A post that has nothing left to send leaves the queue.
func (h *PublicationHandler) keepPlanTx(ctx context.Context, tx bun.Tx, post *models.Publication, now time.Time) error {
	if post.Status != models.PublicationStatusScheduled {
		return nil
	}
	var statuses []string
	if err := tx.NewSelect().Model((*models.Rendition)(nil)).Column("status").
		Where("publication_id = ?", post.ID).Scan(ctx, &statuses); err != nil {
		return err
	}
	unsent := func(status string) bool { return status != models.RenditionStatusPublished }
	if slices.ContainsFunc(statuses, unsent) {
		return h.renewPlanTx(ctx, tx, post, now)
	}
	if err := h.clearPublicationScheduleTx(ctx, tx, post.ID, now); err != nil {
		return err
	}
	if len(statuses) > 0 {
		post.Status, post.ActualRunAt = models.PublicationStatusPublished, now
	} else {
		post.Status, post.ScheduledAt, post.ActualRunAt, post.RandomDelayMinutes = models.PublicationStatusDraft, time.Time{}, time.Time{}, 0
	}
	_, err := tx.NewUpdate().Model(post).
		Column("status", "scheduled_at", "actual_run_at", "random_delay_minutes").WherePK().Exec(ctx)
	return err
}
