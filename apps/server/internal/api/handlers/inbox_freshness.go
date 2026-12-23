package handlers

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/openpost/backend/internal/api/middleware"
	"github.com/openpost/backend/internal/services/engagement"
)

func (h *EngagementHandler) registerInboxFreshnessRoutes(api huma.API) {
	huma.Register(api, huma.Operation{OperationID: "get-engagement-item", Method: http.MethodGet, Path: "/engagement/{item_id}", Summary: "Read a stored comment and its known parent chain", Tags: []string{tagEngagement}, Middlewares: huma.Middlewares{middleware.AuthMiddleware(api, h.auth)}}, h.engagementDetail)
	huma.Register(api, huma.Operation{OperationID: "inbox-summary", Method: http.MethodGet, Path: "/inbox/summary", Summary: "Read the Workspace unread comment count", Tags: []string{tagEngagement}, Middlewares: huma.Middlewares{middleware.AuthMiddleware(api, h.auth)}}, h.inboxSummary)
}

type InboxSummaryInput struct {
	WorkspaceID string `query:"workspace_id" required:"true"`
}
type InboxSummaryOutput struct{ Body engagement.InboxSummary }

func (h *EngagementHandler) inboxSummary(ctx context.Context, input *InboxSummaryInput) (*InboxSummaryOutput, error) {
	if h.engagement == nil {
		return nil, huma.Error503ServiceUnavailable("engagement service is unavailable")
	}
	summary, err := h.engagement.InboxSummary(ctx, engagementActor(ctx), input.WorkspaceID)
	if err != nil {
		return nil, engagementHTTPError(err, "could not load unread totals")
	}
	return &InboxSummaryOutput{Body: summary}, nil
}

type EngagementDetailInput struct {
	ItemID      string `path:"item_id"`
	WorkspaceID string `query:"workspace_id" required:"true"`
}
type EngagementDetailOutput struct{ Body engagement.EngagementDetail }

func (h *EngagementHandler) engagementDetail(ctx context.Context, input *EngagementDetailInput) (*EngagementDetailOutput, error) {
	if h.engagement == nil {
		return nil, huma.Error503ServiceUnavailable("engagement service is unavailable")
	}
	detail, err := h.engagement.GetEngagement(ctx, engagementActor(ctx), input.WorkspaceID, input.ItemID)
	if err != nil {
		return nil, engagementHTTPError(err, "could not load comment")
	}
	return &EngagementDetailOutput{Body: detail}, nil
}
