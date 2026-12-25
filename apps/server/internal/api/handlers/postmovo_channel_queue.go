package handlers

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/api/middleware"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/providerreadiness"
	"github.com/openpost/backend/internal/services/workspaceaccess"
)

// PostMovo queues posts the way Buffer does: every channel has its own
// posting slots, and adding a post to the queue gives each of its channels
// that channel's next free slot. A channel without slots of its own uses the
// workspace default slots, and a workspace without any uses the suggested
// times. The post stays one post; each destination keeps its own time as a
// schedule override, which the scheduler already runs as separate jobs.

var errQueueChannelNotFound = errors.New("channel not found in this workspace")

// scopePostingSchedules limits a slot query to one channel's slots, or to the
// workspace default slots when no channel is given.
func scopePostingSchedules(query *bun.SelectQuery, socialAccountID string) *bun.SelectQuery {
	if socialAccountID == "" {
		return query.Where("social_account_id IS NULL")
	}
	return query.Where("social_account_id = ?", socialAccountID)
}

// requireScheduleChannel checks that a slot's channel belongs to the workspace.
func requireScheduleChannel(ctx context.Context, db bun.IDB, workspaceID, socialAccountID string) error {
	if socialAccountID == "" {
		return nil
	}
	exists, err := db.NewSelect().Model((*models.SocialAccount)(nil)).
		Where("id = ? AND workspace_id = ?", socialAccountID, workspaceID).
		Exists(ctx)
	if err != nil {
		return huma.Error500InternalServerError("failed to load channel")
	}
	if !exists {
		return huma.Error400BadRequest(errQueueChannelNotFound.Error())
	}
	return nil
}

// channelPostingSchedules returns the slots a channel posts in: its own
// active slots, the workspace default slots when it has none of its own, or
// the suggested times. suggested reports the last case.
func channelPostingSchedules(ctx context.Context, db bun.IDB, workspaceID, socialAccountID string) ([]models.PostingSchedule, bool, error) {
	owned, err := db.NewSelect().Model((*models.PostingSchedule)(nil)).
		Where("workspace_id = ? AND social_account_id = ?", workspaceID, socialAccountID).
		Count(ctx)
	if err != nil {
		return nil, false, errors.New("failed to fetch schedules")
	}
	var schedules []models.PostingSchedule
	query := db.NewSelect().Model(&schedules).
		Where("workspace_id = ?", workspaceID).
		Where("is_active = ?", true)
	if owned > 0 {
		query = query.Where("social_account_id = ?", socialAccountID)
	} else {
		query = query.Where("social_account_id IS NULL")
	}
	if err := query.Scan(ctx); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, false, errors.New("failed to fetch schedules")
	}
	if owned == 0 && len(schedules) == 0 {
		return suggestedPostingSchedules(workspaceID), true, nil
	}
	return schedules, false, nil
}

// channelQueuedTimes lists the times already taken in a channel's queue: the
// effective time of every destination that still waits to publish, whatever
// happened to its post's other destinations.
func channelQueuedTimes(ctx context.Context, db bun.IDB, workspaceID, socialAccountID, excludePublicationID string, now time.Time) ([]models.Publication, error) {
	var taken []struct {
		ScheduledAt         time.Time `bun:"scheduled_at"`
		RandomDelayMinutes  int       `bun:"random_delay_minutes"`
		RandomDelayExplicit bool      `bun:"random_delay_explicit"`
	}
	err := db.NewSelect().
		TableExpr("renditions AS r").
		Join("JOIN publications AS p ON p.id = r.publication_id").
		ColumnExpr("COALESCE(r.schedule_override, p.scheduled_at) AS scheduled_at").
		ColumnExpr("p.random_delay_minutes, p.random_delay_explicit").
		Where("p.workspace_id = ?", workspaceID).
		Where("r.social_account_id = ?", socialAccountID).
		Where("(p.status = ? AND r.status <> ? OR r.status IN (?, ?))",
			models.PublicationStatusScheduled, models.RenditionStatusPublished,
			models.RenditionStatusScheduled, models.RenditionStatusPublishing).
		Where("p.id <> ?", excludePublicationID).
		Where("COALESCE(r.schedule_override, p.scheduled_at) >= ?", now.UTC().Add(-24*time.Hour)).
		Scan(ctx, &taken)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, errors.New("failed to fetch scheduled posts")
	}
	out := make([]models.Publication, 0, len(taken))
	for _, t := range taken {
		out = append(out, models.Publication{ScheduledAt: t.ScheduledAt, RandomDelayMinutes: t.RandomDelayMinutes, RandomDelayExplicit: t.RandomDelayExplicit})
	}
	return out, nil
}

// loadChannelNextSlot finds the next free slot in one channel's queue.
// reserved holds times this request already gave the same channel.
func loadChannelNextSlot(
	ctx context.Context,
	db bun.IDB,
	workspaceID, socialAccountID string,
	now time.Time,
	loc *time.Location,
	randomDelayMinutes int,
	reserved []time.Time,
) (*models.PostingSchedule, time.Time, bool, error) {
	return loadChannelNextSlotExcluding(ctx, db, workspaceID, socialAccountID, "", now, loc, randomDelayMinutes, reserved)
}

func loadChannelNextSlotExcluding(
	ctx context.Context,
	db bun.IDB,
	workspaceID, socialAccountID, excludePublicationID string,
	now time.Time,
	loc *time.Location,
	randomDelayMinutes int,
	reserved []time.Time,
) (*models.PostingSchedule, time.Time, bool, error) {
	schedules, suggested, err := channelPostingSchedules(ctx, db, workspaceID, socialAccountID)
	if err != nil {
		return nil, time.Time{}, suggested, err
	}
	// A channel with its own time zone reads its slots in that zone.
	if loc, err = channelLocation(ctx, db, socialAccountID, loc); err != nil {
		return nil, time.Time{}, suggested, err
	}
	now = now.In(loc)
	taken, err := channelQueuedTimes(ctx, db, workspaceID, socialAccountID, excludePublicationID, now)
	if err != nil {
		return nil, time.Time{}, suggested, err
	}
	for _, at := range reserved {
		taken = append(taken, models.Publication{ScheduledAt: at, RandomDelayMinutes: randomDelayMinutes})
	}
	slot, at := findNextConfiguredScheduleSlotTime(now, loc, schedules, taken, randomDelayMinutes)
	return slot, at, suggested, nil
}

// QueuedDestination is the queue slot one destination of a post received.
type QueuedDestination struct {
	RenditionID     string `json:"variant_id" doc:"Destination variant ID"`
	SocialAccountID string `json:"social_account_id" doc:"Channel"`
	ScheduledAt     string `json:"scheduled_at" doc:"The channel's queue slot (ISO 8601)"`
}

// channelQueuePlan gives every unpublished destination of a draft its
// channel's next free slot. earliest is the post's own schedule.
type channelQueuePlan struct {
	destinations []QueuedDestination
	at           map[string]time.Time
	earliest     time.Time
}

// planChannelQueue leaves the destinations in keep, by rendition ID, at the
// times given there.
func (h *PublicationHandler) planChannelQueue(ctx context.Context, db bun.IDB, publication *models.Publication, keep map[string]time.Time) (channelQueuePlan, error) {
	var workspace models.Workspace
	if err := db.NewSelect().Model(&workspace).Where("id = ?", publication.WorkspaceID).Scan(ctx); err != nil {
		return channelQueuePlan{}, err
	}
	loc, err := time.LoadLocation(workspace.Timezone)
	if err != nil {
		loc = time.UTC
	}
	delay := workspace.RandomDelayMinutes
	if publication.RandomDelayExplicit {
		delay = publication.RandomDelayMinutes
	}
	var renditions []models.Rendition
	if err := db.NewSelect().Model(&renditions).
		Where("publication_id = ?", publication.ID).
		Where("status <> ?", models.RenditionStatusPublished).
		Order("position ASC", "id ASC").
		Scan(ctx); err != nil {
		return channelQueuePlan{}, err
	}
	if len(renditions) == 0 {
		return channelQueuePlan{}, huma.Error400BadRequest("Add a channel to this post before adding it to the queue.")
	}
	now := time.Now().In(loc)
	reserved := map[string][]time.Time{}
	plan := channelQueuePlan{at: map[string]time.Time{}}
	for _, rendition := range renditions {
		at := keep[rendition.ID]
		if at.IsZero() {
			_, at, _, err = loadChannelNextSlotExcluding(ctx, db, publication.WorkspaceID, rendition.SocialAccountID, publication.ID, now, loc, delay, reserved[rendition.SocialAccountID])
		}
		if err != nil {
			return channelQueuePlan{}, err
		}
		if at.IsZero() {
			return channelQueuePlan{}, huma.Error409Conflict("A channel of this post has no free queue slot in the next month. Add posting times to it first.")
		}
		reserved[rendition.SocialAccountID] = append(reserved[rendition.SocialAccountID], at)
		plan.at[rendition.ID] = at.UTC()
		plan.destinations = append(plan.destinations, QueuedDestination{RenditionID: rendition.ID, SocialAccountID: rendition.SocialAccountID, ScheduledAt: at.UTC().Format(time.RFC3339)})
		if plan.earliest.IsZero() || at.Before(plan.earliest) {
			plan.earliest = at.UTC()
		}
	}
	return plan, nil
}

// overrides turns the plan into destination times: a destination at the
// post's own time inherits it, the others keep their own.
func (plan channelQueuePlan) overrides() map[string]time.Time {
	out := make(map[string]time.Time, len(plan.at))
	for id, at := range plan.at {
		if at.Equal(plan.earliest) {
			out[id] = time.Time{}
		} else {
			out[id] = at
		}
	}
	return out
}

func (plan channelQueuePlan) sameTimes(other channelQueuePlan) bool {
	if len(plan.at) != len(other.at) {
		return false
	}
	for id, at := range plan.at {
		if !other.at[id].Equal(at) {
			return false
		}
	}
	return true
}

// applyScheduleOverridesTx writes destination times inside a Publication
// update, so its revision and changed domains include them.
func applyScheduleOverridesTx(ctx context.Context, tx bun.Tx, publicationID string, overrides map[string]time.Time) error {
	ids := make([]string, 0, len(overrides))
	for id := range overrides {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		query := tx.NewUpdate().Model((*models.Rendition)(nil)).
			Where("id = ? AND publication_id = ?", id, publicationID)
		if at := overrides[id]; at.IsZero() {
			query = query.Set("schedule_override = NULL")
		} else {
			query = query.Set("schedule_override = ?", at.UTC())
		}
		if _, err := query.Exec(ctx); err != nil {
			return fmt.Errorf("setting destination schedule: %w", err)
		}
	}
	return nil
}

type QueuePublicationInput struct {
	ID   string `path:"id" doc:"Post ID"`
	Body struct {
		ExpectedRevision int `json:"expected_revision" minimum:"1" doc:"Revision of the draft being queued"`
	}
}

type QueuePublicationOutput struct {
	Body struct {
		Post         PublicationResponse `json:"post" doc:"The scheduled post"`
		JobID        string              `json:"job_id,omitempty" doc:"Publishing job"`
		Destinations []QueuedDestination `json:"destinations" doc:"The queue slot each destination received"`
	}
}

// RegisterChannelQueueRoutes adds "add to queue" for drafts.
func (h *PublicationHandler) RegisterChannelQueueRoutes(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "queue-publication",
		Method:      http.MethodPost,
		Path:        publicationsPath + "/{id}/queue",
		Summary:     "Add a draft to the queue",
		Description: "Schedules every destination of a draft at its channel's next free posting slot. Channels without their own slots use the workspace default slots.",
		Tags:        []string{tagPublications},
		Middlewares: huma.Middlewares{middleware.AuthMiddleware(api, h.auth)},
		Errors:      []int{400, 403, 404, 409},
	}, func(ctx context.Context, input *QueuePublicationInput) (*QueuePublicationOutput, error) {
		userID := middleware.GetUserID(ctx)
		post, destinations, jobID, err := h.queuePublication(ctx, userID, input.ID, input.Body.ExpectedRevision)
		if err != nil {
			return nil, publicationMutationHTTPError(err, "failed to add the post to the queue")
		}
		out := &QueuePublicationOutput{}
		out.Body.Post, out.Body.JobID, out.Body.Destinations = post, jobID, destinations
		return out, nil
	})
}

// queuePublication schedules a draft at its channels' next free slots. The
// slots are placed again under the workspace lock, so two posts queued at
// once cannot take the same slot.
func (h *PublicationHandler) queuePublication(ctx context.Context, userID, publicationID string, expectedRevision int) (PublicationResponse, []QueuedDestination, string, error) {
	post, err := h.loadQueueableDraft(ctx, userID, publicationID)
	if err != nil {
		return PublicationResponse{}, nil, "", err
	}
	plan, prepared, err := h.prepareChannelQueue(ctx, userID, post, expectedRevision)
	if err != nil {
		return PublicationResponse{}, nil, "", err
	}
	result, err := h.commitChannelQueue(ctx, userID, post, plan, prepared)
	if err != nil {
		return PublicationResponse{}, nil, "", publicationApplicationError(err)
	}
	response, err := h.publicationApplication().Get(ctx, userID, post.ID)
	if err != nil {
		return PublicationResponse{}, nil, "", err
	}
	return response, plan.destinations, result.JobID, nil
}

func (h *PublicationHandler) loadQueueableDraft(ctx context.Context, userID, publicationID string) (*models.Publication, error) {
	post, err := h.loadPublication(ctx, publicationID, userID)
	if err != nil {
		return nil, err
	}
	if err := requireWorkspaceLevel(ctx, h.db, post.WorkspaceID, userID, workspaceaccess.LevelEdit); err != nil {
		return nil, err
	}
	if post.Status != models.PublicationStatusDraft {
		return nil, huma.Error409Conflict("Only drafts can be added to the queue.")
	}
	return post, nil
}

// prepareChannelQueue plans the slots and runs the checks scheduling needs
// before the transaction.
func (h *PublicationHandler) prepareChannelQueue(ctx context.Context, userID string, post *models.Publication, expectedRevision int) (channelQueuePlan, preparedPublicationUpdate, error) {
	plan, err := h.planChannelQueue(ctx, h.db, post, nil)
	if err != nil {
		return channelQueuePlan{}, preparedPublicationUpdate{}, err
	}
	commands := h.publicationApplication()
	if err := commands.validateForEnqueue(ctx, userID, post.ID); err != nil {
		return channelQueuePlan{}, preparedPublicationUpdate{}, err
	}
	if err := h.checkScheduledPublicationQuota(ctx, post.WorkspaceID, plan.earliest); err != nil {
		return channelQueuePlan{}, preparedPublicationUpdate{}, err
	}
	if err := h.checkPlanScheduling(ctx, post.WorkspaceID, post.ID, plan.earliest); err != nil {
		return channelQueuePlan{}, preparedPublicationUpdate{}, err
	}
	prepared, err := commands.prepareUpdate(ctx, userID, post.ID, PublicationUpdateBody{ExpectedRevision: expectedRevision, ScheduledAt: &plan.earliest})
	if err != nil {
		return channelQueuePlan{}, preparedPublicationUpdate{}, err
	}
	prepared.scheduleOverrides = plan.overrides()
	if err := commands.beforeQueueTransaction(ctx); err != nil {
		return channelQueuePlan{}, preparedPublicationUpdate{}, err
	}
	return plan, prepared, nil
}

// commitChannelQueue re-plans under the workspace lock, refuses a queue that
// changed meanwhile, then stores the schedule and creates the jobs.
func (h *PublicationHandler) commitChannelQueue(ctx context.Context, userID string, post *models.Publication, plan channelQueuePlan, prepared preparedPublicationUpdate) (publicationEnqueueResult, error) {
	commands := h.publicationApplication()
	var result publicationEnqueueResult
	err := h.db.RunInTx(ctx, &sql.TxOptions{}, func(ctx context.Context, tx bun.Tx) error {
		if err := lockOrganizationForPublicationMutationTx(ctx, tx, post.ID); err != nil {
			return err
		}
		if err := lockWorkspaceRow(ctx, tx, post.WorkspaceID); err != nil {
			return err
		}
		current, err := h.planChannelQueue(ctx, tx, post, nil)
		if err != nil {
			return err
		}
		if !current.sameTimes(plan) {
			return huma.Error409Conflict("The queue changed while this post was being added. Try again.")
		}
		updated, err := commands.updateTx(ctx, tx, userID, prepared)
		if err != nil {
			return err
		}
		result, err = h.queueScheduledPublicationTx(ctx, tx, post.ID, updated.Revision, providerreadiness.ExecutionIntentProduction)
		return err
	})
	return result, err
}
