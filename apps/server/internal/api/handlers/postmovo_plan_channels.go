package handlers

import (
	"context"
	"errors"
	"maps"
	"net/http"
	"slices"

	"github.com/danielgtaylor/huma/v2"
	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/api/middleware"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/postmovoplans"
	"github.com/openpost/backend/internal/services/workspaceaccess"
)

// Which channels stay in use when the plan has fewer places than channels are
// connected. A person decides on those of the workspaces they administer.

type PlanChannel struct {
	ID              string `json:"id"`
	WorkspaceID     string `json:"workspace_id"`
	WorkspaceName   string `json:"workspace_name"`
	Platform        string `json:"platform"`
	Alias           string `json:"alias,omitempty"`
	DisplayName     string `json:"display_name,omitempty"`
	AccountUsername string `json:"account_username,omitempty"`
	AvatarURL       string `json:"account_avatar_url,omitempty"`
	Locked          bool   `json:"locked" doc:"The plan has no place for the channel: nothing is published to it"`
	Closed          bool   `json:"closed" doc:"The plan does not connect this network, so the channel cannot be chosen"`
}

type PlanChannelsOutput struct {
	Body struct {
		Places   int           `json:"places" doc:"How many of the channels stay in use. Exactly as many have to be chosen."`
		Channels []PlanChannel `json:"channels" doc:"The channels of every workspace of the organization the caller administers"`
	}
}

type ChoosePlanChannelsInput struct {
	ID   string `path:"id" doc:"Workspace ID"`
	Body struct {
		ChannelIDs []string `json:"channel_ids" minItems:"1" maxItems:"1000" doc:"The channels that stay in use"`
	}
}

func (h *PlansHandler) registerChannelRoutes(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "list-plan-channels", Method: http.MethodGet, Path: "/workspaces/{id}/plan/channels",
		Summary:     "List the channels to choose from",
		Description: "On a plan for fewer channels than are connected, some of them are locked. This lists the channels a workspace admin can choose from, and how many stay in use.",
		Tags:        []string{tagWorkspaces},
		Middlewares: huma.Middlewares{middleware.AuthMiddleware(api, h.auth)},
		Errors:      []int{403, 404, 409},
	}, h.channels)
	huma.Register(api, huma.Operation{
		OperationID: "choose-plan-channels", Method: http.MethodPut, Path: "/workspaces/{id}/plan/channels",
		Summary:     "Choose which channels stay in use",
		Description: "Keeps the channels in use and locks the others listed. Planned posts of a locked channel wait; those of one that is used again go on by themselves. Needs workspace admin access.",
		Tags:        []string{tagWorkspaces},
		Middlewares: huma.Middlewares{middleware.AuthMiddleware(api, h.auth)},
		Errors:      []int{403, 404, 409, 422},
	}, h.chooseChannels)
}

// administered returns the workspace's organization and which of its
// workspaces the caller administers.
func (h *PlansHandler) administered(ctx context.Context, workspaceID string) (organizationID string, workspaces map[string]string, err error) {
	userID := middleware.GetUserID(ctx)
	if err := requireWorkspaceLevel(ctx, h.db, workspaceID, userID, workspaceaccess.LevelAdminister); err != nil {
		return "", nil, err
	}
	if h.plans == nil {
		return "", nil, huma.Error409Conflict("this instance has no plans")
	}
	if organizationID, err = h.plans.OrganizationOfWorkspace(ctx, workspaceID); err != nil {
		return "", nil, planLoadError(err)
	}
	var rows []models.Workspace
	if err := h.db.NewSelect().Model(&rows).Column("id", "name").Where("organization_id = ?", organizationID).Scan(ctx); err != nil {
		return "", nil, huma.Error500InternalServerError("failed to load the workspaces")
	}
	workspaces = make(map[string]string, len(rows))
	for _, workspace := range rows {
		decision, err := workspaceDecision(ctx, h.db, workspace.ID, userID, workspaceaccess.LevelAdminister)
		if err != nil {
			return "", nil, huma.Error500InternalServerError("failed to load the workspaces")
		}
		if decision.Allowed {
			workspaces[workspace.ID] = workspace.Name
		}
	}
	return organizationID, workspaces, nil
}

func (h *PlansHandler) channels(ctx context.Context, input *WorkspacePlanInput) (*PlanChannelsOutput, error) {
	organizationID, workspaces, err := h.administered(ctx, input.ID)
	if err != nil {
		return nil, err
	}
	choice, err := h.plans.Choice(ctx, organizationID, slices.Collect(maps.Keys(workspaces)))
	if err != nil {
		return nil, planLoadError(err)
	}
	out := &PlanChannelsOutput{}
	out.Body.Places, out.Body.Channels = choice.Places, make([]PlanChannel, 0, len(choice.Channels))
	if len(choice.Channels) == 0 {
		return out, nil
	}
	ids := make([]string, 0, len(choice.Channels))
	for _, channel := range choice.Channels {
		ids = append(ids, channel.ID)
	}
	var rows []models.SocialAccount
	if err := h.db.NewSelect().Model(&rows).Column("id", "alias", "display_name", "account_username", "account_avatar_url").
		Where("id IN (?)", bun.List(ids)).Scan(ctx); err != nil {
		return nil, huma.Error500InternalServerError("failed to load channels")
	}
	accounts := make(map[string]models.SocialAccount, len(rows))
	for _, account := range rows {
		accounts[account.ID] = account
	}
	for _, channel := range choice.Channels {
		account := accounts[channel.ID]
		out.Body.Channels = append(out.Body.Channels, PlanChannel{
			ID: channel.ID, WorkspaceID: channel.WorkspaceID, WorkspaceName: workspaces[channel.WorkspaceID], Platform: channel.Platform,
			Alias: account.Alias, DisplayName: account.DisplayName, AccountUsername: account.AccountUsername, AvatarURL: account.AccountAvatarURL,
			Locked: channel.Locked, Closed: channel.Closed,
		})
	}
	return out, nil
}

func (h *PlansHandler) chooseChannels(ctx context.Context, input *ChoosePlanChannelsInput) (*PlanOutput, error) {
	organizationID, workspaces, err := h.administered(ctx, input.ID)
	if err != nil {
		return nil, err
	}
	switch err := h.plans.KeepChannels(ctx, organizationID, slices.Collect(maps.Keys(workspaces)), input.Body.ChannelIDs); {
	case errors.Is(err, postmovoplans.ErrNoChoice):
		return nil, huma.Error422UnprocessableEntity("Your channels or your plan changed in the meantime. Choose again.")
	case err != nil:
		return nil, huma.Error500InternalServerError("failed to save the channels")
	}
	standing, err := h.plans.Standing(ctx, organizationID)
	if err != nil {
		return nil, planLoadError(err)
	}
	return h.output(ctx, input.ID, middleware.GetUserID(ctx), standing)
}
