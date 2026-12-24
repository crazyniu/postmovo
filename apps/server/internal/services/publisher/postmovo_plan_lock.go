package publisher

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/disabledaccounts"
)

// planChannels is the part of PostMovo's plan service the publisher asks: a
// channel is paid for when its organization has a plan that does not lock it.
type planChannels interface {
	ChannelPaid(ctx context.Context, accountID string) (bool, error)
}

func (s *Service) channelPaid(ctx context.Context, accountID string) (bool, error) {
	plans, ok := s.quota.(planChannels)
	if !ok {
		return true, nil
	}
	return plans.ChannelPaid(ctx, accountID)
}

// waitsForPlan reports whether a planned post waits because nothing pays for
// its channel any more. It pauses the channel's queue without a person's name,
// so the post stays scheduled and goes on when a plan covers the channel again
// (postmovoplanwatch) or somebody resumes the queue. A post shared now fails
// instead, and so does one that failed before and is tried again.
func (s *Service) waitsForPlan(ctx context.Context, workspaceID string, rendition *models.Rendition, receipt *models.PublicationAuthorization) (bool, error) {
	if rendition.Status != models.RenditionStatusScheduled || sharedNow(receipt) {
		return false, nil
	}
	paid, err := s.channelPaid(ctx, rendition.SocialAccountID)
	if err != nil || paid {
		return false, err
	}
	log.Printf("[Publisher] Holding rendition %s: no plan pays for its channel", rendition.ID)
	return true, s.fencedTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		_, err := tx.NewInsert().Model(&models.ChannelQueuePause{
			SocialAccountID: rendition.SocialAccountID, WorkspaceID: workspaceID, PausedAt: time.Now().UTC(),
		}).On("CONFLICT (social_account_id) DO NOTHING").Exec(ctx)
		return err
	})
}

// startPlanDelivery marks the destination as publishing, unless nothing pays
// for its channel. A refused destination fails for billing, and can be retried
// with a plan. What the network has begun to take in is finished. An
// organization whose owner is disabled posts nothing.
func (s *Service) startPlanDelivery(ctx context.Context, workspaceID string, rendition *models.Rendition) error {
	disabled, err := disabledaccounts.Workspace(ctx, s.db, workspaceID)
	if err != nil {
		return err
	}
	if disabled {
		return disabledaccounts.Error{}
	}
	if rendition.Status != models.RenditionStatusPublishing {
		paid, err := s.channelPaid(ctx, rendition.SocialAccountID)
		if err != nil {
			return err
		}
		if !paid {
			return huma.NewError(http.StatusPaymentRequired, "this channel is locked on the current plan")
		}
	}
	return s.markDeliveryPublishing(ctx, (*models.Rendition)(nil), rendition.ID)
}
