package handlers

import (
	"context"
	"database/sql"
	"slices"
	"sort"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/lifecycle"
	"github.com/openpost/backend/internal/services/providerreadiness"
	"github.com/openpost/backend/internal/services/publicationauth"
)

// PostMovo fork: as in Buffer, each channel of a post waits in its own queue.
// Once one destination failed or is going out, the post is closed to ordinary
// edits, but its other destinations still wait and can still move.

// waitingDestinationPostStatuses are the closed post states that can still
// have a destination waiting to publish.
var waitingDestinationPostStatuses = []string{models.PublicationStatusFailed, models.PublicationStatusPublishing}

func waitsBesideOthers(post *models.Publication) bool {
	return slices.Contains(waitingDestinationPostStatuses, post.Status)
}

// moveWaitingDestinations gives waiting destinations of such a post new times.
// Only their own publishing jobs are replaced: the post's other destinations,
// its revision and with it their approvals and receipts stay as they are.
func (h *PublicationHandler) moveWaitingDestinations(ctx context.Context, post *models.Publication, expectedRevision int, times map[string]time.Time) error {
	ids := make([]string, 0, len(times))
	for id := range times {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return h.db.RunInTx(ctx, &sql.TxOptions{}, func(ctx context.Context, tx bun.Tx) error {
		if err := lockOrganizationForPublicationMutationTx(ctx, tx, post.ID); err != nil {
			return err
		}
		if err := lockPublicationMutationTx(ctx, tx, post.ID); err != nil {
			return err
		}
		var current models.Publication
		if err := tx.NewSelect().Model(&current).Where("id = ?", post.ID).Scan(ctx); err != nil {
			return err
		}
		if current.Revision != expectedRevision {
			return h.publicationRevisionConflict(ctx, tx, &current, expectedRevision)
		}
		if err := h.lockActivePrimaryPublicationJobsTx(ctx, tx, post.ID); err != nil {
			return err
		}
		if err := h.rejectProcessingPrimaryPublicationJobTx(ctx, tx, post.ID); err != nil {
			return err
		}
		if err := h.rejectUnresolvedPublicationTargetsTx(ctx, tx, post.ID, ids); err != nil {
			return err
		}
		if err := h.replacePendingRetryJobsTx(ctx, tx, post.ID, ids); err != nil {
			return err
		}
		return h.scheduleWaitingDestinationsTx(ctx, tx, &current, ids, times)
	})
}

func (h *PublicationHandler) scheduleWaitingDestinationsTx(ctx context.Context, tx bun.Tx, post *models.Publication, ids []string, times map[string]time.Time) error {
	now := time.Now().UTC()
	batchID := uuid.NewString()
	targets := make([]publicationauth.JobTarget, 0, len(ids))
	for _, id := range ids {
		at := times[id].UTC()
		if !at.After(now) {
			return errPublicationScheduleFuture
		}
		if err := h.checkPlanSchedulingWithDB(ctx, tx, post.WorkspaceID, post.ID, at); err != nil {
			return err
		}
		moved, err := tx.NewUpdate().Model((*models.Rendition)(nil)).
			Set("schedule_override = ?", at).
			Set("updated_at = ?", now).
			Where("id = ? AND publication_id = ?", id, post.ID).
			Where("status = ?", models.RenditionStatusScheduled).
			Exec(ctx)
		if err != nil {
			return err
		}
		if affected, _ := moved.RowsAffected(); affected == 0 {
			return huma.Error404NotFound("This channel's post is not waiting to publish.")
		}
		jobID, err := insertPublicationJobTx(ctx, tx, post.ID, id, batchID, at, providerreadiness.ExecutionIntentProduction)
		if err != nil {
			return err
		}
		targets = append(targets, publicationauth.JobTarget{JobID: jobID, RenditionID: id, RunAt: at})
	}
	// The new times are stored now, and may lie in another month.
	if err := h.checkXPosts(ctx, tx, post.WorkspaceID, post.ID, post.ScheduledAt); err != nil {
		return err
	}
	if _, _, err := publicationauth.CreateBatch(ctx, tx, publicationauth.BatchInput{
		BatchID: batchID, PublicationID: post.ID, Actor: publicationAuthorizationActor(ctx, post.CreatedByID),
		Action: publicationauth.ActionPublish, PolicyMode: publicationauth.PolicyScheduled,
		ExecutionIntent: string(providerreadiness.ExecutionIntentProduction), ConfirmedAt: now, Targets: targets, OnlyChanged: true,
	}); err != nil {
		return err
	}
	_, err := lifecycle.NewService(tx).Record(ctx, lifecycle.EventInput{
		WorkspaceID: post.WorkspaceID, PublicationID: post.ID,
		Type: lifecycle.EventScheduled, Status: lifecycle.StatusStarted,
		Message: "Waiting destinations moved to new times", Metadata: map[string]any{"destination_count": len(targets)},
		IdempotencyKey: "move-waiting:" + batchID, CreatedAt: now,
	})
	return err
}
