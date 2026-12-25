package handlers

// PostMovo fork: dragging on the calendar. Moves one or more destinations of a
// scheduled post, or of a draft with a date, to another time. A draft stays a
// draft. The other destinations keep their times and the post's own time
// becomes its earliest destination, as Add to Queue leaves it.

import (
	"context"
	"database/sql"
	"net/http"
	"slices"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/openpost/backend/internal/api/middleware"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/workspaceaccess"
	"github.com/uptrace/bun"
)

type RescheduleVariantInput struct {
	ID        string `path:"id" doc:"Post ID"`
	VariantID string `path:"variant_id" doc:"Destination variant ID"`
	Body      struct {
		ExpectedRevision int       `json:"expected_revision" minimum:"1" doc:"Revision of the post being moved"`
		ScheduledAt      time.Time `json:"scheduled_at" doc:"The destination's new time (ISO 8601)"`
		OtherVariantIDs  []string  `json:"other_variant_ids,omitempty" nullable:"false" doc:"Other destinations of the post that move to the same time"`
	}
}

type RescheduleVariantOutput struct {
	Body PublicationResponse
}

// RegisterRescheduleRoutes adds moving destinations of a scheduled post.
func (h *PublicationHandler) RegisterRescheduleRoutes(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "reschedule-publication-variant",
		Method:      http.MethodPost,
		Path:        publicationsPath + "/{id}/variants/{variant_id}/reschedule",
		Summary:     "Move one destination of a scheduled post",
		Description: "Gives one unpublished destination of a scheduled post, or of a draft with a date, a new time. Those in other_variant_ids move with it, the rest keep theirs, and a draft stays a draft.",
		Tags:        []string{tagPublications},
		Middlewares: huma.Middlewares{middleware.AuthMiddleware(api, h.auth)},
		Errors:      []int{400, 403, 404, 409},
	}, h.rescheduleVariantRoute)
}

func (h *PublicationHandler) rescheduleVariantRoute(ctx context.Context, input *RescheduleVariantInput) (*RescheduleVariantOutput, error) {
	response, err := h.rescheduleVariant(ctx, middleware.GetUserID(ctx), input)
	if err != nil {
		return nil, publicationMutationHTTPError(err, "failed to move the post")
	}
	return &RescheduleVariantOutput{Body: response}, nil
}

func (h *PublicationHandler) rescheduleVariant(ctx context.Context, userID string, input *RescheduleVariantInput) (PublicationResponse, error) {
	post, err := h.loadPublication(ctx, input.ID, userID)
	if err != nil {
		return PublicationResponse{}, err
	}
	if err := requireWorkspaceLevel(ctx, h.db, post.WorkspaceID, userID, workspaceaccess.LevelEdit); err != nil {
		return PublicationResponse{}, err
	}
	datedDraft := post.Status == models.PublicationStatusDraft && !post.ScheduledAt.IsZero()
	waiting := waitsBesideOthers(post)
	if post.Status != models.PublicationStatusScheduled && !datedDraft && !waiting {
		return PublicationResponse{}, huma.Error409Conflict("Only scheduled posts and drafts with a date can be moved.")
	}
	at := input.Body.ScheduledAt.UTC().Truncate(time.Second)
	if !at.After(time.Now()) {
		return PublicationResponse{}, huma.Error400BadRequest("Pick a time in the future.")
	}
	moved := append([]string{input.VariantID}, input.Body.OtherVariantIDs...)
	var plan channelQueuePlan
	if !waiting {
		if plan, err = variantSchedulePlan(ctx, h.db, post, moved, at); err != nil {
			return PublicationResponse{}, err
		}
		// Another channel's time passed while its queue is paused. It waits for
		// that queue, so only the moved destinations get a new job.
		waiting = !datedDraft && !plan.earliest.After(time.Now())
	}
	if waiting {
		times := make(map[string]time.Time, len(moved))
		for _, id := range moved {
			times[id] = at
		}
		if err := h.moveWaitingDestinations(ctx, post, input.Body.ExpectedRevision, times); err != nil {
			return PublicationResponse{}, publicationApplicationError(err)
		}
		return h.publicationApplication().Get(ctx, userID, post.ID)
	}
	return h.applySchedulePlan(ctx, userID, post, input.Body.ExpectedRevision, plan)
}

// applySchedulePlan stores new destination times for a scheduled post and
// replaces its publishing jobs.
func (h *PublicationHandler) applySchedulePlan(ctx context.Context, userID string, post *models.Publication, expectedRevision int, plan channelQueuePlan) (PublicationResponse, error) {
	commands := h.publicationApplication()
	ctx, cleanupTextCards := commands.handler.textCards.Mutation(ctx)
	defer cleanupTextCards()
	prepared, err := commands.prepareUpdate(ctx, userID, post.ID, PublicationUpdateBody{ExpectedRevision: expectedRevision, ScheduledAt: &plan.earliest})
	if err != nil {
		return PublicationResponse{}, err
	}
	prepared.scheduleOverrides = plan.overrides()
	var response PublicationResponse
	err = h.db.RunInTx(ctx, &sql.TxOptions{}, func(ctx context.Context, tx bun.Tx) error {
		if err := lockOrganizationForPublicationMutationTx(ctx, tx, post.ID); err != nil {
			return err
		}
		var txErr error
		response, txErr = commands.updateTx(ctx, tx, userID, prepared)
		return txErr
	})
	if err != nil {
		return PublicationResponse{}, publicationApplicationError(err)
	}
	return response, nil
}

// variantSchedulePlan keeps every unpublished destination's time and gives
// the moved ones their new time.
func variantSchedulePlan(ctx context.Context, db bun.IDB, post *models.Publication, moved []string, at time.Time) (channelQueuePlan, error) {
	var renditions []models.Rendition
	if err := db.NewSelect().Model(&renditions).
		Where("publication_id = ?", post.ID).
		Where("status <> ?", models.RenditionStatusPublished).
		Scan(ctx); err != nil {
		return channelQueuePlan{}, err
	}
	plan := channelQueuePlan{at: map[string]time.Time{}}
	for _, rendition := range renditions {
		current := post.ScheduledAt
		if !rendition.ScheduleOverride.IsZero() {
			current = rendition.ScheduleOverride
		}
		if slices.Contains(moved, rendition.ID) {
			current = at
		}
		plan.at[rendition.ID] = current.UTC()
		if plan.earliest.IsZero() || current.Before(plan.earliest) {
			plan.earliest = current.UTC()
		}
	}
	for _, id := range moved {
		if _, waits := plan.at[id]; !waits {
			return channelQueuePlan{}, huma.Error404NotFound("This channel's post is not waiting to publish.")
		}
	}
	return plan, nil
}
