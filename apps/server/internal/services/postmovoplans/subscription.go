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

// StatusTrialing is a subscription in its free trial: the card is known and
// nothing was charged yet.
const StatusTrialing = "trialing"

// liveStatuses are the subscription states that keep the plan. A failed
// payment keeps it while Paddle retries; Paddle then cancels or pauses it.
var liveStatuses = []string{"active", StatusTrialing, "past_due"}

// Store is who collects for a subscription.
type Store string

const (
	StorePaddle     Store = "paddle"
	StoreAppStore   Store = "app_store"
	StoreGooglePlay Store = "google_play"
)

// Subscription is the latest known state of a subscription. An organization
// has one, whichever store sold it: a second one is never started while the
// first is live.
type Subscription struct {
	Store      Store
	ID         string
	CustomerID string
	Status     string
	UpdatedAt  time.Time
	RenewsAt   time.Time
	// EndsAt is set while a cancellation waits for the end of the period.
	EndsAt time.Time
	// Replaces is the id of the same store's subscription this one took over
	// from. Google Play gives every change of plan a new id.
	Replaces string
}

// subscriptionOf reads the stored subscription, whose id stands in the column
// of its store.
func subscriptionOf(row models.OrganizationPlan) Subscription {
	store, id := Store(row.SubscriptionStore), row.StoreSubscriptionID
	if row.PaddleSubscriptionID != "" {
		store, id = StorePaddle, row.PaddleSubscriptionID
	}
	return Subscription{
		Store: store, ID: id, CustomerID: row.PaddleCustomerID, Status: row.SubscriptionStatus,
		UpdatedAt: row.SubscriptionUpdatedAt, RenewsAt: row.RenewsAt, EndsAt: row.EndsAt,
	}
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

// Trialing reports a subscription in its free trial.
func (s Subscription) Trialing() bool { return s.Live() && s.Status == StatusTrialing }

// paidUntil is when the current period ends, whether it renews or not.
func (s Subscription) paidUntil() time.Time {
	if s.EndsAt.IsZero() {
		return s.RenewsAt
	}
	return s.EndsAt
}

// trialEnd is when the free trial of a subscription ends or ended, given what
// was stored before: zero when there never was one. A trial that was paid or
// cancelled before its time ended now.
func (s Subscription) trialEnd(stored, now time.Time) time.Time {
	switch {
	case s.Trialing():
		return s.paidUntil()
	case stored.After(now):
		return now
	}
	return stored
}

// SoldByPhoneStore reports a subscription bought in the phone app. Only the
// store that sold it can change or cancel it.
func (s Subscription) SoldByPhoneStore() bool {
	return s.Store == StoreAppStore || s.Store == StoreGooglePlay
}

// PastDue reports a renewal payment that failed and is being retried.
func (s Subscription) PastDue() bool { return s.Status == "past_due" }

// OrganizationOfSubscription returns the organization the Paddle subscription pays
// for, or nothing when it is not known yet.
func (s *Service) OrganizationOfSubscription(ctx context.Context, subscriptionID string) (string, error) {
	if subscriptionID == "" {
		return "", nil
	}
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
// is no longer live leaves the organization without a paid plan. An older
// snapshot, or the end of a subscription that was already replaced, changes
// nothing. Channels an administrator granted stay as long as the plan does.
func (s *Service) ApplySubscription(ctx context.Context, organizationID string, subscription Subscription, plan Plan, cycle string) error {
	if !subscription.Live() {
		plan = Free
	}
	if cycle != "yearly" {
		cycle = "monthly"
	}
	paddleID, storeID := subscription.ID, ""
	if subscription.SoldByPhoneStore() {
		paddleID, storeID = "", subscription.ID
	}
	return s.db.RunInTx(ctx, &sql.TxOptions{}, func(ctx context.Context, tx bun.Tx) error {
		row := models.OrganizationPlan{OrganizationID: organizationID, Plan: string(Free), BillingCycle: "monthly", UpdatedAt: s.now()}
		if _, err := tx.NewInsert().Model(&row).On("CONFLICT (organization_id) DO NOTHING").Exec(ctx); err != nil {
			return fmt.Errorf("creating organization plan: %w", err)
		}
		if err := tx.NewSelect().Model(&row).WherePK().For("UPDATE").Scan(ctx); err != nil {
			return fmt.Errorf("locking organization plan: %w", err)
		}
		if news, err := subscription.follows(subscriptionOf(row), row.SubscriptionUpdatedAt); err != nil || !news {
			return err
		}
		update := tx.NewUpdate().Model((*models.OrganizationPlan)(nil)).
			Set("channels = CASE WHEN plan = ? THEN channels ELSE 0 END", string(plan)).
			Set("plan = ?, billing_cycle = ?", string(plan), cycle).
			Set("subscription_store = ?, store_subscription_id = ?", string(subscription.Store), storeID).
			Set("paddle_customer_id = ?, paddle_subscription_id = ?, subscription_status = ?", subscription.CustomerID, paddleID, subscription.Status).
			Set("subscription_updated_at = ?, renews_at = ?, ends_at = ?", bun.NullTime{Time: subscription.UpdatedAt}, bun.NullTime{Time: subscription.RenewsAt}, bun.NullTime{Time: subscription.EndsAt}).
			Set("updated_at = ?", s.now()).
			Where("organization_id = ?", organizationID)
		noteTrial(update, row, subscription, s.now())
		if _, err := update.Exec(ctx); err != nil {
			return fmt.Errorf("saving organization subscription: %w", err)
		}
		if subscription.Live() {
			if err := forgetEnd(ctx, tx, organizationID); err != nil {
				return err
			}
		}
		if row.Plan == string(plan) && subscriptionOf(row).Live() == subscription.Live() {
			return nil
		}
		return planChanged(ctx, tx, organizationID)
	})
}

// noteTrial writes down that the free trial is used up, and when it ends.
func noteTrial(update *bun.UpdateQuery, row models.OrganizationPlan, subscription Subscription, now time.Time) {
	if subscription.Live() && row.TrialStartedAt.IsZero() {
		// The first subscription uses up the free trial, also one that was
		// paid from the start.
		update.Set("trial_started_at = ?", now)
	}
	if ends := subscription.trialEnd(row.CardTrialEndsAt, now); !ends.Equal(row.CardTrialEndsAt) {
		update.Set("card_trial_ends_at = ?", bun.NullTime{Time: ends})
	}
}

// forgetEnd drops the note that an earlier plan ended, and with it the day its
// media would be deleted. The next end counts from its own day.
func forgetEnd(ctx context.Context, db bun.IDB, organizationID string) error {
	if _, err := db.NewDelete().Model((*models.EndedPlan)(nil)).Where("organization_id = ?", organizationID).Exec(ctx); err != nil {
		return fmt.Errorf("forgetting the end of an earlier plan: %w", err)
	}
	return nil
}

// follows reports whether the subscription takes the place of the stored one,
// which was last read at the given time.
func (s Subscription) follows(stored Subscription, read time.Time) (bool, error) {
	switch {
	case stored.Store == s.Store && stored.ID == s.ID:
		return !read.After(s.UpdatedAt), nil
	case stored.ID != "" && !s.Live():
		return false, nil
	case s.Replaces != "" && stored.Store == s.Store && stored.ID == s.Replaces:
		return true, nil
	case stored.Live():
		return false, ErrOtherSubscription
	}
	return true, nil
}

// ReleaseSubscription puts the organization on Free because its phone store
// subscription now pays for another organization. The free trial goes with it:
// here it neither led to a payment nor failed to.
func (s *Service) ReleaseSubscription(ctx context.Context, organizationID string, store Store, subscriptionID string) error {
	released, err := s.db.NewUpdate().Model((*models.OrganizationPlan)(nil)).
		Set("plan = ?, channels = 0", string(Free)).
		Set("subscription_store = '', store_subscription_id = '', subscription_status = ''").
		Set("subscription_updated_at = NULL, renews_at = NULL, ends_at = NULL, card_trial_ends_at = NULL, updated_at = ?", s.now()).
		Where("organization_id = ? AND subscription_store = ? AND store_subscription_id = ?", organizationID, string(store), subscriptionID).
		Exec(ctx)
	if err != nil {
		return fmt.Errorf("releasing organization subscription: %w", err)
	}
	if changed, _ := released.RowsAffected(); changed == 0 {
		return nil
	}
	return planChanged(ctx, s.db, organizationID)
}

// RenewingSubscription reports whether Paddle will charge the organization
// again: its subscription is live and no cancellation is scheduled. Deleting
// the organization has to wait until that is stopped. A subscription of a phone
// store does not count: only the person can cancel it, there, and the stores
// ask that an account can be deleted all the same.
func RenewingSubscription(ctx context.Context, db interface{ NewSelect() *bun.SelectQuery }, organizationID string) (bool, error) {
	return db.NewSelect().Model((*models.OrganizationPlan)(nil)).
		Where("organization_id = ? AND paddle_subscription_id <> '' AND ends_at IS NULL", organizationID).
		Where("subscription_status IN (?)", bun.List(liveStatuses)).
		Exists(ctx)
}
