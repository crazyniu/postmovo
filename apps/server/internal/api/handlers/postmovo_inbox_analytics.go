package handlers

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/openpost/backend/internal/api/middleware"
	analyticsservice "github.com/openpost/backend/internal/services/analytics"
)

// PostMovo fork: the numbers of the Inbox part of the Analytics page.

type GetInboxAnalyticsInput struct {
	WorkspaceID string `query:"workspace_id" required:"true" doc:"Workspace ID"`
	Days        int    `query:"days" default:"30" doc:"Reporting window: 7, 30, 90, 365 days, or 0 for all time. Custom dates override days."`
	From        string `query:"from" doc:"Inclusive start date (YYYY-MM-DD) in the Workspace timezone, supplied together with to"`
	To          string `query:"to" doc:"Inclusive end date (YYYY-MM-DD) in the Workspace timezone, supplied together with from"`
	AccountIDs  string `query:"account_ids" doc:"Optional comma-separated social account IDs"`
}

type GetInboxAnalyticsOutput struct {
	Body analyticsservice.InboxAnalytics
}

func (h *AnalyticsHandler) registerInboxRoute(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "get-inbox-analytics",
		Method:      http.MethodGet,
		Path:        "/analytics/inbox",
		Summary:     "Get how comments were answered",
		Description: "Returns the comments received in a period, how many were replied to or marked answered, and how long replies took, in total, by day and by network. It reads the comments PostMovo already collected and never calls a network.",
		Tags:        []string{tagAnalytics},
		Middlewares: huma.Middlewares{middleware.AuthMiddleware(api, h.auth)},
		Errors:      []int{400, 403, 500},
	}, h.getInboxAnalytics)
}

func (h *AnalyticsHandler) getInboxAnalytics(ctx context.Context, input *GetInboxAnalyticsInput) (*GetInboxAnalyticsOutput, error) {
	if err := h.requireWorkspaceAccess(ctx, input.WorkspaceID, false); err != nil {
		return nil, err
	}
	inbox, err := h.service.Inbox(ctx, input.WorkspaceID, analyticsservice.InboxOptions{
		Days: input.Days, From: input.From, To: input.To, AccountIDs: strings.Split(input.AccountIDs, ","),
	})
	if errors.Is(err, analyticsservice.ErrInvalidRange) {
		return nil, huma.Error400BadRequest(err.Error())
	}
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to load analytics")
	}
	return &GetInboxAnalyticsOutput{Body: inbox}, nil
}
