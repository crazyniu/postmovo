package handlers

// PostMovo fork: Buffer's weekly posting goal. A channel's goal is how many
// posts it should send each week; the channel page shows the posts sent in the
// current week against it.

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/openpost/backend/internal/api/middleware"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/workspaceaccess"
)

const maxPostingGoalRange = 8 * 24 * time.Hour

// PostingGoal is one channel's weekly goal and its posts sent in the range.
type PostingGoal struct {
	SocialAccountID string `json:"social_account_id" bun:"social_account_id" doc:"Channel"`
	WeeklyPosts     int    `json:"weekly_posts" bun:"weekly_posts" doc:"Posts the channel should send each week"`
	Sent            int    `json:"sent" bun:"sent" doc:"Posts the channel sent between from and before"`
}

type ListPostingGoalsInput struct {
	WorkspaceID string `query:"workspace_id" required:"true" doc:"Workspace ID"`
	From        string `query:"from" required:"true" doc:"Start of the week (ISO 8601, inclusive)"`
	Before      string `query:"before" required:"true" doc:"End of the week (ISO 8601, exclusive), at most eight days after the start"`
}

type ListPostingGoalsOutput struct {
	Body struct {
		Items []PostingGoal `json:"items" doc:"Channels with a posting goal"`
	}
}

type SetPostingGoalInput struct {
	AccountID string `path:"id" doc:"Channel (social account) ID"`
	Body      struct {
		WeeklyPosts int `json:"weekly_posts" minimum:"0" maximum:"100" doc:"Posts to send each week; 0 removes the goal"`
	}
}

type SetPostingGoalOutput struct {
	Body struct {
		SocialAccountID string `json:"social_account_id" doc:"Channel"`
		WeeklyPosts     int    `json:"weekly_posts" doc:"Posts to send each week; 0 when the channel has no goal"`
	}
}

// RegisterPostingGoals adds reading and setting channels' weekly posting goals.
func (h *PostingScheduleHandler) RegisterPostingGoals(api huma.API) {
	auth := huma.Middlewares{middleware.AuthMiddleware(api, h.auth)}
	huma.Register(api, huma.Operation{
		OperationID: "list-posting-goals", Method: http.MethodGet, Path: "/posting-schedules/posting-goals",
		Summary:     "List channels' posting goals",
		Description: "Returns each channel's weekly posting goal with the posts it sent in the given week.",
		Tags:        []string{tagPostingSchedules}, Middlewares: auth, Errors: []int{400, 403},
	}, h.listPostingGoals)
	huma.Register(api, huma.Operation{
		OperationID: "set-posting-goal", Method: http.MethodPut, Path: "/accounts/{id}/posting-goal",
		Summary:     "Set a channel's posting goal",
		Description: "Sets how many posts the channel should send each week. 0 removes the goal.",
		Tags:        []string{tagPostingSchedules}, Middlewares: auth, Errors: []int{403, 404, 422},
	}, h.setPostingGoal)
}

func (h *PostingScheduleHandler) listPostingGoals(ctx context.Context, input *ListPostingGoalsInput) (*ListPostingGoalsOutput, error) {
	if err := requireWorkspaceLevel(ctx, h.db, input.WorkspaceID, middleware.GetUserID(ctx), workspaceaccess.LevelRead); err != nil {
		return nil, err
	}
	from, err := time.Parse(time.RFC3339, input.From)
	if err != nil {
		return nil, huma.Error400BadRequest("from must be an ISO 8601 time")
	}
	before, err := time.Parse(time.RFC3339, input.Before)
	if err != nil {
		return nil, huma.Error400BadRequest("before must be an ISO 8601 time")
	}
	if !before.After(from) || before.Sub(from) > maxPostingGoalRange {
		return nil, huma.Error400BadRequest("before must be after from and at most eight days later")
	}
	out := &ListPostingGoalsOutput{}
	out.Body.Items = []PostingGoal{}
	// A post counts on the week it went out, as the calendar shows it.
	sent := h.db.NewSelect().
		TableExpr("renditions AS r").
		Join("JOIN publications AS p ON p.id = r.publication_id").
		ColumnExpr("count(*)").
		Where("r.social_account_id = g.social_account_id").
		Where("r.status = ?", models.RenditionStatusPublished).
		Where("COALESCE(p.actual_run_at, r.schedule_override, p.scheduled_at, r.updated_at) >= ?", from).
		Where("COALESCE(p.actual_run_at, r.schedule_override, p.scheduled_at, r.updated_at) < ?", before)
	err = h.db.NewSelect().
		TableExpr("channel_posting_goals AS g").
		ColumnExpr("g.social_account_id, g.weekly_posts").
		ColumnExpr("(?) AS sent", sent).
		Where("g.workspace_id = ?", input.WorkspaceID).
		Order("g.social_account_id").
		Scan(ctx, &out.Body.Items)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, huma.Error500InternalServerError("failed to list posting goals")
	}
	return out, nil
}

func (h *PostingScheduleHandler) setPostingGoal(ctx context.Context, input *SetPostingGoalInput) (*SetPostingGoalOutput, error) {
	userID := middleware.GetUserID(ctx)
	var account models.SocialAccount
	err := h.db.NewSelect().Model(&account).Where("id = ?", input.AccountID).Scan(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, huma.Error404NotFound("Channel not found.")
	}
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to load the channel")
	}
	if err := requireWorkspaceLevel(ctx, h.db, account.WorkspaceID, userID, workspaceaccess.LevelEdit); err != nil {
		return nil, err
	}
	out := &SetPostingGoalOutput{}
	out.Body.SocialAccountID = account.ID
	if input.Body.WeeklyPosts == 0 {
		if _, err := h.db.NewDelete().Model((*models.ChannelPostingGoal)(nil)).Where("social_account_id = ?", account.ID).Exec(ctx); err != nil {
			return nil, huma.Error500InternalServerError("failed to remove the posting goal")
		}
		return out, nil
	}
	goal := models.ChannelPostingGoal{
		SocialAccountID: account.ID, WorkspaceID: account.WorkspaceID,
		WeeklyPosts: input.Body.WeeklyPosts, UpdatedByID: userID, UpdatedAt: time.Now().UTC(),
	}
	if _, err := h.db.NewInsert().Model(&goal).
		On("CONFLICT (social_account_id) DO UPDATE").
		Set("weekly_posts = EXCLUDED.weekly_posts, updated_by_id = EXCLUDED.updated_by_id, updated_at = EXCLUDED.updated_at").
		Exec(ctx); err != nil {
		return nil, huma.Error500InternalServerError("failed to save the posting goal")
	}
	out.Body.WeeklyPosts = goal.WeeklyPosts
	return out, nil
}
