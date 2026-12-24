package handlers

// PostMovo fork: Buffer's "Pause queue". Pausing a channel holds its
// scheduled posts (the publisher skips them); resuming gives every post whose
// time passed meanwhile the channel's next free slot, in the original order.
// Posts whose time is still ahead keep it.

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/api/middleware"
	"github.com/openpost/backend/internal/jobregistry"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/workspaceaccess"
)

// QueuePause is one paused channel.
type QueuePause struct {
	SocialAccountID string    `json:"social_account_id" bun:"social_account_id" doc:"Channel"`
	PausedAt        time.Time `json:"paused_at" bun:"paused_at" doc:"When the queue was paused"`
}

type ListQueuePausesInput struct {
	WorkspaceID string `query:"workspace_id" required:"true" doc:"Workspace ID"`
}

type ListQueuePausesOutput struct {
	Body struct {
		Items []QueuePause `json:"items" doc:"Channels whose queue is paused"`
	}
}

type ChannelQueueActionInput struct {
	AccountID string `path:"id" doc:"Channel (social account) ID"`
}

// ChannelQueueState is a channel's queue after pausing or resuming it.
type ChannelQueueState struct {
	SocialAccountID string     `json:"social_account_id" doc:"Channel"`
	Paused          bool       `json:"paused" doc:"Whether the queue is paused"`
	PausedAt        *time.Time `json:"paused_at,omitempty" doc:"When the queue was paused"`
	Moved           int        `json:"moved" doc:"Posts that resuming moved to new posting times"`
	NotMoved        int        `json:"not_moved" doc:"Overdue posts resuming could not move; reschedule them by hand"`
}

type ChannelQueueStateOutput struct {
	Body ChannelQueueState
}

// RegisterQueuePauseRoutes adds pausing and resuming a channel's queue.
func (h *PublicationHandler) RegisterQueuePauseRoutes(api huma.API) {
	auth := huma.Middlewares{middleware.AuthMiddleware(api, h.auth)}
	huma.Register(api, huma.Operation{
		OperationID: "list-queue-pauses", Method: http.MethodGet, Path: "/posting-schedules/queue-pauses",
		Summary: "List paused queues", Description: "Returns the workspace's channels whose queue is paused.",
		Tags: []string{tagPostingSchedules}, Middlewares: auth, Errors: []int{400, 403},
	}, h.listQueuePauses)
	huma.Register(api, huma.Operation{
		OperationID: "pause-channel-queue", Method: http.MethodPost, Path: "/accounts/{id}/queue/pause",
		Summary: "Pause a channel's queue", Description: "Holds the channel's scheduled posts until the queue resumes. Share now still publishes. Pausing a paused queue changes nothing.",
		Tags: []string{tagPostingSchedules}, Middlewares: auth, Errors: []int{403, 404},
	}, h.pauseChannelQueue)
	huma.Register(api, huma.Operation{
		OperationID: "resume-channel-queue", Method: http.MethodPost, Path: "/accounts/{id}/queue/resume",
		Summary:     "Resume a channel's queue",
		Description: "Resumes the channel's queue. Posts whose time passed while it was paused move to the channel's next free posting times in their original order; later posts keep their times.",
		Tags:        []string{tagPostingSchedules}, Middlewares: auth, Errors: []int{402, 403, 404},
	}, h.resumeChannelQueue)
}

func (h *PublicationHandler) listQueuePauses(ctx context.Context, input *ListQueuePausesInput) (*ListQueuePausesOutput, error) {
	if err := requireWorkspaceLevel(ctx, h.db, input.WorkspaceID, middleware.GetUserID(ctx), workspaceaccess.LevelRead); err != nil {
		return nil, err
	}
	out := &ListQueuePausesOutput{}
	out.Body.Items = []QueuePause{}
	err := h.db.NewSelect().Model((*models.ChannelQueuePause)(nil)).
		Column("social_account_id", "paused_at").
		Where("workspace_id = ?", input.WorkspaceID).
		Order("paused_at ASC").
		Scan(ctx, &out.Body.Items)
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to list paused queues")
	}
	return out, nil
}

// queueChannel loads a channel the user may edit posts for.
func (h *PublicationHandler) queueChannel(ctx context.Context, userID, accountID string) (models.SocialAccount, error) {
	var account models.SocialAccount
	err := h.db.NewSelect().Model(&account).Where("id = ?", accountID).Scan(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return account, huma.Error404NotFound("Channel not found.")
	}
	if err != nil {
		return account, huma.Error500InternalServerError("failed to load the channel")
	}
	if err := requireWorkspaceLevel(ctx, h.db, account.WorkspaceID, userID, workspaceaccess.LevelEdit); err != nil {
		return account, err
	}
	return account, nil
}

func (h *PublicationHandler) pauseChannelQueue(ctx context.Context, input *ChannelQueueActionInput) (*ChannelQueueStateOutput, error) {
	state, err := h.pauseQueue(ctx, middleware.GetUserID(ctx), input.AccountID)
	if err != nil {
		return nil, err
	}
	return &ChannelQueueStateOutput{Body: state}, nil
}

func (h *PublicationHandler) pauseQueue(ctx context.Context, userID, accountID string) (ChannelQueueState, error) {
	account, err := h.queueChannel(ctx, userID, accountID)
	if err != nil {
		return ChannelQueueState{}, err
	}
	pause := models.ChannelQueuePause{SocialAccountID: account.ID, WorkspaceID: account.WorkspaceID, PausedByID: userID, PausedAt: time.Now().UTC()}
	if _, err := h.db.NewInsert().Model(&pause).On("CONFLICT (social_account_id) DO NOTHING").Exec(ctx); err != nil {
		return ChannelQueueState{}, huma.Error500InternalServerError("failed to pause the queue")
	}
	if err := h.db.NewSelect().Model(&pause).WherePK().Scan(ctx); err != nil {
		return ChannelQueueState{}, huma.Error500InternalServerError("failed to pause the queue")
	}
	return ChannelQueueState{SocialAccountID: account.ID, Paused: true, PausedAt: &pause.PausedAt}, nil
}

func (h *PublicationHandler) resumeChannelQueue(ctx context.Context, input *ChannelQueueActionInput) (*ChannelQueueStateOutput, error) {
	state, err := h.resumeQueue(ctx, middleware.GetUserID(ctx), input.AccountID)
	if err != nil {
		return nil, err
	}
	return &ChannelQueueStateOutput{Body: state}, nil
}

func (h *PublicationHandler) resumeQueue(ctx context.Context, userID, accountID string) (ChannelQueueState, error) {
	account, err := h.queueChannel(ctx, userID, accountID)
	if err != nil {
		return ChannelQueueState{}, err
	}
	if err := h.requirePaidChannel(ctx, account); err != nil {
		return ChannelQueueState{}, err
	}
	if _, err := h.db.NewDelete().Model((*models.ChannelQueuePause)(nil)).Where("social_account_id = ?", account.ID).Exec(ctx); err != nil {
		return ChannelQueueState{}, huma.Error500InternalServerError("failed to resume the queue")
	}
	state := ChannelQueueState{SocialAccountID: account.ID}
	postIDs, err := h.overdueQueuedPosts(ctx, account.ID, time.Now().UTC())
	if err != nil {
		return state, huma.Error500InternalServerError("failed to load the paused posts")
	}
	for _, postID := range postIDs {
		if err := h.moveOverduePost(ctx, userID, postID); err != nil {
			log.Printf("[Queue] Could not move post %s after resuming channel %s: %v", postID, account.ID, err)
			state.NotMoved++
			continue
		}
		state.Moved++
	}
	return state, nil
}

// overdueQueuedPosts lists the posts with a destination waiting on the channel
// whose time has passed, ordered by that time. The post itself can already
// read failed or publishing because of another destination. A random delay can
// run a post before its time: held then, it has no job left and moves too.
func (h *PublicationHandler) overdueQueuedPosts(ctx context.Context, accountID string, now time.Time) ([]string, error) {
	var rows []struct {
		ID string    `bun:"id"`
		At time.Time `bun:"at"`
	}
	err := h.db.NewSelect().
		TableExpr("renditions AS r").
		Join("JOIN publications AS p ON p.id = r.publication_id").
		ColumnExpr("p.id").
		ColumnExpr("min(COALESCE(r.schedule_override, p.scheduled_at)) AS at").
		Where("r.social_account_id = ?", accountID).
		Where("r.status = ?", models.RenditionStatusScheduled).
		Where("p.status IN (?)", bun.List(append([]string{models.PublicationStatusScheduled}, waitingDestinationPostStatuses...))).
		WhereGroup(" AND ", func(query *bun.SelectQuery) *bun.SelectQuery {
			return query.Where("COALESCE(r.schedule_override, p.scheduled_at) <= ?", now).
				WhereOr("NOT EXISTS (?)", h.db.NewSelect().TableExpr("jobs AS j").ColumnExpr("1").
					Where("j.type = ? AND j.scope_id = p.id AND COALESCE(j.payload ->> 'action', '') = ''", jobTypePublishPublication).
					Where("j.status IN (?, ?)", jobregistry.StatusPending, jobregistry.StatusProcessing))
		}).
		Group("p.id").
		OrderExpr("at ASC, p.id ASC").
		Scan(ctx, &rows)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	ids := make([]string, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.ID)
	}
	return ids, nil
}

// moveOverduePost gives every destination of the post whose time has passed
// its channel's next free slot, and keeps the others' times. A destination on
// another channel that is still paused moves too, and waits again there.
func (h *PublicationHandler) moveOverduePost(ctx context.Context, userID, postID string) error {
	var post models.Publication
	if err := h.db.NewSelect().Model(&post).Where("id = ?", postID).Scan(ctx); err != nil {
		return err
	}
	plan, err := h.overduePlan(ctx, h.db, &post, time.Now().UTC())
	if err != nil {
		return err
	}
	if waitsBesideOthers(&post) {
		return h.moveWaitingDestinations(ctx, &post, post.Revision, plan.at)
	}
	_, err = h.applySchedulePlan(ctx, userID, &post, post.Revision, plan)
	return err
}

func (h *PublicationHandler) overduePlan(ctx context.Context, db bun.IDB, post *models.Publication, now time.Time) (channelQueuePlan, error) {
	var workspace models.Workspace
	if err := db.NewSelect().Model(&workspace).Where("id = ?", post.WorkspaceID).Scan(ctx); err != nil {
		return channelQueuePlan{}, err
	}
	loc, err := time.LoadLocation(workspace.Timezone)
	if err != nil {
		loc = time.UTC
	}
	delay := workspace.RandomDelayMinutes
	if post.RandomDelayExplicit {
		delay = post.RandomDelayMinutes
	}
	var renditions []models.Rendition
	query := db.NewSelect().Model(&renditions).
		Where("publication_id = ?", post.ID).
		Order("position ASC", "id ASC")
	if waitsBesideOthers(post) {
		query = query.Where("status = ?", models.RenditionStatusScheduled)
	} else {
		query = query.Where("status <> ?", models.RenditionStatusPublished)
	}
	if err := query.Scan(ctx); err != nil {
		return channelQueuePlan{}, err
	}
	plan := channelQueuePlan{at: map[string]time.Time{}}
	reserved := map[string][]time.Time{}
	for _, rendition := range renditions {
		at := post.ScheduledAt
		if !rendition.ScheduleOverride.IsZero() {
			at = rendition.ScheduleOverride
		}
		// The random delay counts from the post's own time, so a post that could
		// have run already needs a new one.
		earliest := at
		if rendition.ScheduleOverride.IsZero() {
			earliest = at.Add(-time.Duration(delay) * time.Minute)
		}
		if !earliest.After(now) {
			_, at, _, err = loadChannelNextSlotExcluding(ctx, db, post.WorkspaceID, rendition.SocialAccountID, post.ID, now.In(loc), loc, delay, reserved[rendition.SocialAccountID])
			if err != nil {
				return channelQueuePlan{}, err
			}
			if at.IsZero() {
				return channelQueuePlan{}, huma.Error409Conflict("The channel has no free posting time in the next month.")
			}
			reserved[rendition.SocialAccountID] = append(reserved[rendition.SocialAccountID], at)
		}
		plan.at[rendition.ID] = at.UTC()
		if plan.earliest.IsZero() || at.Before(plan.earliest) {
			plan.earliest = at.UTC()
		}
	}
	return plan, nil
}
