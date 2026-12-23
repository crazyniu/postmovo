package postmovoplans

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/models"
)

// ErrOtherSubscription means the organization already pays through another
// live subscription.
var ErrOtherSubscription = errors.New("the organization already has a subscription")

// liveStatuses are the subscription states that keep the plan. A failed
// payment keeps it while Paddle retries; Paddle then cancels or pauses it.
var liveStatuses = []string{"active", "trialing", "past_due"}

// Subscription is the latest known state of a Paddle subscription.
type Subscription struct {
	ID         string
	CustomerID string
	Status     string
	UpdatedAt  time.Time
	RenewsAt   time.Time
	// EndsAt is set while a cancellation waits for the end of the period.
	EndsAt time.Time
}

// Live reports a subscription that pays for a plan.
func (s Subscription) Live() bool {
	if s.ID == "" {
		return false
	}
	for _, status := range liveStatuses {
		if s.Status == status {
			return true
		}
	}
	return false
}

// PastDue reports a renewal payment that failed and is being retried.
func (s Subscription) PastDue() bool { return s.Status == "past_due" }

// OrganizationOfSubscription returns the organization the subscription pays
// for, or nothing when it is not known yet.
func (s *Service) OrganizationOfSubscription(ctx context.Context, subscriptionID string) (string, error) {
	var organizationID string
	err := s.db.NewSelect().Model((*models.OrganizationPlan)(nil)).Column("organization_id").
		Where("paddle_subscription_id = ?", subscriptionID).Scan(ctx, &organizationID)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return organizationID, err
}

// OrganizationExists reports whether the organization is still there.
func (s *Service) OrganizationExists(ctx context.Context, organizationID string) (bool, error) {
	return s.db.NewSelect().Model((*models.Organization)(nil)).Where("id = ?", organizationID).Exists(ctx)
}

// ApplySubscription stores what a subscription pays for. A subscription that
// is no longer live leaves the organization on Free. An older snapshot, or the
// end of a subscription that was already replaced, changes nothing.
func (s *Service) ApplySubscription(ctx context.Context, organizationID string, subscription Subscription, plan Plan, channels int, cycle string) error {
	if !subscription.Live() {
		plan, channels = Free, 0
	}
	if cycle != "yearly" {
		cycle = "monthly"
	}
	return s.db.RunInTx(ctx, &sql.TxOptions{}, func(ctx context.Context, tx bun.Tx) error {
		row := models.OrganizationPlan{OrganizationID: organizationID, Plan: string(Free), BillingCycle: "monthly", UpdatedAt: s.now()}
		if _, err := tx.NewInsert().Model(&row).On("CONFLICT (organization_id) DO NOTHING").Exec(ctx); err != nil {
			return fmt.Errorf("creating organization plan: %w", err)
		}
		if err := tx.NewSelect().Model(&row).WherePK().For("UPDATE").Scan(ctx); err != nil {
			return fmt.Errorf("locking organization plan: %w", err)
		}
		stored := Subscription{ID: row.PaddleSubscriptionID, Status: row.SubscriptionStatus}
		switch {
		case stored.ID == subscription.ID:
			if row.SubscriptionUpdatedAt.After(subscription.UpdatedAt) {
				return nil
			}
		case stored.ID != "" && !subscription.Live():
			return nil
		case stored.Live():
			return ErrOtherSubscription
		}
		_, err := tx.NewUpdate().Model((*models.OrganizationPlan)(nil)).
			Set("plan = ?, channels = ?, billing_cycle = ?", string(plan), channels, cycle).
			Set("paddle_customer_id = ?, paddle_subscription_id = ?, subscription_status = ?", subscription.CustomerID, subscription.ID, subscription.Status).
			Set("subscription_updated_at = ?, renews_at = ?, ends_at = ?", bun.NullTime{Time: subscription.UpdatedAt}, bun.NullTime{Time: subscription.RenewsAt}, bun.NullTime{Time: subscription.EndsAt}).
			Set("updated_at = ?", s.now()).
			Where("organization_id = ?", organizationID).
			Exec(ctx)
		if err != nil {
			return fmt.Errorf("saving organization subscription: %w", err)
		}
		return nil
	})
}

// RenewingSubscription reports whether a subscription will charge the
// organization again: it is live and no cancellation is scheduled. Deleting
// the organization has to wait until that is stopped.
func RenewingSubscription(ctx context.Context, db interface{ NewSelect() *bun.SelectQuery }, organizationID string) (bool, error) {
	return db.NewSelect().Model((*models.OrganizationPlan)(nil)).
		Where("organization_id = ? AND paddle_subscription_id <> '' AND ends_at IS NULL", organizationID).
		Where("subscription_status IN (?)", bun.List(liveStatuses)).
		Exists(ctx)
}
