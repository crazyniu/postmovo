package handlers

import (
	"context"
	"net/http"
	"sort"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/api/middleware"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/workspaceaccess"
)

// PostMovo, as Buffer: the queue and the calendar show each channel's free
// posting slots between its queued posts, so a post can be added to one.

const maxFreeSlotRange = 42 * 24 * time.Hour

// ChannelFreeSlot is one free posting slot in a channel's queue.
type ChannelFreeSlot struct {
	SocialAccountID string `json:"social_account_id" doc:"Channel"`
	At              string `json:"at" doc:"Slot time (ISO 8601, UTC)"`
}

type ListChannelFreeSlotsInput struct {
	WorkspaceID   string `query:"workspace_id" required:"true" doc:"Workspace ID"`
	From          string `query:"from" required:"true" doc:"Start of the range (ISO 8601); past slots are never free"`
	To            string `query:"to" required:"true" doc:"End of the range (ISO 8601), at most six weeks after the start"`
	AccountIDs    string `query:"account_ids" doc:"Comma-separated channel IDs; every channel without it"`
	PerChannel    int    `query:"per_channel" minimum:"1" doc:"Only this many slots of each channel, the earliest ones"`
	PublicationID string `query:"publication_id" doc:"A post that looks for a new time: its own times count as free"`
}

// freeSlotSearch says which free slots to list.
type freeSlotSearch struct {
	from, to           time.Time
	accountIDs         []string // every channel when empty
	perChannel         int      // every slot when zero
	exceptPost         string   // its times count as free
	now                time.Time
	randomDelayMinutes int // how far the post may move from its slot, either way
}

type ListChannelFreeSlotsOutput struct {
	Body struct {
		Items []ChannelFreeSlot `json:"items" doc:"Free slots in time order"`
	}
}

// RegisterChannelFreeSlots adds the route that lists channels' free slots.
func (h *PostingScheduleHandler) RegisterChannelFreeSlots(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "list-channel-free-slots",
		Method:      http.MethodGet,
		Path:        "/posting-schedules/channel-free-slots",
		Summary:     "List channels' free posting slots",
		Description: "Returns every channel's posting slots in the range that no queued post has taken yet, read in each channel's time zone.",
		Tags:        []string{tagPostingSchedules},
		Middlewares: huma.Middlewares{middleware.AuthMiddleware(api, h.auth)},
		Errors:      []int{400, 403},
	}, func(ctx context.Context, input *ListChannelFreeSlotsInput) (*ListChannelFreeSlotsOutput, error) {
		userID := middleware.GetUserID(ctx)
		if err := requireWorkspaceLevel(ctx, h.db, input.WorkspaceID, userID, workspaceaccess.LevelRead); err != nil {
			return nil, err
		}
		from, to, err := freeSlotRange(input.From, input.To)
		if err != nil {
			return nil, err
		}
		items, err := h.channelFreeSlots(ctx, input.WorkspaceID, freeSlotSearch{
			from: from, to: to, accountIDs: splitList(input.AccountIDs), perChannel: input.PerChannel, exceptPost: input.PublicationID,
		}, time.Now())
		if err != nil {
			return nil, err
		}
		out := &ListChannelFreeSlotsOutput{}
		out.Body.Items = items
		return out, nil
	})
}

func freeSlotRange(fromText, toText string) (time.Time, time.Time, error) {
	from, err := time.Parse(time.RFC3339, fromText)
	if err != nil {
		return time.Time{}, time.Time{}, huma.Error400BadRequest("from must be an ISO 8601 time")
	}
	to, err := time.Parse(time.RFC3339, toText)
	if err != nil {
		return time.Time{}, time.Time{}, huma.Error400BadRequest("to must be an ISO 8601 time")
	}
	if !to.After(from) || to.Sub(from) > maxFreeSlotRange {
		return time.Time{}, time.Time{}, huma.Error400BadRequest("to must be after from and at most six weeks later")
	}
	return from, to, nil
}

func (h *PostingScheduleHandler) channelFreeSlots(ctx context.Context, workspaceID string, search freeSlotSearch, now time.Time) ([]ChannelFreeSlot, error) {
	var workspace models.Workspace
	if err := h.db.NewSelect().Model(&workspace).Where("id = ?", workspaceID).Scan(ctx); err != nil {
		return nil, err
	}
	search.now = now
	search.randomDelayMinutes = workspace.RandomDelayMinutes
	if search.exceptPost != "" {
		// A saved post may choose a delay of its own, including zero. Do not
		// read another workspace's post while selecting these free times.
		var posts []models.Publication
		if err := h.db.NewSelect().Model(&posts).Column("random_delay_minutes", "random_delay_explicit").
			Where("id = ? AND workspace_id = ?", search.exceptPost, workspaceID).Limit(1).Scan(ctx); err != nil {
			return nil, err
		}
		if len(posts) > 0 && posts[0].RandomDelayExplicit {
			search.randomDelayMinutes = posts[0].RandomDelayMinutes
		}
	}
	workspaceLoc, err := time.LoadLocation(workspace.Timezone)
	if err != nil {
		workspaceLoc = time.UTC
	}
	var channels []models.SocialAccount
	query := h.db.NewSelect().Model(&channels).
		Where("workspace_id = ?", workspaceID).
		Where("is_active = ?", true)
	if len(search.accountIDs) > 0 {
		query = query.Where("id IN (?)", bun.List(search.accountIDs))
	}
	if err := query.Scan(ctx); err != nil {
		return nil, err
	}
	if search.from.Before(now) {
		search.from = now
	}
	items := []ChannelFreeSlot{}
	for _, channel := range channels {
		slots, err := freeSlotsForChannel(ctx, h, workspaceID, channel.ID, search, workspaceLoc)
		if err != nil {
			return nil, err
		}
		for _, at := range slots {
			items = append(items, ChannelFreeSlot{SocialAccountID: channel.ID, At: at.UTC().Format(time.RFC3339)})
		}
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].At < items[j].At })
	return items, nil
}

// freeSlotsForChannel lists the channel's slots after the start of the search
// and up to its end that no queued post of the channel has taken.
func freeSlotsForChannel(ctx context.Context, h *PostingScheduleHandler, workspaceID, socialAccountID string, search freeSlotSearch, fallback *time.Location) ([]time.Time, error) {
	schedules, _, err := channelPostingSchedules(ctx, h.db, workspaceID, socialAccountID)
	if err != nil {
		return nil, err
	}
	loc, err := channelLocation(ctx, h.db, socialAccountID, fallback)
	if err != nil {
		return nil, err
	}
	taken, err := channelQueuedTimes(ctx, h.db, workspaceID, socialAccountID, search.exceptPost, search.from)
	if err != nil {
		return nil, err
	}
	var free []time.Time
	start := search.from.In(loc)
	day := time.Date(start.Year(), start.Month(), start.Day(), 0, 0, 0, 0, loc)
	for ; !day.After(search.to); day = day.AddDate(0, 0, 1) {
		for _, schedule := range schedules {
			if schedule.DayOfWeek != int(day.Weekday()) {
				continue
			}
			at := time.Date(day.Year(), day.Month(), day.Day(), schedule.UTCHour, schedule.UTCMinute, 0, 0, loc)
			if !at.After(search.from) || at.After(search.to) ||
				!at.Add(-time.Duration(max(search.randomDelayMinutes, 0))*time.Minute).After(search.now) ||
				isSlotOccupied(taken, at, search.randomDelayMinutes) {
				continue
			}
			free = append(free, at)
		}
	}
	sort.Slice(free, func(i, j int) bool { return free[i].Before(free[j]) })
	if search.perChannel > 0 && len(free) > search.perChannel {
		free = free[:search.perChannel]
	}
	return free, nil
}

// FreeSlotCounter counts a workspace's free posting slots for its evening
// reminder.
func FreeSlotCounter(db *bun.DB) func(ctx context.Context, workspaceID string, from, to time.Time) (int, error) {
	schedules := &PostingScheduleHandler{db: db}
	return func(ctx context.Context, workspaceID string, from, to time.Time) (int, error) {
		slots, err := schedules.channelFreeSlots(ctx, workspaceID, freeSlotSearch{from: from, to: to}, time.Now())
		return len(slots), err
	}
}
