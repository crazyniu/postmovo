// Package postmovostores sells PostMovo's plans through the App Store and
// Google Play. The phone hands in a purchase; what it pays for is always asked
// from the store itself, never taken from the phone or from a notification. The
// plan goes to postmovoplans, which owns what it allows and keeps an
// organization from paying twice.
package postmovostores

import (
	"context"
	"crypto/x509"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/jobregistry"
	"github.com/openpost/backend/internal/services/postmovoplans"
)

// PushPath is where Google Pub/Sub sends its messages; the full address is also
// the audience of their tokens.
const PushPath = "/api/v1/plans/google-play/notifications"

// Config is what the stores give the seller. A store without its settings
// sells nothing.
type Config struct {
	AppStoreIssuerID   string
	AppStoreKeyID      string
	AppStorePrivateKey string
	// PlayServiceAccount is the JSON key of the account that reads purchases.
	PlayServiceAccount string
	// PlayPushAccount is the service account Pub/Sub signs its messages as.
	PlayPushAccount  string
	PlayPushAudience string
	// TestOrganizations may use sandbox and test purchases.
	TestOrganizations []string

	// Set by tests only.
	AppStoreRoots *x509.CertPool
	AppStoreURL   string
	PlayURL       string
	GoogleKeysURL string
}

// Refusal is an answer the app has words for, by its code.
type Refusal struct {
	Status  int
	Code    string
	Message string
}

func (r *Refusal) Error() string { return r.Message }

// Why a purchase gives no plan. The app reads the codes.
var (
	ErrClosed        = &Refusal{http.StatusNotImplemented, "store_closed", "Plans are not on sale in this store yet."}
	ErrNotAPurchase  = &Refusal{http.StatusUnprocessableEntity, "store_purchase_invalid", "The store does not know this purchase."}
	ErrPending       = &Refusal{http.StatusConflict, "store_purchase_pending", "The store is still waiting for this payment."}
	ErrEnded         = &Refusal{http.StatusConflict, "store_purchase_ended", "This subscription has ended."}
	ErrElsewhere     = &Refusal{http.StatusConflict, "store_purchase_elsewhere", "This purchase already pays for another organization."}
	ErrPaidElsewhere = &Refusal{http.StatusConflict, "store_other_subscription", "This organization already pays for a plan another way."}
	ErrTest          = &Refusal{http.StatusConflict, "store_test_purchase", "Test purchases do not give a plan here."}
)

// ErrInvalidNotification means a notification did not come from the store.
var ErrInvalidNotification = errors.New("invalid store notification")

var (
	errUnknownPurchase = errors.New("the store does not know the purchase")
	errPurchaseGone    = errors.New("the store has forgotten the purchase")
)

// The states of a subscription. Only the first three keep the plan.
const (
	statusActive = "active"
	// statusTrialing is the store's free trial at the start of a subscription.
	statusTrialing = postmovoplans.StatusTrialing
	statusPastDue  = "past_due"
	statusOnHold   = "on_hold"
	statusPaused   = "paused"
	statusExpired  = "expired"
	statusRevoked  = "revoked"
	statusPending  = "pending"
	// statusReplaced is a Google purchase whose successor is not known yet. The
	// plan stays meanwhile.
	statusReplaced = "replaced"
)

// When to ask a store again.
const (
	sweepLimit    = 50
	checkAfterEnd = 10 * time.Minute
	checkWaiting  = 6 * time.Hour
	checkRetry    = time.Hour
	checkAtLeast  = 7 * 24 * time.Hour
)

// reference names a subscription at its store.
type reference struct {
	Store postmovoplans.Store
	ID    string
	// Test is a sandbox or test purchase.
	Test bool
}

// state is what a store answers about a subscription.
type state struct {
	reference
	// Organization is the one the app named when it opened the purchase.
	Organization  string
	ProductID     string
	NextProductID string
	Status        string
	PaidUntil     time.Time
	ResumesAt     time.Time
	Renews        bool
	// Shared is a purchase somebody else paid for (Family Sharing).
	Shared bool
	// Replaces is the Google purchase this one took over from.
	Replaces string
	// Replaced means another Google purchase took over from this one.
	Replaced       bool
	Unacknowledged bool
	readAt         time.Time
}

// liveStatuses keep the plan.
var liveStatuses = []string{statusActive, statusTrialing, statusPastDue}

func (s state) live() bool { return slices.Contains(liveStatuses, s.Status) }

type row struct {
	bun.BaseModel `bun:"table:store_subscriptions,alias:stored"`

	Store          string    `bun:"store,pk"`
	SubscriptionID string    `bun:"subscription_id,pk"`
	OrganizationID string    `bun:"organization_id"`
	ProductID      string    `bun:"product_id"`
	NextProductID  string    `bun:"next_product_id"`
	NextAt         time.Time `bun:"next_at,nullzero"`
	Status         string    `bun:"status"`
	Test           bool      `bun:"test"`
	PaidUntil      time.Time `bun:"paid_until,nullzero"`
	CheckAt        time.Time `bun:"check_at,nullzero"`
	CreatedAt      time.Time `bun:"created_at,nullzero,default:now()"`
	UpdatedAt      time.Time `bun:"updated_at"`
}

func (r *row) live() bool {
	return r != nil && (r.Status == statusReplaced || slices.Contains(liveStatuses, r.Status))
}

func (r *row) reference() reference {
	return reference{Store: postmovoplans.Store(r.Store), ID: r.SubscriptionID, Test: r.Test}
}

// Service checks purchases of the phone stores.
type Service struct {
	db                *bun.DB
	plans             *postmovoplans.Service
	apple             *appStore
	google            *googlePlay
	testOrganizations []string
	now               func() time.Time
}

// NewService returns the service of an instance with plans, or nothing. A
// store whose settings are missing or wrong stays closed; the error says why.
func NewService(db *bun.DB, plans *postmovoplans.Service, config Config) (*Service, error) {
	if plans == nil {
		return nil, nil
	}
	service := &Service{db: db, plans: plans, testOrganizations: config.TestOrganizations, now: func() time.Time { return time.Now().UTC() }}
	client := &http.Client{Timeout: storeCallTimeout}
	var appleErr, googleErr error
	service.apple, appleErr = newAppStore(config, client, func() time.Time { return service.now() })
	service.google, googleErr = newGooglePlay(config, client)
	return service, errors.Join(appleErr, googleErr)
}

// Next is the smaller plan that follows when the paid period ends.
type Next struct {
	Product
	At time.Time
}

// Offer is what the app needs to know before it opens a purchase.
type Offer struct {
	// Open names the stores that sell here.
	Open []postmovoplans.Store
	Next *Next
}

// Offer returns what the phone stores sell to the organization.
func (s *Service) Offer(ctx context.Context, standing postmovoplans.Standing) (Offer, error) {
	offer := Offer{Open: []postmovoplans.Store{}}
	if s == nil {
		return offer, nil
	}
	if s.apple != nil {
		offer.Open = append(offer.Open, postmovoplans.StoreAppStore)
	}
	if s.google != nil {
		offer.Open = append(offer.Open, postmovoplans.StoreGooglePlay)
	}
	subscription := standing.Subscription
	if !subscription.Live() || !subscription.SoldByPhoneStore() {
		return offer, nil
	}
	stored, err := s.stored(ctx, reference{Store: subscription.Store, ID: subscription.ID})
	if err != nil || stored == nil {
		return offer, err
	}
	if product, ok := ParseProduct(stored.NextProductID); ok && stored.NextAt.After(s.now()) {
		offer.Next = &Next{Product: product, At: stored.NextAt}
	}
	return offer, nil
}

// Claim takes a purchase from the phone and gives the organization the plan the
// store says it pays for. The proof is Apple's signed transaction or Google's
// purchase token.
func (s *Service) Claim(ctx context.Context, organizationID string, store postmovoplans.Store, proof string) error {
	var ref reference
	switch {
	case s == nil:
		return ErrClosed
	case store == postmovoplans.StoreAppStore && s.apple != nil:
		var err error
		if ref, err = s.apple.identify(proof); err != nil {
			return ErrNotAPurchase
		}
	case store == postmovoplans.StoreGooglePlay && s.google != nil:
		ref = reference{Store: store, ID: proof}
	default:
		return ErrClosed
	}
	err := s.sync(ctx, ref, organizationID)
	if errors.Is(err, errUnknownPurchase) || errors.Is(err, errPurchaseGone) {
		return ErrNotAPurchase
	}
	return err
}

// AppStoreNotification acts on a signed notification from Apple. An error other
// than ErrInvalidNotification asks Apple to send it again.
func (s *Service) AppStoreNotification(ctx context.Context, body []byte) error {
	if s == nil || s.apple == nil {
		return ErrInvalidNotification
	}
	ref, err := s.apple.notified(body)
	if err != nil {
		return ErrInvalidNotification
	}
	return s.notified(ctx, ref)
}

// GooglePlayNotification acts on a message Pub/Sub pushed.
func (s *Service) GooglePlayNotification(ctx context.Context, authorization string, body []byte) error {
	if s == nil || s.google == nil {
		return ErrInvalidNotification
	}
	ref, err := s.google.notified(ctx, authorization, body)
	if err != nil {
		return ErrInvalidNotification
	}
	return s.notified(ctx, ref)
}

func (s *Service) notified(ctx context.Context, ref reference) error {
	if ref.ID == "" {
		return nil
	}
	err := s.sync(ctx, ref, "")
	var refusal *Refusal
	if errors.As(err, &refusal) || errors.Is(err, errUnknownPurchase) || errors.Is(err, errPurchaseGone) {
		// Sending it again would not change the answer.
		slog.InfoContext(ctx, "store notification gives no plan", "store", ref.Store, "reason", err)
		return nil
	}
	return err
}

// sync asks the store about a subscription and applies the answer. A claimant is
// the organization whose app handed the purchase in.
func (s *Service) sync(ctx context.Context, ref reference, claimant string) error {
	current, err := s.read(ctx, ref)
	if err != nil {
		return err
	}
	return s.settle(ctx, current, claimant)
}

func (s *Service) read(ctx context.Context, ref reference) (state, error) {
	readAt := s.now()
	var current state
	var err error
	switch {
	case ref.Store == postmovoplans.StoreAppStore && s.apple != nil:
		current, err = s.apple.read(ctx, ref)
	case ref.Store == postmovoplans.StoreGooglePlay && s.google != nil:
		current, err = s.google.read(ctx, ref, readAt)
	default:
		return state{}, ErrClosed
	}
	current.readAt = readAt
	return current, err
}

func (s *Service) settle(ctx context.Context, current state, claimant string) error {
	// The replaced purchase is read first: whoever writes the new one ends it in
	// the same transaction, so one of the two always tells what was paid for.
	before, err := s.replaced(ctx, current)
	if err != nil {
		return err
	}
	known, err := s.stored(ctx, current.reference)
	if err != nil {
		return err
	}
	owner, err := s.owner(ctx, current, claimant, known, before)
	if err != nil {
		return err
	}
	if owner == "" {
		slog.InfoContext(ctx, "store subscription belongs to no organization", "store", current.Store)
		return nil
	}
	if err := s.refuse(current, owner, known); err != nil {
		return err
	}
	next := s.rowFor(current, owner, known, before)
	if err := s.give(ctx, current, next, known, before); err != nil {
		return err
	}
	if current.Unacknowledged && current.live() {
		if err := s.google.acknowledge(ctx, current.ID); err != nil {
			return fmt.Errorf("acknowledging the purchase: %w", err)
		}
	}
	switch {
	case claimant == "":
		return nil
	case !current.live():
		return ErrEnded
	case owner != claimant:
		return ErrElsewhere
	}
	return nil
}

// refuse answers for purchases that never give a plan.
func (s *Service) refuse(current state, owner string, known *row) error {
	if _, ok := ParseProduct(current.ProductID); !ok || current.Shared {
		return ErrNotAPurchase
	}
	switch {
	case current.Test && !slices.Contains(s.testOrganizations, owner):
		return ErrTest
	case current.Status == statusPending:
		return ErrPending
	case !current.live() && known == nil:
		return ErrEnded
	}
	return nil
}

// owner decides which organization a purchase pays for: the one it was opened
// for, as long as that exists.
func (s *Service) owner(ctx context.Context, current state, claimant string, known, before *row) (string, error) {
	if named, err := uuid.Parse(current.Organization); err == nil {
		exists, err := s.plans.OrganizationExists(ctx, named.String())
		if err != nil {
			return "", err
		}
		if exists {
			return named.String(), nil
		}
	}
	for _, earlier := range []*row{known, before} {
		if earlier != nil {
			return earlier.OrganizationID, nil
		}
	}
	return claimant, nil
}

// replaced finds the purchase this Google purchase took over from. A purchase in
// between may never have reached the server.
func (s *Service) replaced(ctx context.Context, current state) (*row, error) {
	token := current.Replaces
	for range maxReplacements {
		if token == "" {
			return nil, nil
		}
		ref := reference{Store: current.Store, ID: token}
		found, err := s.stored(ctx, ref)
		if err != nil || found != nil {
			return found, err
		}
		earlier, err := s.read(ctx, ref)
		if errors.Is(err, errPurchaseGone) || errors.Is(err, errUnknownPurchase) {
			return nil, nil
		}
		if err != nil {
			return nil, err
		}
		token = earlier.Replaces
	}
	return nil, nil
}

func (s *Service) stored(ctx context.Context, ref reference) (*row, error) {
	found := new(row)
	err := s.db.NewSelect().Model(found).Where("store = ? AND subscription_id = ?", string(ref.Store), ref.ID).Scan(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("loading store subscription: %w", err)
	}
	return found, nil
}

// rowFor turns the store's answer into what the organization can use. Apple
// holds a smaller plan back itself. Google starts it at once within one
// subscription, so the larger plan is kept here until its paid period ends.
func (s *Service) rowFor(current state, owner string, known, before *row) *row {
	next := &row{
		Store: string(current.Store), SubscriptionID: current.ID, OrganizationID: owner, ProductID: current.ProductID,
		Status: current.Status, Test: current.Test, PaidUntil: current.PaidUntil, UpdatedAt: current.readAt,
	}
	if current.Replaced && known.live() && (known.Status != statusReplaced || known.CheckAt.After(current.readAt)) {
		return known.replacedAt(current.readAt)
	}
	switch {
	case !current.live():
	case current.NextProductID != "":
		next.NextProductID, next.NextAt = current.NextProductID, current.PaidUntil
	case current.Store == postmovoplans.StoreGooglePlay && known != nil:
		if known.NextProductID == current.ProductID && known.NextAt.After(current.readAt) {
			next.ProductID, next.NextProductID, next.NextAt = known.ProductID, known.NextProductID, known.NextAt
		}
	case before.live() && before.OrganizationID == owner:
		if until := before.paidFor(); until.After(current.readAt) && mustParse(before.ProductID).outranks(mustParse(current.ProductID)) {
			next.ProductID, next.NextProductID, next.NextAt = before.ProductID, current.ProductID, until
		}
	}
	next.CheckAt = nextCheck(current, next.NextAt)
	return next
}

// replacedAt is the row while its successor is on the way: Google ends the old
// purchase before the new one arrives.
func (r *row) replacedAt(now time.Time) *row {
	next := *r
	if r.Status != statusReplaced {
		next.Status, next.CheckAt = statusReplaced, now.Add(checkRetry)
	}
	next.UpdatedAt = now
	return &next
}

// paidFor is how long the row's own plan is paid for.
func (r *row) paidFor() time.Time {
	if r.NextAt.IsZero() {
		return r.PaidUntil
	}
	return r.NextAt
}

func mustParse(id string) Product {
	product, _ := ParseProduct(id)
	return product
}

// nextCheck is when to ask the store again without a notification.
func nextCheck(current state, changesAt time.Time) time.Time {
	latest := current.readAt.Add(checkAtLeast)
	soonest := current.readAt.Add(checkWaiting)
	at := latest
	switch current.Status {
	case statusActive, statusTrialing, statusPastDue:
		for _, moment := range []time.Time{current.PaidUntil, changesAt} {
			if !moment.IsZero() && moment.Add(checkAfterEnd).Before(at) {
				at = moment.Add(checkAfterEnd)
			}
		}
		// The end has passed and the store still says so: it is trying the card.
		if !at.After(current.readAt) {
			at = soonest
		}
	case statusOnHold:
		at = soonest
	case statusPaused:
		if resumes := current.ResumesAt.Add(checkAfterEnd); resumes.After(current.readAt) && resumes.Before(latest) {
			at = resumes
		}
	default:
		return time.Time{}
	}
	return at
}

// subscription is what the plans know about the store's answer.
func (s state) subscription(before *row) postmovoplans.Subscription {
	subscription := postmovoplans.Subscription{Store: s.Store, ID: s.ID, Status: s.Status, UpdatedAt: s.readAt}
	if before != nil {
		subscription.Replaces = before.SubscriptionID
	}
	if s.Renews {
		subscription.RenewsAt = s.PaidUntil
	} else {
		subscription.EndsAt = s.PaidUntil
	}
	return subscription
}

// give stores the answer and applies the plan.
func (s *Service) give(ctx context.Context, current state, next, known, before *row) error {
	if next.Status == statusReplaced {
		return s.save(ctx, next, nil)
	}
	subscription := current.subscription(before)
	moved := known != nil && known.OrganizationID != next.OrganizationID
	if moved {
		// Bought again at Apple for another organization with the same Apple ID:
		// it is one subscription, so it moves.
		if err := s.plans.ReleaseSubscription(ctx, known.OrganizationID, current.Store, current.ID); err != nil {
			return err
		}
	}
	product := mustParse(next.ProductID)
	apply := func(organizationID string) error {
		return s.plans.ApplySubscription(ctx, organizationID, subscription, product.Plan, product.Cycle)
	}
	err := apply(next.OrganizationID)
	if errors.Is(err, postmovoplans.ErrOtherSubscription) {
		// What stands in the way may have ended without a notification.
		if refreshed, refreshErr := s.refresh(ctx, next.OrganizationID); refreshErr != nil {
			return refreshErr
		} else if refreshed {
			err = apply(next.OrganizationID)
		}
	}
	if !errors.Is(err, postmovoplans.ErrOtherSubscription) {
		if err != nil {
			return err
		}
		return s.save(ctx, next, before)
	}
	slog.ErrorContext(ctx, "second store subscription for an organization that already pays", "store", current.Store, "organization", next.OrganizationID)
	if moved {
		next.OrganizationID = known.OrganizationID
		if err := apply(known.OrganizationID); err != nil {
			return err
		}
		if err := s.save(ctx, next, nil); err != nil {
			return err
		}
	}
	return s.turnAway(ctx, current)
}

// turnAway ends a second subscription. Google gives the money back at once;
// only the buyer can end it at Apple.
func (s *Service) turnAway(ctx context.Context, current state) error {
	if current.Unacknowledged && current.Replaces == "" {
		if err := s.google.refund(ctx, current.ID); err != nil {
			return fmt.Errorf("refunding the second purchase: %w", err)
		}
	}
	return ErrPaidElsewhere
}

// refresh asks the store about the subscription the organization has and
// reports whether it has ended.
func (s *Service) refresh(ctx context.Context, organizationID string) (bool, error) {
	standing, err := s.plans.Standing(ctx, organizationID)
	if err != nil || !standing.Subscription.SoldByPhoneStore() {
		return false, err
	}
	stored, err := s.stored(ctx, reference{Store: standing.Subscription.Store, ID: standing.Subscription.ID})
	if err != nil || stored == nil {
		return false, err
	}
	current, err := s.read(ctx, stored.reference())
	if errors.Is(err, errPurchaseGone) {
		return true, s.forget(ctx, stored)
	}
	if err != nil || current.live() || current.Replaced {
		return false, err
	}
	return true, s.settle(ctx, current, "")
}

// save writes the row and ends the one it replaces.
func (s *Service) save(ctx context.Context, next, before *row) error {
	return s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		if _, err := tx.NewInsert().Model(next).
			On("CONFLICT (store, subscription_id) DO UPDATE").
			Set("organization_id = EXCLUDED.organization_id, product_id = EXCLUDED.product_id").
			Set("next_product_id = EXCLUDED.next_product_id, next_at = EXCLUDED.next_at").
			Set("status = EXCLUDED.status, test = EXCLUDED.test, paid_until = EXCLUDED.paid_until").
			Set("check_at = EXCLUDED.check_at, updated_at = EXCLUDED.updated_at").
			Where("stored.updated_at <= EXCLUDED.updated_at").
			Exec(ctx); err != nil {
			return fmt.Errorf("saving store subscription: %w", err)
		}
		if before == nil || !before.live() {
			return nil
		}
		if _, err := tx.NewUpdate().Model((*row)(nil)).
			Set("status = ?, check_at = NULL, updated_at = ?", statusExpired, next.UpdatedAt).
			Where("store = ? AND subscription_id = ?", before.Store, before.SubscriptionID).
			Exec(ctx); err != nil {
			return fmt.Errorf("ending the replaced store subscription: %w", err)
		}
		return nil
	})
}

// forget ends a subscription the store no longer knows: Google drops a purchase
// sixty days after it expired.
func (s *Service) forget(ctx context.Context, stored *row) error {
	ref := stored.reference()
	return s.give(ctx,
		state{reference: ref, Status: statusExpired, readAt: s.now()},
		&row{
			Store: stored.Store, SubscriptionID: stored.SubscriptionID, OrganizationID: stored.OrganizationID,
			ProductID: stored.ProductID, Status: statusExpired, Test: stored.Test, PaidUntil: stored.PaidUntil, UpdatedAt: s.now(),
		}, stored, nil)
}

// Schedule starts the recurring look for lost notifications.
func Schedule(ctx context.Context, db *bun.DB) error {
	_, _, err := jobregistry.Enqueue(ctx, db, jobregistry.Spec{
		Type: jobregistry.TypePostmovoStoreCheck, Payload: "{}",
		Identity: jobregistry.Identity{ScopeID: "global", DedupeKey: "store-check"}, Coalesce: true,
	})
	return err
}

// Check asks the stores about the subscriptions that should have changed by now.
// A store that does not answer is asked again later and holds up nobody else.
func (s *Service) Check(ctx context.Context) error {
	if s == nil {
		return nil
	}
	var stores []string
	if s.apple != nil {
		stores = append(stores, string(postmovoplans.StoreAppStore))
	}
	if s.google != nil {
		stores = append(stores, string(postmovoplans.StoreGooglePlay))
	}
	if len(stores) == 0 {
		return nil
	}
	var due []row
	if err := s.db.NewSelect().Model(&due).
		Where("check_at <= ? AND store IN (?)", s.now(), bun.List(stores)).
		Order("check_at ASC").Limit(sweepLimit).Scan(ctx); err != nil {
		return fmt.Errorf("loading store subscriptions to check: %w", err)
	}
	for index := range due {
		stored := &due[index]
		err := s.sync(ctx, stored.reference(), "")
		if errors.Is(err, errPurchaseGone) {
			err = s.forget(ctx, stored)
		}
		if err == nil {
			continue
		}
		slog.WarnContext(ctx, "store subscription could not be checked", "store", stored.Store, "organization", stored.OrganizationID, "error", err)
		if _, err := s.db.NewUpdate().Model((*row)(nil)).Set("check_at = ?", s.now().Add(checkRetry)).
			Where("store = ? AND subscription_id = ?", stored.Store, stored.SubscriptionID).Exec(ctx); err != nil {
			return fmt.Errorf("postponing a store check: %w", err)
		}
	}
	return nil
}
