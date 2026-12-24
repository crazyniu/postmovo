package publisher

import (
	"context"
	"errors"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/disabledaccounts"
	"github.com/openpost/backend/internal/services/postmovoplans"
)

// planChannelLock is the part of PostMovo's plan service the publisher asks.
type planChannelLock interface {
	RequirePublishing(ctx context.Context, db bun.IDB, workspaceID string) error
	ChannelLocked(ctx context.Context, accountID string) (bool, error)
}

// startPlanDelivery marks the destination as publishing, unless the
// organization has no plan or its plan locks the channel (PostMovo: channels
// past the plan's count, X on the Free plan). A refused destination fails for
// billing, and can be retried after an upgrade. An organization whose owner is
// disabled posts nothing.
func (s *Service) startPlanDelivery(ctx context.Context, workspaceID string, rendition *models.Rendition) error {
	disabled, err := disabledaccounts.Workspace(ctx, s.db, workspaceID)
	if err != nil {
		return err
	}
	if disabled {
		return disabledaccounts.Error{}
	}
	if plans, ok := s.quota.(planChannelLock); ok {
		err := plans.RequirePublishing(ctx, s.db, workspaceID)
		if refusal := (*postmovoplans.PlanRequiredError)(nil); errors.As(err, &refusal) {
			return huma.NewError(http.StatusPaymentRequired, "a plan is needed to publish")
		}
		if err != nil {
			return err
		}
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
