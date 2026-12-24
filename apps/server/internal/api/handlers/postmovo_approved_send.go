package handlers

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/providerreadiness"
	"github.com/uptrace/bun"
)

// PostMovo sends an approved post on its way, as Buffer does: at its planned
// time, or in its channels' next free slots when it has no time ahead. Left a
// draft, it would never go out unless its author came back for it.

const approvalSendsDescription = "An approved post is scheduled right away: at its planned time, or in the next free queue slot of each channel without a time ahead. When that is not possible, `problem` says why, and the post stays a draft with a valid approval."

// approvedPostUnready says that a channel cannot publish, for whatever reason.
const approvedPostUnready = "A channel of this post can't publish right now. Check it in the channel settings."

// approvedPost says what became of a post right after its approval.
type approvedPost struct {
	// scheduledAt is when its first destination goes out.
	scheduledAt time.Time
	// problem is what kept it from being scheduled. It then stays an approved draft.
	problem string
}

// approvedPostTimes holds the times of a post that are still ahead.
type approvedPostTimes struct {
	byRendition map[string]time.Time
	// late says that the post or one of its destinations needs another time.
	late bool
}

func loadApprovedPostTimes(ctx context.Context, db bun.IDB, post *models.Publication, now time.Time) (approvedPostTimes, error) {
	var renditions []models.Rendition
	if err := db.NewSelect().Model(&renditions).Column("id", "schedule_override").
		Where("publication_id = ? AND status <> ?", post.ID, models.RenditionStatusPublished).
		Scan(ctx); err != nil {
		return approvedPostTimes{}, err
	}
	times := approvedPostTimes{byRendition: make(map[string]time.Time, len(renditions)), late: !post.ScheduledAt.After(now)}
	for _, rendition := range renditions {
		at := rendition.ScheduleOverride
		if at.IsZero() {
			at = post.ScheduledAt
		}
		if at.After(now) {
			times.byRendition[rendition.ID] = at.UTC()
		} else {
			times.late = true
		}
	}
	return times, nil
}

func (times approvedPostTimes) first() time.Time {
	var first time.Time
	for _, at := range times.byRendition {
		if first.IsZero() || at.Before(first) {
			first = at
		}
	}
	return first
}

// approveReviewTx records an approval and sends the post on its way.
func (h *PublicationHandler) approveReviewTx(ctx context.Context, tx bun.Tx, userID string, post *models.Publication, review *models.PublicationReview) (approvedPost, error) {
	if err := approveReviewedVersionTx(ctx, tx, post.ID, review.FingerprintsJSON, userID); err != nil {
		return approvedPost{}, err
	}
	times, err := loadApprovedPostTimes(ctx, tx, post, review.DecidedAt)
	if err != nil {
		return approvedPost{}, err
	}
	// A time that has passed binds nobody, so the next one does not void the approval.
	if times.late {
		review.IncludesSchedule = false
	}
	if err := storeReviewDecisionTx(ctx, tx, post, review); err != nil {
		return approvedPost{}, err
	}
	sent, err := h.sendApprovedPostTx(ctx, tx, userID, post, times)
	if err != nil || sent.problem == "" {
		return sent, err
	}
	// Its author puts it right and then sends it when they can, which needs no second approval.
	review.IncludesSchedule = false
	_, err = tx.NewUpdate().Model(review).Column("includes_schedule").WherePK().Exec(ctx)
	return sent, err
}

// sendApprovedPostTx schedules the post its approver just approved, inside
// their decision. What a person can put right is reported as a problem and
// leaves the approval standing; any other failure undoes the decision.
func (h *PublicationHandler) sendApprovedPostTx(ctx context.Context, tx bun.Tx, userID string, post *models.Publication, times approvedPostTimes) (approvedPost, error) {
	if _, err := tx.ExecContext(ctx, "SAVEPOINT approved_post"); err != nil {
		return approvedPost{}, err
	}
	scheduledAt, err := h.scheduleApprovedPostTx(ctx, tx, userID, post, times)
	if err == nil {
		_, err = tx.ExecContext(ctx, "RELEASE SAVEPOINT approved_post")
		return approvedPost{scheduledAt: scheduledAt}, err
	}
	problem, ok := approvedPostProblem(err)
	if !ok {
		return approvedPost{}, err
	}
	_, err = tx.ExecContext(ctx, "ROLLBACK TO SAVEPOINT approved_post")
	return approvedPost{problem: problem}, err
}

// scheduleApprovedPostTx needs no edit access: an Approver sends the version
// they saw and changes only a missing time.
func (h *PublicationHandler) scheduleApprovedPostTx(ctx context.Context, tx bun.Tx, userID string, post *models.Publication, times approvedPostTimes) (time.Time, error) {
	revision, first := post.Revision, times.first()
	if times.late {
		plan, err := h.planChannelQueue(ctx, tx, post, times.byRendition)
		if err != nil {
			return time.Time{}, err
		}
		commands := h.publicationApplication()
		updated, err := commands.updateTx(ctx, tx, userID, preparedPublicationUpdate{
			existing:          post,
			input:             PublicationUpdateBody{ExpectedRevision: revision, ScheduledAt: &plan.earliest},
			now:               commands.now().UTC(),
			scheduleOverrides: plan.overrides(),
		})
		if err != nil {
			return time.Time{}, err
		}
		revision, first = updated.Revision, plan.earliest
	}
	_, err := h.queueScheduledPublicationTx(ctx, tx, post.ID, revision, providerreadiness.ExecutionIntentProduction)
	return first, err
}

// approvedPostProblem words a refusal for the approver, who may never have
// opened the post. It reports false for a fault of the server.
func approvedPostProblem(err error) (string, bool) {
	if errors.Is(err, errPublicationValidationBlocked) {
		return errPublicationValidationBlocked.Error(), true
	}
	if errors.Is(err, errChannelsUnavailable) || errors.As(err, new(*providerreadiness.NotReadyError)) {
		return approvedPostUnready, true
	}
	var answer huma.StatusError
	if errors.As(publicationMutationHTTPError(err, "schedule the approved post"), &answer) && answer.GetStatus() < http.StatusInternalServerError {
		return answer.Error(), true
	}
	return "", false
}
