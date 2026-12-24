package publisher

import (
	"context"

	"github.com/openpost/backend/internal/capabilities"
	"github.com/openpost/backend/internal/platform"
	"github.com/openpost/backend/internal/providerlimits"
)

// xPostCounter is the part of PostMovo's plan service that counts posts on X.
type xPostCounter interface {
	TakeXPost(ctx context.Context, workspaceID, operationID, link string) error
	SettleXPost(ctx context.Context, operationID string) error
}

func (s *Service) xPostCounter(scope providerWriteScope) xPostCounter {
	if scope.providerKey != capabilities.ProviderX {
		return nil
	}
	plans, _ := s.quota.(xPostCounter)
	return plans
}

// takeXPost counts a post, a part of a thread or a reply against the plan right
// before it goes to X, or refuses it.
func (s *Service) takeXPost(ctx context.Context, scope providerWriteScope, req *platform.PublishRequest) error {
	plans := s.xPostCounter(scope)
	if plans == nil {
		return nil
	}
	link := providerlimits.XLink(platform.ContentWithSettingURL(req.Content, req.Settings))
	return plans.TakeXPost(ctx, scope.publication.WorkspaceID, scope.operationID, link)
}

// settleXPost gives a post back that X did not take.
func (s *Service) settleXPost(ctx context.Context, scope providerWriteScope) error {
	plans := s.xPostCounter(scope)
	if plans == nil {
		return nil
	}
	return plans.SettleXPost(ctx, scope.operationID)
}
