package handlers

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/services/postmovoplans"
)

// Whether the organization's plan lets a post, a retry or a reply go out.
// Somebody without a plan prepares everything and picks one for the first post.

// problemPlanRequired is the code apps read to show the plans.
const problemPlanRequired = "plan_required"

// planRequired answers with the plans when the error asks for one. It is nil
// for every other error.
func planRequired(err error) error {
	if refusal := (*postmovoplans.PlanRequiredError)(nil); errors.As(err, &refusal) {
		return newProblem(http.StatusPaymentRequired, problemPlanRequired, refusal.Error())
	}
	return nil
}

// withPlanPage tells an assistant where the person behind it gets a plan, or
// more of one: in a chat there is nothing to press. A refusal for any other
// reason stays as it is.
func (h *MCPHandler) withPlanPage(refusal *mcpError, workspaceID string) *mcpError {
	switch refusal.Kind {
	case problemPlanRequired, problemXLinksRequired, problemPaymentRequired:
	default:
		return refusal
	}
	if h.publicURL == "" {
		return refusal
	}
	page := h.publicURL + "/settings?tab=plans"
	if workspaceID != "" {
		page += "&workspace_id=" + url.QueryEscape(workspaceID)
	}
	told := *refusal
	told.Message += " Plans and billing: " + page
	return &told
}

// replyRefusal answers a reply that can't go out: a person sends it on YouTube,
// or the organization has no plan or no room in it for X. It is nil for every
// other error.
func replyRefusal(err error) error {
	for _, refusal := range []error{planRequired(err), xPostsRefusal(err)} {
		if refusal != nil {
			return refusal
		}
	}
	return youTubeRefusal(err)
}

// requirePublishingPlan rejects sending anything for an organization without a
// plan. db is the transaction that queues what goes out.
func requirePublishingPlan(ctx context.Context, plans *postmovoplans.Service, db bun.IDB, workspaceID string) error {
	if plans == nil {
		return nil
	}
	err := plans.RequirePublishing(ctx, db, workspaceID)
	if refusal := planRequired(err); refusal != nil {
		return refusal
	}
	if err != nil {
		return huma.Error500InternalServerError("failed to check the plan")
	}
	return nil
}

func (h *PublicationHandler) requirePublishingPlan(ctx context.Context, db bun.IDB, workspaceID string) error {
	return requirePublishingPlan(ctx, planCounts(h.entitlement), db, workspaceID)
}

// checkPlanScheduling applies the plan to a publication about to be scheduled,
// before the transaction that does it.
func (h *PublicationHandler) checkPlanScheduling(ctx context.Context, workspaceID, publicationID string, at time.Time) error {
	if err := h.checkPlanSchedulingWithDB(ctx, h.db, workspaceID, publicationID, at); err != nil {
		return err
	}
	return h.checkXPosts(ctx, h.db, workspaceID, publicationID, at)
}

// checkPlanSchedulingWithDB answers whether the publication goes out at all, and
// applies the scheduled-post limits. A zero time means its stored one.
func (h *PublicationHandler) checkPlanSchedulingWithDB(ctx context.Context, db bun.IDB, workspaceID, publicationID string, at time.Time) error {
	plans := planCounts(h.entitlement)
	if plans == nil {
		return nil
	}
	if err := h.requirePublishingPlan(ctx, db, workspaceID); err != nil {
		return err
	}
	err := plans.CheckSchedulingWithDB(ctx, db, publicationID, at)
	if limit := (*postmovoplans.LimitError)(nil); errors.As(err, &limit) {
		return huma.NewError(http.StatusPaymentRequired, limit.Message)
	}
	if err != nil {
		return huma.Error500InternalServerError("failed to check the plan's scheduling limits")
	}
	return nil
}
