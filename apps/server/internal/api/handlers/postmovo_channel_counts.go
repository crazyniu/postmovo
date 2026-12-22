package handlers

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/openpost/backend/internal/api/middleware"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/workspaceaccess"
)

// PostMovo, as Buffer: the sidebar shows how many posts wait in each
// channel's queue.

// ChannelQueueCount is the number of posts waiting in one channel's queue.
type ChannelQueueCount struct {
	SocialAccountID string `json:"social_account_id" bun:"social_account_id" doc:"Channel"`
	Queued          int    `json:"queued" bun:"queued" doc:"Scheduled posts that have not gone out yet"`
}

type ListChannelQueueCountsInput struct {
	WorkspaceID string `query:"workspace_id" required:"true" doc:"Workspace ID"`
}

type ListChannelQueueCountsOutput struct {
	Body struct {
		Items []ChannelQueueCount `json:"items" doc:"Channels with at least one queued post"`
	}
}

// RegisterChannelQueueCounts adds the per-channel queue count route.
func (h *PostingScheduleHandler) RegisterChannelQueueCounts(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "list-channel-queue-counts",
		Method:      http.MethodGet,
		Path:        "/posting-schedules/channel-queue-counts",
		Summary:     "Count each channel's queued posts",
		Description: "Returns how many posts are scheduled or going out on each channel of the workspace, as the Queue lists them.",
		Tags:        []string{tagPostingSchedules},
		Middlewares: huma.Middlewares{middleware.AuthMiddleware(api, h.auth)},
		Errors:      []int{400, 403},
	}, func(ctx context.Context, input *ListChannelQueueCountsInput) (*ListChannelQueueCountsOutput, error) {
		userID := middleware.GetUserID(ctx)
		if err := requireWorkspaceLevel(ctx, h.db, input.WorkspaceID, userID, workspaceaccess.LevelRead); err != nil {
			return nil, err
		}
		out := &ListChannelQueueCountsOutput{}
		out.Body.Items = []ChannelQueueCount{}
		err := h.db.NewSelect().
			TableExpr("renditions AS r").
			Join("JOIN publications AS p ON p.id = r.publication_id").
			ColumnExpr("r.social_account_id").
			ColumnExpr("count(*) AS queued").
			Where("p.workspace_id = ?", input.WorkspaceID).
			Where("r.status IN (?, ?)", models.RenditionStatusScheduled, models.RenditionStatusPublishing).
			Group("r.social_account_id").
			Order("r.social_account_id").
			Scan(ctx, &out.Body.Items)
		if err != nil {
			return nil, err
		}
		return out, nil
	})
}
