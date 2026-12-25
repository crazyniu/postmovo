package handlers

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/api/middleware"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/workspaceaccess"
)

const (
	mcpToolListTimes      = "list_posting_times"
	mcpToolSaveTimes      = "save_posting_times"
	mcpToolDeleteTime     = "delete_posting_time"
	mcpToolSetGoal        = "set_posting_goal"
	mcpToolRescheduleVars = "reschedule_variants"
	mcpClockLayout        = "15:04"
	mcpGoalWindow         = 7 * 24 * time.Hour
)

var mcpWeekdays = []string{"sunday", "monday", "tuesday", "wednesday", "thursday", "friday", "saturday"}

// mcpPostingTime is one weekly time of a queue.
type mcpPostingTime struct {
	TimeID    string `json:"time_id"`
	AccountID string `json:"account_id,omitempty" doc:"Channel that owns the time; absent for the workspace's default times"`
	Day       string `json:"day"`
	Time      string `json:"time" doc:"HH:MM in timezone"`
	Label     string `json:"label,omitempty"`
	Active    bool   `json:"active"`
}

type mcpPostingGoal struct {
	AccountID     string `json:"account_id"`
	WeeklyPosts   int    `json:"weekly_posts"`
	SentLast7Days int    `json:"sent_last_7_days"`
}

type mcpPostingTimes struct {
	Timezone string           `json:"timezone"`
	Owner    string           `json:"owner" enum:"channel,workspace" doc:"workspace: the default times, which every channel without its own times uses"`
	Times    []mcpPostingTime `json:"times"`
	Goals    []mcpPostingGoal `json:"goals" doc:"Weekly posting goals of the channels that have one"`
}

type mcpPostingTimesSaved struct {
	Times []mcpPostingTime `json:"times"`
}

type mcpVariantsRescheduled struct {
	PostID      string    `json:"post_id"`
	Status      string    `json:"status"`
	Revision    int       `json:"revision"`
	VariantIDs  []string  `json:"variant_ids"`
	ScheduledAt time.Time `json:"scheduled_at"`
}

func (h *MCPHandler) postingScheduleHandler() *PostingScheduleHandler {
	return NewPostingScheduleHandler(h.db, nil)
}

func mcpPostingTimeTools() []mcpPostMovoTool {
	return []mcpPostMovoTool{
		{
			name: mcpToolListTimes, title: "List posting times", mode: mcpOperationQuery,
			description: "Read the weekly times a queue publishes at, and the channels' weekly posting goals. With account_id, returns the times that channel uses: its own, or the workspace's default times while it has none. Use suggest_next_slot for the next free time and add_post_to_queue to fill one.",
			status:      mcpToolStatus{Invoking: "Loading posting times", Invoked: "Posting times loaded"},
			properties:  map[string]any{"account_id": mcpTextProperty("Channel ID from list_accounts. Leave out for the workspace's default times.")},
			output:      mcpAuthoringSchema[mcpPostingTimes],
			run:         (*MCPHandler).listMCPPostingTimes,
		},
		{
			name: mcpToolSaveTimes, title: "Save posting times", mode: mcpOperationExecute,
			description: "Add a weekly posting time on one or more days, or change one when time_id is given. Returns the saved times. A channel's first own time replaces the workspace's default times for that channel, so add every time it should have. Posts already queued keep their dates. Workspace admins only.",
			status:      mcpToolStatus{Invoking: "Saving posting times", Invoked: "Posting times saved"},
			properties: map[string]any{
				"time_id":    mcpTextProperty("Time to change, from list_posting_times. Leave out to add times."),
				"account_id": mcpTextProperty("Channel the new times belong to. Leave out for the workspace's default times. Not used with time_id."),
				"days":       map[string]any{"type": "array", "minItems": 1, "maxItems": 7, "items": map[string]any{"type": "string", "enum": mcpWeekdays}, "description": "Days of the week. Needed to add times; one day at most with time_id."},
				"time":       map[string]any{"type": "string", "description": "HH:MM, 24-hour, in the timezone list_posting_times returns. Needed to add times."},
				"label":      map[string]any{"type": "string", "maxLength": 100},
				"active":     map[string]any{"type": "boolean", "description": "False keeps the time but leaves it unused. Only with time_id."},
			},
			output: mcpAuthoringSchema[mcpPostingTimesSaved],
			run:    (*MCPHandler).saveMCPPostingTimes,
		},
		{
			name: mcpToolDeleteTime, title: "Delete posting time", mode: mcpOperationExecute,
			description: "Remove one weekly posting time. Posts already queued keep their dates. Returns the deleted ID. Needs confirm=true. Workspace admins only.",
			status:      mcpToolStatus{Invoking: "Deleting posting time", Invoked: "Posting time deleted"},
			properties:  map[string]any{"time_id": mcpTextProperty("Time ID from list_posting_times."), "confirm": mcpConfirmSchema("Must be true to delete the time.")},
			required:    []string{"time_id"},
			output:      mcpAuthoringSchema[mcpDeleted],
			run:         (*MCPHandler).deleteMCPPostingTime,
		},
		{
			name: mcpToolSetGoal, title: "Set posting goal", mode: mcpOperationExecute,
			description: "Set how many posts a channel should publish each week. 0 removes the goal. Returns the goal; it schedules nothing.",
			status:      mcpToolStatus{Invoking: "Saving posting goal", Invoked: "Posting goal saved"},
			properties: map[string]any{
				"account_id":   mcpTextProperty("Channel ID from list_accounts."),
				"weekly_posts": map[string]any{"type": "integer", "minimum": 0, "maximum": 100},
			},
			required: []string{"account_id", "weekly_posts"},
			output:   mcpAuthoringSchema[mcpGoalSaved],
			run:      (*MCPHandler).setMCPPostingGoal,
		},
		{
			name: mcpToolRescheduleVars, title: "Reschedule variants", mode: mcpOperationExecute,
			description: "Move only some channels of a scheduled post, or of a draft with a date, to a new time; the others keep theirs. Returns the post's new revision. To move the whole post, change scheduled_at with update_post.",
			status:      mcpToolStatus{Invoking: "Moving variants", Invoked: "Variants moved"},
			properties: map[string]any{
				"post_id":           mcpTextProperty("Post ID from list_posts."),
				"expected_revision": map[string]any{"type": "integer", "minimum": 1, "description": "Revision returned by get_post."},
				"variant_ids":       map[string]any{"type": "array", "minItems": 1, "maxItems": 100, "items": map[string]any{"type": "string"}, "description": "Variants to move, by the IDs in renditions of get_post with detail=full."},
				"scheduled_at":      map[string]any{"type": "string", "format": "date-time", "description": "New time, RFC3339 with offset, in the future."},
			},
			required: []string{"post_id", "expected_revision", "variant_ids", "scheduled_at"},
			output:   mcpAuthoringSchema[mcpVariantsRescheduled],
			run:      (*MCPHandler).rescheduleMCPVariants,
		},
	}
}

func (h *MCPHandler) listMCPPostingTimes(ctx context.Context, args map[string]any) (any, string, error) {
	input, err := mcpToolInput[struct {
		WorkspaceID string `json:"workspace_id"`
		AccountID   string `json:"account_id"`
	}](args)
	if err != nil {
		return nil, "", err
	}
	if input.AccountID != "" {
		if err := h.requireMCPChannel(ctx, input.WorkspaceID, input.AccountID); err != nil {
			return nil, "", err
		}
	}
	schedules := h.postingScheduleHandler()
	list := mcpPostingTimes{Owner: "workspace", Times: []mcpPostingTime{}, Goals: []mcpPostingGoal{}}
	slots, err := schedules.listSchedules(ctx, &ListPostingSchedulesInput{WorkspaceID: input.WorkspaceID, SocialAccountID: input.AccountID})
	if err != nil {
		return nil, "", err
	}
	if input.AccountID != "" {
		if len(slots.Body) > 0 {
			list.Owner = "channel"
		} else if slots, err = schedules.listSchedules(ctx, &ListPostingSchedulesInput{WorkspaceID: input.WorkspaceID}); err != nil {
			return nil, "", err
		}
	}
	for _, slot := range slots.Body {
		list.Times = append(list.Times, mcpPostingTimeFrom(slot))
	}
	if list.Timezone, err = h.mcpQueueTimezone(ctx, input.WorkspaceID, input.AccountID); err != nil {
		return nil, "", err
	}
	now := time.Now().UTC()
	goals, err := schedules.listPostingGoals(ctx, &ListPostingGoalsInput{
		WorkspaceID: input.WorkspaceID, From: now.Add(-mcpGoalWindow).Format(time.RFC3339), Before: now.Format(time.RFC3339),
	})
	if err != nil {
		return nil, "", err
	}
	for _, goal := range goals.Body.Items {
		if input.AccountID == "" || goal.SocialAccountID == input.AccountID {
			list.Goals = append(list.Goals, mcpPostingGoal{AccountID: goal.SocialAccountID, WeeklyPosts: goal.WeeklyPosts, SentLast7Days: goal.Sent})
		}
	}
	return list, fmt.Sprintf("%d weekly posting time(s), %s.", len(list.Times), list.Timezone), nil
}

func (h *MCPHandler) mcpQueueTimezone(ctx context.Context, workspaceID, accountID string) (string, error) {
	if accountID != "" {
		settings, err := h.postingScheduleHandler().getChannelQueueSettings(ctx, &GetChannelQueueSettingsInput{WorkspaceID: workspaceID, SocialAccountID: accountID})
		if err != nil {
			return "", err
		}
		return settings.Body.EffectiveTimezone, nil
	}
	var workspace models.Workspace
	if err := h.db.NewSelect().Model(&workspace).Column("timezone").Where("id = ?", workspaceID).Scan(ctx); err != nil {
		return "", huma.Error500InternalServerError("failed to load the workspace")
	}
	return cmp.Or(workspace.Timezone, "UTC"), nil
}

type mcpPostingTimesInput struct {
	WorkspaceID string   `json:"workspace_id"`
	TimeID      string   `json:"time_id"`
	AccountID   string   `json:"account_id"`
	Days        []string `json:"days"`
	Time        string   `json:"time"`
	Label       *string  `json:"label"`
	Active      *bool    `json:"active"`
}

func (h *MCPHandler) saveMCPPostingTimes(ctx context.Context, args map[string]any) (any, string, error) {
	input, err := mcpToolInput[mcpPostingTimesInput](args)
	if err != nil {
		return nil, "", err
	}
	days := make([]int, 0, len(input.Days))
	for _, name := range input.Days {
		day := slices.Index(mcpWeekdays, name)
		if day < 0 {
			return nil, "", huma.Error400BadRequest("days are written out in English, such as monday")
		}
		if !slices.Contains(days, day) {
			days = append(days, day)
		}
	}
	var clock *time.Time
	if input.Time != "" {
		parsed, err := time.Parse(mcpClockLayout, input.Time)
		if err != nil {
			return nil, "", huma.Error400BadRequest("time must be HH:MM, such as 09:30")
		}
		clock = &parsed
	}
	var saved mcpPostingTimesSaved
	if input.TimeID != "" {
		saved, err = h.changeMCPPostingTime(ctx, input, days, clock)
	} else {
		saved, err = h.addMCPPostingTimes(ctx, input, days, clock)
	}
	if err != nil {
		return nil, "", err
	}
	return saved, fmt.Sprintf("%d posting time(s) saved.", len(saved.Times)), nil
}

func (h *MCPHandler) changeMCPPostingTime(ctx context.Context, input mcpPostingTimesInput, days []int, clock *time.Time) (mcpPostingTimesSaved, error) {
	if len(days) > 1 {
		return mcpPostingTimesSaved{}, huma.Error400BadRequest("a time has one day; leave out time_id to add times on several days")
	}
	if err := h.requireMCPPostingTime(ctx, input.WorkspaceID, input.TimeID); err != nil {
		return mcpPostingTimesSaved{}, err
	}
	request := &UpdatePostingScheduleInput{PathID: input.TimeID}
	request.Body.Label, request.Body.IsActive = input.Label, input.Active
	if len(days) == 1 {
		request.Body.DayOfWeek = &days[0]
	}
	if clock != nil {
		hour, minute := clock.Hour(), clock.Minute()
		request.Body.UTCHour, request.Body.UTCMinute = &hour, &minute
	}
	out, err := h.postingScheduleHandler().updateSchedule(ctx, request)
	if err != nil {
		return mcpPostingTimesSaved{}, err
	}
	return mcpPostingTimesSaved{Times: []mcpPostingTime{mcpPostingTimeFrom(out.Body)}}, nil
}

// addMCPPostingTimes adds the time on every day or on none. A day that has it
// already is answered as it stands, so a repeated call adds nothing twice, and
// the lock keeps two calls at once from both finding the day free.
func (h *MCPHandler) addMCPPostingTimes(ctx context.Context, input mcpPostingTimesInput, days []int, clock *time.Time) (mcpPostingTimesSaved, error) {
	if len(days) == 0 || clock == nil {
		return mcpPostingTimesSaved{}, huma.Error400BadRequest("days and time are needed to add posting times")
	}
	if err := requireWorkspaceLevel(ctx, h.db, input.WorkspaceID, middleware.GetUserID(ctx), workspaceaccess.LevelAdminister); err != nil {
		return mcpPostingTimesSaved{}, err
	}
	if err := requireScheduleChannel(ctx, h.db, input.WorkspaceID, input.AccountID); err != nil {
		return mcpPostingTimesSaved{}, err
	}
	saved := mcpPostingTimesSaved{Times: make([]mcpPostingTime, 0, len(days))}
	err := h.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		if err := lockPostingTimes(ctx, tx, input.WorkspaceID); err != nil {
			return err
		}
		var present []models.PostingSchedule
		if err := scopePostingSchedules(tx.NewSelect().Model(&present).
			Where("workspace_id = ? AND utc_hour = ? AND utc_minute = ?", input.WorkspaceID, clock.Hour(), clock.Minute()), input.AccountID).
			Order("created_at ASC", "id ASC").Scan(ctx); err != nil {
			return err
		}
		for _, day := range days {
			held := slices.IndexFunc(present, func(slot models.PostingSchedule) bool { return slot.DayOfWeek == day })
			if held >= 0 {
				saved.Times = append(saved.Times, mcpPostingTimeFrom(postingScheduleResponseFromModel(present[held])))
				continue
			}
			slot := models.PostingSchedule{
				ID: uuid.NewString(), WorkspaceID: input.WorkspaceID, SocialAccountID: input.AccountID,
				DayOfWeek: day, UTCHour: clock.Hour(), UTCMinute: clock.Minute(), IsActive: true, CreatedAt: time.Now().UTC(),
			}
			if input.Label != nil {
				slot.Label = *input.Label
			}
			if _, err := tx.NewInsert().Model(&slot).Exec(ctx); err != nil {
				return err
			}
			saved.Times = append(saved.Times, mcpPostingTimeFrom(postingScheduleResponseFromModel(slot)))
		}
		return nil
	})
	if err != nil {
		return mcpPostingTimesSaved{}, huma.Error500InternalServerError("failed to save the posting times")
	}
	return saved, nil
}

func lockPostingTimes(ctx context.Context, tx bun.Tx, workspaceID string) error {
	_, err := tx.NewRaw("SELECT pg_advisory_xact_lock(hashtextextended(?, 0))", "posting-times:"+workspaceID).Exec(ctx)
	return err
}

func (h *MCPHandler) deleteMCPPostingTime(ctx context.Context, args map[string]any) (any, string, error) {
	input, err := mcpToolInput[struct {
		WorkspaceID string `json:"workspace_id"`
		TimeID      string `json:"time_id"`
		Confirm     bool   `json:"confirm"`
	}](args)
	if err != nil {
		return nil, "", err
	}
	if err := h.requireMCPPostingTime(ctx, input.WorkspaceID, input.TimeID); err != nil {
		return nil, "", err
	}
	if err := mcpRequireConfirmation(input.Confirm, "This removes the weekly time from the queue."); err != nil {
		return nil, "", err
	}
	if _, err := h.postingScheduleHandler().deleteSchedule(ctx, &DeletePostingScheduleInput{PathID: input.TimeID}); err != nil {
		return nil, "", err
	}
	return mcpDeleted{ID: input.TimeID, Deleted: true}, "Posting time deleted.", nil
}

func (h *MCPHandler) requireMCPPostingTime(ctx context.Context, workspaceID, timeID string) error {
	found, err := h.db.NewSelect().Model((*models.PostingSchedule)(nil)).
		Where("id = ? AND workspace_id = ?", timeID, workspaceID).Exists(ctx)
	if err != nil {
		return huma.Error500InternalServerError("failed to load the posting time")
	}
	if !found {
		return huma.Error404NotFound("posting time not found in this workspace")
	}
	return nil
}

func (h *MCPHandler) setMCPPostingGoal(ctx context.Context, args map[string]any) (any, string, error) {
	input, err := mcpToolInput[struct {
		WorkspaceID string `json:"workspace_id"`
		AccountID   string `json:"account_id"`
		WeeklyPosts int    `json:"weekly_posts"`
	}](args)
	if err != nil {
		return nil, "", err
	}
	if input.WeeklyPosts < 0 || input.WeeklyPosts > 100 {
		return nil, "", huma.Error400BadRequest("weekly_posts must be between 0 and 100")
	}
	if err := h.requireMCPChannel(ctx, input.WorkspaceID, input.AccountID); err != nil {
		return nil, "", err
	}
	request := &SetPostingGoalInput{AccountID: input.AccountID}
	request.Body.WeeklyPosts = input.WeeklyPosts
	out, err := h.postingScheduleHandler().setPostingGoal(ctx, request)
	if err != nil {
		return nil, "", err
	}
	return mcpGoalSaved{AccountID: out.Body.SocialAccountID, WeeklyPosts: out.Body.WeeklyPosts}, "Posting goal saved.", nil
}

type mcpGoalSaved struct {
	AccountID   string `json:"account_id"`
	WeeklyPosts int    `json:"weekly_posts"`
}

func (h *MCPHandler) rescheduleMCPVariants(ctx context.Context, args map[string]any) (any, string, error) {
	input, err := mcpToolInput[struct {
		WorkspaceID      string    `json:"workspace_id"`
		PostID           string    `json:"post_id"`
		ExpectedRevision int       `json:"expected_revision"`
		VariantIDs       []string  `json:"variant_ids"`
		ScheduledAt      time.Time `json:"scheduled_at"`
	}](args)
	if err != nil {
		return nil, "", err
	}
	if len(input.VariantIDs) == 0 {
		return nil, "", huma.Error400BadRequest("variant_ids needs at least one variant")
	}
	if err := h.requireMCPPost(ctx, input.WorkspaceID, input.PostID); err != nil {
		return nil, "", err
	}
	request := &RescheduleVariantInput{ID: input.PostID, VariantID: input.VariantIDs[0]}
	request.Body.ExpectedRevision, request.Body.ScheduledAt, request.Body.OtherVariantIDs = input.ExpectedRevision, input.ScheduledAt, input.VariantIDs[1:]
	out, err := h.publicationHandler().rescheduleVariantRoute(ctx, request)
	if err != nil {
		return nil, "", err
	}
	return mcpVariantsRescheduled{
		PostID: input.PostID, Status: out.Body.Status, Revision: out.Body.Revision,
		VariantIDs: input.VariantIDs, ScheduledAt: input.ScheduledAt.UTC(),
	}, "Moved to " + input.ScheduledAt.Format(time.RFC3339) + ".", nil
}

func mcpPostingTimeFrom(slot PostingScheduleResponse) mcpPostingTime {
	return mcpPostingTime{
		TimeID: slot.ID, AccountID: slot.SocialAccountID, Day: mcpWeekdays[slot.LocalDayOfWeek],
		Time: fmt.Sprintf("%02d:%02d", slot.LocalHour, slot.LocalMinute), Label: strings.TrimSpace(slot.Label), Active: slot.IsActive,
	}
}
