package publisher

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/openpost/backend/internal/models"
)

// planChannelLock is the part of PostMovo's plan service the publisher asks.
type planChannelLock interface {
	ChannelLocked(ctx context.Context, accountID string) (bool, error)
}

// lockedByPlan fails a destination whose channel the organization's plan
// locks (PostMovo: channels past the plan's count, X on the Free plan). The
// post shows as failed for billing, and can be retried after an upgrade.
func (s *Service) lockedByPlan(ctx context.Context, rendition *models.Rendition) error {
	plans, ok := s.quota.(planChannelLock)
	if !ok {
		return nil
	}
	locked, err := plans.ChannelLocked(ctx, rendition.SocialAccountID)
	if err != nil {
		return err
	}
	if locked {
		return huma.NewError(http.StatusPaymentRequired, "this channel is locked on the current plan")
	}
	return nil
}
