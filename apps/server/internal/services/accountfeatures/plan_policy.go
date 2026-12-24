package accountfeatures

import (
	"context"

	"github.com/openpost/backend/internal/services/entitlements"
	"github.com/uptrace/bun"
)

// EntitlementPlanPolicy asks the workspace's plan. Each feature has its own
// limit key, which is unlimited unless a plan sets it.
type EntitlementPlanPolicy struct {
	Entitlements entitlements.Service
	DB           bun.IDB
}

func (p *EntitlementPlanPolicy) Allowed(ctx context.Context, workspaceID, feature string) (bool, error) {
	if p.Entitlements == nil {
		return true, nil
	}
	request := entitlements.Request{WorkspaceID: workspaceID, Limit: entitlements.LimitFeatureEngagement, Amount: 1}
	if feature == FeatureAnalytics {
		request.Limit = entitlements.LimitFeatureAnalytics
	}
	if p.DB != nil {
		decision, err := entitlements.CheckWithDB(ctx, p.Entitlements, p.DB, request)
		return decision.Allowed && err == nil, err
	}
	decision, err := p.Entitlements.Check(ctx, request)
	return decision.Allowed && err == nil, err
}

func (p *EntitlementPlanPolicy) WithDB(db bun.IDB) PlanPolicy {
	return &EntitlementPlanPolicy{Entitlements: p.Entitlements, DB: db}
}

// publishingPlan is a plan service that knows workspaces without a plan.
type publishingPlan interface {
	RequirePublishing(ctx context.Context, db bun.IDB, workspaceID string) error
}

// RequirePublishing rejects sending anything to a network for a workspace
// whose organization has not picked a plan (PostMovo).
func (s *Service) RequirePublishing(ctx context.Context, db bun.IDB, workspaceID string) error {
	policy, ok := s.planPolicy.(*EntitlementPlanPolicy)
	if !ok {
		return nil
	}
	plans, ok := policy.Entitlements.(publishingPlan)
	if !ok {
		return nil
	}
	return plans.RequirePublishing(ctx, db, workspaceID)
}
