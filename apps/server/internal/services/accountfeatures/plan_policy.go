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

// Plans is the service that knows the workspaces' plans (PostMovo), for those
// who ask it more than whether a feature is allowed. It can be nil.
func (s *Service) Plans() any {
	policy, ok := s.planPolicy.(*EntitlementPlanPolicy)
	if !ok {
		return nil
	}
	return policy.Entitlements
}
