package handlers

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"github.com/openpost/backend/internal/api/middleware"
	analyticsservice "github.com/openpost/backend/internal/services/analytics"
	"github.com/uptrace/bun"
)

type AnalyticsHandler struct {
	db      *bun.DB
	auth    middleware.Authenticator
	service *analyticsservice.Service
}

func NewAnalyticsHandler(db *bun.DB, auth middleware.Authenticator, service *analyticsservice.Service) *AnalyticsHandler {
	return &AnalyticsHandler{db: db, auth: auth, service: service}
}

type GetAnalyticsOverviewInput struct {
	WorkspaceID string `query:"workspace_id" required:"true" doc:"Workspace ID"`
	Days        int    `query:"days" default:"30" doc:"Reporting window: 7, 30, 90, 180, 365 days, or 0 for all time. Custom dates override days."`
	From        string `query:"from" doc:"Inclusive start date (YYYY-MM-DD) in the Workspace timezone, supplied together with to"`
	To          string `query:"to" doc:"Inclusive end date (YYYY-MM-DD) in the Workspace timezone, supplied together with from"`
	AccountID   string `query:"account_id" doc:"Optional social account ID used to filter results and content totals"`
	AccountIDs  string `query:"account_ids" doc:"Optional comma-separated social account IDs, combined with account_id"`
	TagIDs      string `query:"tag_ids" doc:"Optional comma-separated tag IDs; keeps content whose post carries any of them"`
	Sort        string `query:"sort" default:"engagement" enum:"engagement,views,visibility,newest,likes,comments,engagement_rate" doc:"Stored result ordering"`
	Cursor      string `query:"cursor" doc:"Opaque source-bound content cursor"`
	Limit       int    `query:"limit" default:"50" minimum:"1" maximum:"100" doc:"Content results per page"`
}

type GetAnalyticsOverviewOutput struct {
	Body analyticsservice.Overview
}

type GetPublicationAnalyticsInput struct {
	ID          string `path:"id" doc:"Publication ID"`
	WorkspaceID string `query:"workspace_id" required:"true" doc:"Workspace ID"`
}

type GetPublicationAnalyticsOutput struct {
	Body analyticsservice.PostNumbers
}

type RefreshAnalyticsInput struct {
	Body struct {
		WorkspaceID   string `json:"workspace_id" required:"true" doc:"Workspace ID"`
		PublicationID string `json:"publication_id,omitempty" doc:"Ask only for this publication. Networks asked in the last minutes are left out."`
	}
}

type RefreshAnalyticsOutput struct {
	Body struct {
		Queued  int    `json:"queued"`
		Message string `json:"message"`
	}
}

func (h *AnalyticsHandler) RegisterRoutes(api huma.API) {
	h.registerExportRoute(api)
	h.registerInboxRoute(api)

	huma.Register(api, huma.Operation{
		OperationID: "get-analytics-overview",
		Method:      http.MethodGet,
		Path:        "/analytics",
		Summary:     "Get stored whole-account content analytics",
		Tags:        []string{tagAnalytics},
		Middlewares: huma.Middlewares{middleware.AuthMiddleware(api, h.auth)},
		Errors:      []int{400, 403, 500},
	}, h.getOverview)

	huma.Register(api, huma.Operation{
		OperationID: "get-publication-analytics",
		Method:      http.MethodGet,
		Path:        "/analytics/publications/{id}",
		Summary:     "Get the stored numbers of one post",
		Description: "Returns every destination the post went out on with its numbers, or the reason they are missing, and how its views grew. It reads what PostMovo already collected and never calls a network.",
		Tags:        []string{tagAnalytics},
		Middlewares: huma.Middlewares{middleware.AuthMiddleware(api, h.auth)},
		Errors:      []int{400, 403, 500},
	}, func(ctx context.Context, input *GetPublicationAnalyticsInput) (*GetPublicationAnalyticsOutput, error) {
		if err := h.requireWorkspaceAccess(ctx, input.WorkspaceID, false); err != nil {
			return nil, err
		}
		numbers, err := h.service.PostNumbers(ctx, input.WorkspaceID, input.ID)
		if err != nil {
			return nil, huma.Error500InternalServerError("failed to load analytics")
		}
		return &GetPublicationAnalyticsOutput{Body: numbers}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "refresh-analytics",
		Method:      http.MethodPost,
		Path:        "/analytics/refresh",
		Summary:     "Ask the networks for newer numbers",
		Description: "Asks for one post with publication_id, else for the whole workspace. The numbers are collected in the background.",
		Tags:        []string{tagAnalytics},
		Middlewares: huma.Middlewares{middleware.AuthMiddleware(api, h.auth)},
		Errors:      []int{400, 403, 500},
	}, h.refresh)
}

func (h *AnalyticsHandler) refresh(ctx context.Context, input *RefreshAnalyticsInput) (*RefreshAnalyticsOutput, error) {
	if err := h.requireWorkspaceAccess(ctx, input.Body.WorkspaceID, true); err != nil {
		return nil, err
	}
	var queued int
	var err error
	if input.Body.PublicationID != "" {
		queued, err = h.service.RefreshPost(ctx, input.Body.WorkspaceID, input.Body.PublicationID)
	} else {
		queued, err = h.service.RefreshWorkspace(ctx, input.Body.WorkspaceID)
	}
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to queue analytics refresh")
	}
	output := &RefreshAnalyticsOutput{}
	output.Body.Queued = queued
	output.Body.Message = "Analytics refresh queued."
	return output, nil
}

func (h *AnalyticsHandler) getOverview(ctx context.Context, input *GetAnalyticsOverviewInput) (*GetAnalyticsOverviewOutput, error) {
	if err := h.requireWorkspaceAccess(ctx, input.WorkspaceID, false); err != nil {
		return nil, err
	}
	if err := analyticsservice.ValidateRange(input.Days, input.From, input.To); err != nil {
		return nil, huma.Error400BadRequest(err.Error())
	}
	overview, err := h.service.OverviewWithOptions(ctx, input.WorkspaceID, input.Days, analyticsservice.OverviewOptions{
		From: input.From, To: input.To, AccountID: input.AccountID, AccountIDs: strings.Split(input.AccountIDs, ","),
		TagIDs: strings.Split(input.TagIDs, ","),
		Sort:   input.Sort,
		Cursor: input.Cursor,
		Limit:  input.Limit,
	})
	if errors.Is(err, analyticsservice.ErrInvalidRange) {
		return nil, huma.Error400BadRequest(err.Error())
	}
	if errors.Is(err, analyticsservice.ErrInvalidOverviewCursor) {
		return nil, huma.Error400BadRequest("invalid analytics cursor")
	}
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to load analytics")
	}
	return &GetAnalyticsOverviewOutput{Body: overview}, nil
}

func (h *AnalyticsHandler) requireWorkspaceAccess(ctx context.Context, workspaceID string, edit bool) error {
	if h.db == nil || h.service == nil {
		return huma.Error500InternalServerError("analytics service is unavailable")
	}
	return requireWorkspaceLevel(ctx, h.db, workspaceID, middleware.GetUserID(ctx), workspaceEditOrRead(edit))
}
