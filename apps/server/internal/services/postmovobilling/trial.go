package postmovobilling

import (
	"context"
	"net/http"
	"time"

	"github.com/PaddleHQ/paddle-go-sdk/v5"
)

// Charge is a payment that is still to come.
type Charge struct {
	Cost
	At time.Time
}

// FirstCharge asks Paddle what the end of the free trial will cost. It is nil
// when nothing is going to be charged.
func (s *Service) FirstCharge(ctx context.Context, organizationID string) (*Charge, error) {
	standing, err := s.plans.Standing(ctx, organizationID)
	if err != nil || !standing.Subscription.Trialing() || standing.Subscription.SoldByPhoneStore() {
		return nil, err
	}
	subscription, err := s.paddle.GetSubscription(ctx, &paddle.GetSubscriptionRequest{
		SubscriptionID: standing.Subscription.ID, IncludeNextTransaction: true,
	})
	if err != nil {
		return nil, paddleError("loading Paddle subscription", err)
	}
	if err := s.apply(ctx, subscription); err != nil {
		return nil, err
	}
	next := subscription.NextTransaction
	if subscription.Status != paddle.SubscriptionStatusTrialing || subscription.ScheduledChange != nil || next == nil {
		return nil, nil
	}
	return &Charge{
		Cost: Cost{Currency: string(subscription.CurrencyCode), Total: amount(next.Details.Totals.GrandTotal)},
		At:   parseTime(subscription.NextBilledAt),
	}, nil
}

// PreviewStart returns what ending the free trial now costs.
func (s *Service) PreviewStart(ctx context.Context, organizationID string) (Cost, error) {
	if _, err := s.chargeable(ctx, organizationID); err != nil {
		return Cost{}, err
	}
	charge, err := s.FirstCharge(ctx, organizationID)
	if err != nil {
		return Cost{}, err
	}
	if charge == nil {
		return Cost{}, refuse(http.StatusConflict, "There is no free trial to end.")
	}
	return charge.Cost, nil
}

// Start ends the free trial now: Paddle charges the first period and the plan
// has everything a paid one has. A plan that is paid already stays as it is.
func (s *Service) Start(ctx context.Context, organizationID string) error {
	standing, err := s.chargeable(ctx, organizationID)
	if err != nil || !standing.Subscription.Trialing() {
		return err
	}
	started, err := s.paddle.ActivateSubscription(ctx, &paddle.ActivateSubscriptionRequest{SubscriptionID: standing.Subscription.ID})
	if err != nil {
		return paddleError("starting Paddle subscription", err)
	}
	return s.apply(ctx, started)
}
