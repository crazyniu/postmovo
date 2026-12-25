package postmovobilling

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"time"

	"github.com/PaddleHQ/paddle-go-sdk/v5"
	"github.com/PaddleHQ/paddle-go-sdk/v5/pkg/paddleerr"

	"github.com/openpost/backend/internal/services/postmovoplans"
)

// A pack of X posts with a link is paid once, by the payment method of the
// subscription, also during its free trial. A plan bought in the phone app has
// none at Paddle, so its pack is paid in a checkout of its own. What was paid is
// read from Paddle, so the same payment never adds a pack twice.

const (
	// xLinksKey is the key of the pack's price.
	xLinksKey = "x_links"
	// chargeTimeout is how long Paddle gets to show a payment it just took. The
	// webhook adds the pack when that is not enough.
	chargeTimeout = 15 * time.Second
	chargePause   = time.Second
)

// Cost is what the customer pays, tax included, in the currency's smallest unit.
type Cost struct {
	Currency string
	Total    int64
}

// PreviewXLinks returns what a pack costs the organization.
func (s *Service) PreviewXLinks(ctx context.Context, organizationID string) (Cost, error) {
	subscriptionID, pack, err := s.xLinks(ctx, organizationID)
	if err != nil {
		return Cost{}, err
	}
	preview, err := s.paddle.PreviewSubscriptionCharge(ctx, &paddle.PreviewSubscriptionChargeRequest{
		SubscriptionID: subscriptionID, EffectiveFrom: paddle.EffectiveFromImmediately,
		Items: []paddle.PreviewSubscriptionChargeItems{*paddle.NewPreviewSubscriptionChargeItemsSubscriptionChargeItemFromCatalog(pack)},
	})
	if err != nil {
		return Cost{}, paddleError("previewing X posts with a link", err)
	}
	cost := Cost{Currency: string(preview.CurrencyCode)}
	if now := preview.ImmediateTransaction; now != nil {
		cost.Total = amount(now.Details.Totals.GrandTotal)
	}
	return cost, nil
}

// BuyXLinks charges a pack at once and adds it. A declined payment changes
// nothing. added is false when the money was taken and Paddle does not show the
// payment yet.
func (s *Service) BuyXLinks(ctx context.Context, organizationID string) (added bool, err error) {
	subscriptionID, pack, err := s.xLinks(ctx, organizationID)
	if err != nil {
		return false, err
	}
	// Paddle doesn't say which payment a charge became: it is the one after this.
	earlier, err := s.latestCharge(ctx, subscriptionID)
	if err != nil {
		return false, err
	}
	if _, err := s.paddle.CreateSubscriptionCharge(ctx, &paddle.CreateSubscriptionChargeRequest{
		SubscriptionID: subscriptionID, EffectiveFrom: paddle.EffectiveFromImmediately,
		Items:            []paddle.CreateSubscriptionChargeItems{*paddle.NewCreateSubscriptionChargeItemsSubscriptionChargeItemFromCatalog(pack)},
		OnPaymentFailure: paddle.PtrTo(paddle.SubscriptionOnPaymentFailurePreventChange),
	}); err != nil {
		return false, chargeError(ctx, err)
	}

	// The money is taken. The rest goes on when the browser is gone, and what
	// fails in it is no reason to pay again.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), chargeTimeout)
	defer cancel()
	for {
		added, err := s.addXLinksAfter(ctx, organizationID, subscriptionID, earlier)
		if err != nil {
			slog.WarnContext(ctx, "X posts with a link wait for Paddle's webhook", "subscription", subscriptionID, "error", err)
		}
		if added || err != nil {
			return added, nil
		}
		select {
		case <-ctx.Done():
			return false, nil
		case <-time.After(chargePause):
		}
	}
}

// CheckoutXLinks prepares the payment of a pack in the browser, for a plan that a
// phone store collects for.
func (s *Service) CheckoutXLinks(ctx context.Context, organizationID string) (Checkout, error) {
	standing, err := s.plans.Standing(ctx, organizationID)
	if err != nil {
		return Checkout{}, err
	}
	if !standing.Subscription.Live() || !standing.Subscription.SoldByPhoneStore() {
		return Checkout{}, refuse(http.StatusConflict, "This is for plans bought in the phone app.")
	}
	if err := inGoodOrder(standing.Subscription); err != nil {
		return Checkout{}, err
	}
	price, err := s.priceOf(ctx, xLinksKey)
	if err != nil {
		return Checkout{}, err
	}
	transactionID, err := s.newTransaction(ctx, organizationID, price)
	return Checkout{TransactionID: transactionID}, err
}

// chargeError answers a charge that failed. Only a refusal from Paddle means
// that no money was taken; after anything else, trying again could charge twice.
func chargeError(ctx context.Context, err error) error {
	const action = "charging X posts with a link"
	var refused *paddleerr.Error
	if errors.As(err, &refused) && refused.Type == paddleerr.ErrorTypeRequestError {
		return paddleError(action, err)
	}
	slog.ErrorContext(ctx, "plan billing failed", "error", fmt.Errorf("%s: %w", action, err))
	return refuse(http.StatusBadGateway, "Paddle did not answer, so the payment may have gone through. Check your invoices before you try again.")
}

// xLinks returns the subscription that pays for a pack, and the pack.
func (s *Service) xLinks(ctx context.Context, organizationID string) (subscriptionID string, pack *paddle.SubscriptionChargeItemFromCatalog, err error) {
	standing, err := s.chargeable(ctx, organizationID)
	if err != nil {
		return "", nil, err
	}
	price, err := s.priceOf(ctx, xLinksKey)
	if err != nil {
		return "", nil, err
	}
	return standing.Subscription.ID, &paddle.SubscriptionChargeItemFromCatalog{PriceID: price, Quantity: 1}, nil
}

// charges lists the one-time payments of a subscription, newest first.
func (s *Service) charges(ctx context.Context, subscriptionID string) (*paddle.Collection[*paddle.Transaction], error) {
	return s.paddle.ListTransactions(ctx, &paddle.ListTransactionsRequest{
		SubscriptionID: []string{subscriptionID}, Origin: []string{string(paddle.TransactionOriginSubscriptionCharge)},
		Status: []string{"billed", "paid", "completed"}, OrderBy: paddle.PtrTo("created_at[DESC]"), PerPage: paddle.PtrTo(5),
	})
}

// latestCharge returns the newest one-time payment, or nothing without one.
func (s *Service) latestCharge(ctx context.Context, subscriptionID string) (id string, err error) {
	pages, err := s.charges(ctx, subscriptionID)
	if err == nil {
		err = pages.Iter(ctx, func(transaction *paddle.Transaction) (bool, error) {
			id = transaction.ID
			return false, nil
		})
	}
	if err != nil {
		return "", paddleError("loading earlier payments", err)
	}
	return id, nil
}

// addXLinksAfter adds the pack paid for after the earlier payment. It answers
// true once that pack is there, also when the webhook was faster.
func (s *Service) addXLinksAfter(ctx context.Context, organizationID, subscriptionID, earlier string) (added bool, err error) {
	pages, err := s.charges(ctx, subscriptionID)
	if err != nil {
		return false, err
	}
	err = pages.Iter(ctx, func(transaction *paddle.Transaction) (bool, error) {
		if transaction.ID == earlier {
			return false, nil
		}
		added, err = s.addXLinks(ctx, organizationID, transaction)
		return !added, err
	})
	return added, err
}

// syncXLinks adds the packs of a payment Paddle completed. Other payments do
// nothing here.
func (s *Service) syncXLinks(ctx context.Context, transactionID string) error {
	transaction, err := s.transaction(ctx, transactionID)
	if err != nil {
		return err
	}
	if paidXLinks(transaction) == 0 {
		return nil
	}
	var subscriptionID string
	if transaction.SubscriptionID != nil {
		subscriptionID = *transaction.SubscriptionID
	}
	organizationID, err := s.organization(ctx, subscriptionID, transaction.CustomData)
	if err != nil {
		return err
	}
	if organizationID == "" {
		slog.ErrorContext(ctx, "paid X posts with a link belong to no organization", "transaction", transactionID)
		return nil
	}
	_, err = s.addXLinks(ctx, organizationID, transaction)
	return err
}

// addXLinks adds the packs a transaction paid for, once. It answers true when
// they are there, also from before.
func (s *Service) addXLinks(ctx context.Context, organizationID string, transaction *paddle.Transaction) (bool, error) {
	packs := paidXLinks(transaction)
	if packs == 0 {
		return false, nil
	}
	_, err := s.plans.AddXLinks(ctx, organizationID, transaction.ID, packs*postmovoplans.XLinkPack.Posts)
	return err == nil, err
}

// paidXLinks counts the packs a transaction paid for. A charge is "billed" for
// some seconds after the money was taken.
func paidXLinks(transaction *paddle.Transaction) int64 {
	paid := transaction.Status == paddle.TransactionStatusPaid || transaction.Status == paddle.TransactionStatusCompleted ||
		slices.ContainsFunc(transaction.Payments, func(payment paddle.TransactionPaymentAttempt) bool {
			return payment.Status == paddle.PaymentAttemptStatusCaptured
		})
	if !paid {
		return 0
	}
	var packs int64
	for _, item := range transaction.Items {
		if text(item.Price.CustomData, priceKeyField) == xLinksKey {
			packs += int64(item.Quantity)
		}
	}
	return packs
}
