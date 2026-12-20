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

// startPlanDelivery marks the destination as publishing, unless the
// organization's plan locks its channel (PostMovo: channels past the plan's
// count, X on the Free plan). A locked destination fails for billing, and can
// be retried after an upgrade.
func (s *Service) startPlanDelivery(ctx context.Context, rendition *models.Rendition) error {
	if plans, ok := s.quota.(planChannelLock); ok {
		locked, err := plans.ChannelLocked(ctx, rendition.SocialAccountID)
		if err != nil {
			return err
		}
		if locked {
			return huma.NewError(http.StatusPaymentRequired, "this channel is locked on the current plan")
		}
	}
	return s.markDeliveryPublishing(ctx, (*models.Rendition)(nil), rendition.ID)
}
