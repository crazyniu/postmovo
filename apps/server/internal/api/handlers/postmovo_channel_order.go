package handlers

// PostMovo fork: Buffer's channel order. Dragging a channel in the sidebar
// saves the workspace's whole order; every channel list follows it.

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/api/middleware"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/workspaceaccess"
)

// channelPositionOrder lists channels by their saved position, then the
// unplaced ones newest first. listWorkspaceAccounts applies it.
const channelPositionOrder = "(SELECT cp.position FROM channel_positions AS cp WHERE cp.social_account_id = ?TableAlias.id) ASC NULLS LAST"

type SetChannelOrderInput struct {
	Body struct {
		WorkspaceID string   `json:"workspace_id" minLength:"1" doc:"Workspace ID"`
		AccountIDs  []string `json:"account_ids" maxItems:"500" doc:"The workspace's channels in their new order"`
	}
}

type SetChannelOrderOutput struct {
	Body struct {
		AccountIDs []string `json:"account_ids" doc:"The saved order"`
	}
}

// SetChannelOrder registers saving the order of a workspace's channels.
func (h *OAuthHandler) SetChannelOrder(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "set-channel-order", Method: http.MethodPut, Path: "/accounts/order",
		Summary:     "Set the order of a workspace's channels",
		Description: "Saves the order channels list in. Channels left out follow the listed ones, newest first.",
		Tags:        []string{tagAccounts}, Errors: []int{403, 422},
		Middlewares: huma.Middlewares{middleware.AuthMiddleware(api, h.auth)},
	}, func(ctx context.Context, input *SetChannelOrderInput) (*SetChannelOrderOutput, error) {
		workspaceID := input.Body.WorkspaceID
		if err := requireWorkspaceLevel(ctx, h.db, workspaceID, middleware.GetUserID(ctx), workspaceaccess.LevelEdit); err != nil {
			return nil, err
		}
		seen := make(map[string]bool, len(input.Body.AccountIDs))
		for _, id := range input.Body.AccountIDs {
			if seen[id] {
				return nil, huma.Error422UnprocessableEntity("A channel appears twice in the order.")
			}
			seen[id] = true
		}
		positions := make([]models.ChannelPosition, 0, len(input.Body.AccountIDs))
		if len(input.Body.AccountIDs) > 0 {
			count, err := h.db.NewSelect().Model((*models.SocialAccount)(nil)).
				Where("workspace_id = ?", workspaceID).Where("id IN (?)", bun.List(input.Body.AccountIDs)).Count(ctx)
			if err != nil {
				return nil, huma.Error500InternalServerError("failed to load the channels")
			}
			if count != int64(len(input.Body.AccountIDs)) {
				return nil, huma.Error422UnprocessableEntity("The order names a channel outside this workspace.")
			}
			for index, id := range input.Body.AccountIDs {
				positions = append(positions, models.ChannelPosition{SocialAccountID: id, WorkspaceID: workspaceID, Position: index})
			}
		}
		err := h.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
			if _, err := tx.NewDelete().Model((*models.ChannelPosition)(nil)).Where("workspace_id = ?", workspaceID).Exec(ctx); err != nil {
				return err
			}
			if len(positions) == 0 {
				return nil
			}
			_, err := tx.NewInsert().Model(&positions).Exec(ctx)
			return err
		})
		if err != nil {
			return nil, huma.Error500InternalServerError("failed to save the channel order")
		}
		out := &SetChannelOrderOutput{}
		out.Body.AccountIDs = input.Body.AccountIDs
		if out.Body.AccountIDs == nil {
			out.Body.AccountIDs = []string{}
		}
		return out, nil
	})
}
