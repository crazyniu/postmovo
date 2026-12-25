// Package postmovobilling sells PostMovo's plans through Paddle. A plan is one
// subscription with one price; Paddle holds the payment details, sends the
// invoices, charges when the free trial ends and retries failed payments. The
// package asks Paddle for a subscription's state whenever something happened to
// it and hands the plan it pays for to postmovoplans, which owns what a plan
// allows.
package postmovobilling

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/PaddleHQ/paddle-go-sdk/v5"
	"github.com/PaddleHQ/paddle-go-sdk/v5/pkg/paddleerr"

	"github.com/openpost/backend/internal/services/postmovoplans"
)

const (
	organizationField = "organization_id"
	// priceKeyField marks a Paddle price as one of PostMovo's, in its custom
	// data. scripts/paddle-catalog.mjs creates the prices.
	priceKeyField = "postmovo_price"
	// trialKey ends the key of the price that starts with the free trial.
	trialKey = "trial"

	catalogueLifetime = time.Hour
	webhookTolerance  = 5 * time.Minute
	maxInvoices       = 30
)

// Config is what Paddle gives the seller. Every field is needed to sell.
type Config struct {
	APIKey        string
	APIBaseURL    string
	Environment   string
	ClientToken   string
	WebhookSecret string
}

// CustomerError is a refusal whose text is shown to the customer.
type CustomerError struct {
	Status  int
	Message string
}

func (e *CustomerError) Error() string { return e.Message }

func refuse(status int, message string) error {
	return &CustomerError{Status: status, Message: message}
}

// ErrInvalidWebhook means a webhook did not come from Paddle.
var ErrInvalidWebhook = errors.New("invalid Paddle webhook")

// Service sells plans.
type Service struct {
	plans    *postmovoplans.Service
	config   Config
	paddle   *paddle.SDK
	verifier *paddle.WebhookVerifier
	now      func() time.Time

	catalogue struct {
		sync.Mutex
		prices map[string]string
		loaded time.Time
	}
}

// NewService returns the checkout service, or nothing when Paddle is not set
// up on this instance.
func NewService(plans *postmovoplans.Service, config Config) (*Service, error) {
	config.APIKey = strings.TrimSpace(config.APIKey)
	config.ClientToken = strings.TrimSpace(config.ClientToken)
	config.WebhookSecret = strings.TrimSpace(config.WebhookSecret)
	if plans == nil || config.APIKey == "" {
		return nil, nil
	}
	if config.ClientToken == "" || config.WebhookSecret == "" {
		return nil, errors.New("selling plans needs OPENPOST_PADDLE_CLIENT_TOKEN and OPENPOST_PADDLE_WEBHOOK_SECRET beside the API key")
	}
	var options []paddle.Option
	if base := strings.TrimSpace(config.APIBaseURL); base != "" {
		options = append(options, paddle.WithBaseURL(base))
	}
	connect := paddle.New
	switch config.Environment {
	case "production":
	case "sandbox":
		connect = paddle.NewSandbox
	default:
		return nil, errors.New("OPENPOST_PADDLE_ENVIRONMENT must be sandbox or production")
	}
	sdk, err := connect(config.APIKey, options...)
	if err != nil {
		return nil, fmt.Errorf("connecting to Paddle: %w", err)
	}
	return &Service{
		plans: plans, config: config, paddle: sdk,
		verifier: paddle.NewWebhookVerifier(config.WebhookSecret, paddle.VerifierWithTimestampTolerance(webhookTolerance)),
		now:      func() time.Time { return time.Now().UTC() },
	}, nil
}

// Browser is what the checkout page needs to load Paddle. Both values are
// public by design.
type Browser struct {
	ClientToken string
	Environment string
}

// Browser returns the public checkout settings.
func (s *Service) Browser() Browser {
	return Browser{ClientToken: s.config.ClientToken, Environment: s.config.Environment}
}

// Order is what the customer picks: a plan and how it is billed.
type Order struct {
	Plan  postmovoplans.Plan
	Cycle string
}

func (o Order) validate() error {
	if _, sold := postmovoplans.PackageOf(o.Plan); !sold {
		return refuse(http.StatusBadRequest, "Pick a paid plan.")
	}
	if o.Cycle != "monthly" && o.Cycle != "yearly" {
		return refuse(http.StatusBadRequest, "Pick monthly or yearly billing.")
	}
	return nil
}

// transactionIDPattern is what a Paddle transaction ID looks like. Checked here, after
// access, so a refusal does not depend on the value.
var transactionIDPattern = regexp.MustCompile(`^txn_[a-z0-9]+$`)

// price returns the Paddle price of an order. A first subscription can start
// with the free trial; a change never does, and keeps one that is running.
func (s *Service) price(ctx context.Context, order Order, trial bool) (string, error) {
	if err := order.validate(); err != nil {
		return "", err
	}
	key := string(order.Plan) + ":" + order.Cycle
	if trial {
		key += ":" + trialKey
	}
	return s.priceOf(ctx, key)
}

func (s *Service) priceOf(ctx context.Context, key string) (string, error) {
	prices, err := s.prices(ctx)
	if err != nil {
		return "", err
	}
	if prices[key] == "" {
		return "", fmt.Errorf("paddle has no active price %s: run scripts/paddle-catalog.mjs", key)
	}
	return prices[key], nil
}

// prices maps the keys of PostMovo's prices to Paddle's ids.
func (s *Service) prices(ctx context.Context) (map[string]string, error) {
	s.catalogue.Lock()
	defer s.catalogue.Unlock()
	if s.catalogue.prices != nil && s.now().Sub(s.catalogue.loaded) < catalogueLifetime {
		return s.catalogue.prices, nil
	}
	pages, err := s.paddle.ListPrices(ctx, &paddle.ListPricesRequest{
		Status: []string{"active"}, PerPage: paddle.PtrTo(200),
	})
	if err != nil {
		return nil, fmt.Errorf("loading Paddle prices: %w", err)
	}
	prices := map[string]string{}
	err = pages.IterErr(ctx, func(price *paddle.Price) error {
		if key := text(price.CustomData, priceKeyField); key != "" {
			prices[key] = price.ID
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("loading Paddle prices: %w", err)
	}
	s.catalogue.prices, s.catalogue.loaded = prices, s.now()
	return prices, nil
}

func text(data paddle.CustomData, field string) string {
	value, _ := data[field].(string)
	return strings.TrimSpace(value)
}

// Checkout is a prepared payment.
type Checkout struct {
	// TransactionID is the Paddle transaction the browser opens.
	TransactionID string
	// Trial means nothing is charged today: the card is charged when the free
	// trial ends.
	Trial bool
}

// StartCheckout prepares the payment of a first subscription, which starts with
// the free trial when the organization still has it.
func (s *Service) StartCheckout(ctx context.Context, organizationID string, order Order) (Checkout, error) {
	standing, err := s.plans.Standing(ctx, organizationID)
	if err != nil {
		return Checkout{}, err
	}
	if err := boughtInTheApp(standing.Subscription); err != nil {
		return Checkout{}, err
	}
	if standing.Subscription.Live() {
		return Checkout{}, refuse(http.StatusConflict, "You already have a subscription. Change it under Settings › Plans and billing.")
	}
	trial, _, err := s.plans.TrialOffer(ctx, standing)
	if err != nil {
		return Checkout{}, err
	}
	price, err := s.price(ctx, order, trial)
	if err != nil {
		return Checkout{}, err
	}
	transactionID, err := s.newTransaction(ctx, organizationID, price)
	return Checkout{TransactionID: transactionID, Trial: trial}, err
}

// newTransaction prepares a payment for the browser to open.
func (s *Service) newTransaction(ctx context.Context, organizationID, price string) (id string, err error) {
	transaction, err := s.paddle.CreateTransaction(ctx, &paddle.CreateTransactionRequest{
		Items:      []paddle.CreateTransactionItems{*paddle.NewCreateTransactionItemsTransactionItemFromCatalog(&paddle.TransactionItemFromCatalog{PriceID: price, Quantity: 1})},
		CustomData: paddle.CustomData{organizationField: organizationID},
	})
	if err != nil {
		return "", paddleError("creating Paddle transaction", err)
	}
	return transaction.ID, nil
}

// ConfirmCheckout reads the paid transaction from Paddle, so the plan starts, or
// the pack of X posts with a link is there, without waiting for the webhook. A
// payment still in progress changes nothing. linksAdded is true once the pack
// this payment bought is there, whoever added it.
func (s *Service) ConfirmCheckout(ctx context.Context, organizationID, transactionID string) (linksAdded bool, err error) {
	transaction, err := s.transaction(ctx, transactionID)
	if err != nil {
		return false, err
	}
	if text(transaction.CustomData, organizationField) != organizationID {
		return false, refuse(http.StatusNotFound, "This payment belongs to another organization.")
	}
	if transaction.SubscriptionID == nil || *transaction.SubscriptionID == "" {
		return s.addXLinks(ctx, organizationID, transaction)
	}
	return false, s.Sync(ctx, *transaction.SubscriptionID)
}

func (s *Service) transaction(ctx context.Context, id string) (*paddle.Transaction, error) {
	if !transactionIDPattern.MatchString(id) {
		return nil, refuse(http.StatusNotFound, "Payment not found.")
	}
	transaction, err := s.paddle.GetTransaction(ctx, &paddle.GetTransactionRequest{TransactionID: id})
	if err != nil {
		return nil, paddleError("loading Paddle transaction", err)
	}
	return transaction, nil
}

// Change is what changing the subscription costs. Amounts are in the
// currency's smallest unit and include tax.
type Change struct {
	Currency string
	// DueNow is charged at once for the rest of the period.
	DueNow int64
	// Credit is kept for the next invoices when the change makes the plan cheaper.
	Credit int64
	// Renewal is each later payment, the first of them at RenewsAt.
	Renewal  int64
	RenewsAt time.Time
}

// PreviewChange returns what changing the subscription would cost.
func (s *Service) PreviewChange(ctx context.Context, organizationID string, order Order) (Change, error) {
	subscription, price, err := s.changeable(ctx, organizationID, order)
	if err != nil {
		return Change{}, err
	}
	item := paddle.NewPreviewSubscriptionUpdateItemsSubscriptionUpdateItemFromCatalog(&paddle.SubscriptionUpdateItemFromCatalog{PriceID: price, Quantity: 1})
	preview, err := s.paddle.PreviewSubscriptionUpdate(ctx, &paddle.PreviewSubscriptionUpdateRequest{
		SubscriptionID: subscription.ID, Items: paddle.NewPatchField([]paddle.PreviewSubscriptionUpdateItems{*item}),
		ProrationBillingMode: paddle.NewPatchField(changeBilling(subscription)),
	})
	if err != nil {
		return Change{}, paddleError("previewing Paddle subscription", err)
	}
	change := Change{
		Currency: string(preview.CurrencyCode),
		Renewal:  amount(preview.RecurringTransactionDetails.Totals.Total),
		RenewsAt: parseTime(preview.NextBilledAt),
	}
	if now := preview.ImmediateTransaction; now != nil {
		change.DueNow = amount(now.Details.Totals.GrandTotal)
	}
	if summary := preview.UpdateSummary; summary != nil && summary.Result.Action == paddle.UpdateSummaryResultActionCredit {
		change.Credit = amount(summary.Result.Amount)
	}
	return change, nil
}

// changeBilling charges or credits the rest of the period at once. In the free
// trial nothing was paid, so nothing is due before it ends; Paddle takes no
// other mode then.
func changeBilling(subscription postmovoplans.Subscription) paddle.ProrationBillingMode {
	if subscription.Trialing() {
		return paddle.ProrationBillingModeDoNotBill
	}
	return paddle.ProrationBillingModeProratedImmediately
}

// ChangePlan moves the subscription to another plan or billing cycle at once. A
// payment Paddle cannot collect leaves everything as it was.
func (s *Service) ChangePlan(ctx context.Context, organizationID string, order Order) error {
	subscription, price, err := s.changeable(ctx, organizationID, order)
	if err != nil {
		return err
	}
	item := paddle.NewUpdateSubscriptionItemsSubscriptionUpdateItemFromCatalog(&paddle.SubscriptionUpdateItemFromCatalog{PriceID: price, Quantity: 1})
	updated, err := s.paddle.UpdateSubscription(ctx, &paddle.UpdateSubscriptionRequest{
		SubscriptionID: subscription.ID, Items: paddle.NewPatchField([]paddle.UpdateSubscriptionItems{*item}),
		ProrationBillingMode: paddle.NewPatchField(changeBilling(subscription)),
		OnPaymentFailure:     paddle.NewPatchField(paddle.SubscriptionOnPaymentFailurePreventChange),
	})
	if err != nil {
		return paddleError("changing Paddle subscription", err)
	}
	return s.apply(ctx, updated)
}

func (s *Service) changeable(ctx context.Context, organizationID string, order Order) (subscription postmovoplans.Subscription, price string, err error) {
	standing, err := s.chargeable(ctx, organizationID)
	if err != nil {
		return subscription, "", err
	}
	if standing.Plan == order.Plan && standing.BillingCycle == order.Cycle {
		return subscription, "", refuse(http.StatusConflict, "This is the plan you have.")
	}
	price, err = s.price(ctx, order, false)
	return standing.Subscription, price, err
}

// chargeable returns the plan when its subscription takes a change or a
// further charge.
func (s *Service) chargeable(ctx context.Context, organizationID string) (postmovoplans.Standing, error) {
	standing, err := s.live(ctx, organizationID)
	if err != nil {
		return postmovoplans.Standing{}, err
	}
	return standing, inGoodOrder(standing.Subscription)
}

// inGoodOrder refuses to sell anything more on a subscription that is not paid
// or about to end.
func inGoodOrder(subscription postmovoplans.Subscription) error {
	switch {
	case subscription.PastDue():
		return refuse(http.StatusConflict, "The last payment failed. Update your payment method first.")
	case !subscription.EndsAt.IsZero():
		return refuse(http.StatusConflict, "Your subscription is set to end. Keep it first, then change it.")
	}
	return nil
}

func (s *Service) live(ctx context.Context, organizationID string) (postmovoplans.Standing, error) {
	standing, err := s.plans.Standing(ctx, organizationID)
	if err != nil {
		return postmovoplans.Standing{}, err
	}
	if !standing.Subscription.Live() {
		return postmovoplans.Standing{}, refuse(http.StatusConflict, "There is no subscription to change.")
	}
	if err := boughtInTheApp(standing.Subscription); err != nil {
		return postmovoplans.Standing{}, err
	}
	return standing, nil
}

// boughtInTheApp refuses to sell or change a plan that a phone store already
// collects for: the person would pay twice, and Paddle cannot touch it.
func boughtInTheApp(subscription postmovoplans.Subscription) error {
	switch {
	case !subscription.Live():
		return nil
	case subscription.Store == postmovoplans.StoreAppStore:
		return refuse(http.StatusConflict, "This plan was bought in the iPhone app. Change or cancel it in the App Store.")
	case subscription.Store == postmovoplans.StoreGooglePlay:
		return refuse(http.StatusConflict, "This plan was bought in the Android app. Change or cancel it in Google Play.")
	}
	return nil
}

// Cancel ends the subscription when the paid period or the free trial does.
func (s *Service) Cancel(ctx context.Context, organizationID string) error {
	standing, err := s.live(ctx, organizationID)
	if err != nil {
		return err
	}
	if !standing.Subscription.EndsAt.IsZero() {
		return nil
	}
	updated, err := s.paddle.CancelSubscription(ctx, &paddle.CancelSubscriptionRequest{
		SubscriptionID: standing.Subscription.ID, EffectiveFrom: paddle.PtrTo(paddle.EffectiveFromNextBillingPeriod),
	})
	if err != nil {
		return paddleError("canceling Paddle subscription", err)
	}
	return s.apply(ctx, updated)
}

// Keep takes a scheduled cancellation back.
func (s *Service) Keep(ctx context.Context, organizationID string) error {
	standing, err := s.live(ctx, organizationID)
	if err != nil {
		return err
	}
	if standing.Subscription.EndsAt.IsZero() {
		return nil
	}
	updated, err := s.paddle.UpdateSubscription(ctx, &paddle.UpdateSubscriptionRequest{
		SubscriptionID: standing.Subscription.ID, ScheduledChange: paddle.NewNullPatchField[*paddle.SubscriptionScheduledChange](),
	})
	if err != nil {
		return paddleError("keeping Paddle subscription", err)
	}
	return s.apply(ctx, updated)
}

// PaymentMethodURL returns a one-time link to Paddle's page for the card or
// account that pays.
func (s *Service) PaymentMethodURL(ctx context.Context, organizationID string) (string, error) {
	standing, err := s.live(ctx, organizationID)
	if err != nil {
		return "", err
	}
	session, err := s.paddle.CreateCustomerPortalSession(ctx, &paddle.CreateCustomerPortalSessionRequest{
		CustomerID: standing.Subscription.CustomerID, SubscriptionIDs: []string{standing.Subscription.ID},
	})
	if err != nil {
		return "", paddleError("opening Paddle customer portal", err)
	}
	for _, links := range session.URLs.Subscriptions {
		if links.ID == standing.Subscription.ID && links.UpdateSubscriptionPaymentMethod != "" {
			return links.UpdateSubscriptionPaymentMethod, nil
		}
	}
	return session.URLs.General.Overview, nil
}

// SetEmail changes where Paddle sends the organization's invoices.
func (s *Service) SetEmail(ctx context.Context, organizationID, email string) error {
	standing, err := s.plans.Standing(ctx, organizationID)
	if err != nil || standing.Subscription.CustomerID == "" || email == "" {
		return err
	}
	if _, err := s.paddle.UpdateCustomer(ctx, &paddle.UpdateCustomerRequest{CustomerID: standing.Subscription.CustomerID, Email: paddle.NewPatchField(email)}); err != nil {
		return paddleError("changing Paddle customer", err)
	}
	return nil
}

// Invoice is a payment Paddle billed. Total is in the currency's smallest unit.
type Invoice struct {
	ID       string
	Number   string
	BilledAt time.Time
	Total    int64
	Currency string
	Paid     bool
}

// Invoices lists the organization's latest payments, also those of a
// subscription that has ended. Somebody who pays for several organizations is
// one customer to Paddle, so each payment names its own.
func (s *Service) Invoices(ctx context.Context, organizationID string) ([]Invoice, error) {
	standing, err := s.plans.Standing(ctx, organizationID)
	if err != nil || standing.Subscription.CustomerID == "" {
		return nil, err
	}
	pages, err := s.paddle.ListTransactions(ctx, &paddle.ListTransactionsRequest{
		CustomerID: []string{standing.Subscription.CustomerID}, Status: []string{"billed", "paid", "completed", "past_due"},
		OrderBy: paddle.PtrTo("billed_at[DESC]"), PerPage: paddle.PtrTo(maxInvoices),
	})
	if err != nil {
		return nil, paddleError("loading Paddle invoices", err)
	}
	var invoices []Invoice
	err = pages.Iter(ctx, func(transaction *paddle.Transaction) (bool, error) {
		if text(transaction.CustomData, organizationField) == organizationID && transaction.InvoiceNumber != nil && *transaction.InvoiceNumber != "" {
			invoices = append(invoices, Invoice{
				ID: transaction.ID, Number: *transaction.InvoiceNumber, BilledAt: parseTime(transaction.BilledAt),
				Total: amount(transaction.Details.Totals.Total), Currency: string(transaction.CurrencyCode),
				Paid: transaction.Status == paddle.TransactionStatusCompleted || transaction.Status == paddle.TransactionStatusPaid,
			})
		}
		return len(invoices) < maxInvoices, nil
	})
	if err != nil {
		return nil, paddleError("loading Paddle invoices", err)
	}
	return invoices, nil
}

// InvoiceURL returns a short-lived link to an invoice's PDF.
func (s *Service) InvoiceURL(ctx context.Context, organizationID, transactionID string) (string, error) {
	transaction, err := s.transaction(ctx, transactionID)
	if err != nil {
		return "", err
	}
	if text(transaction.CustomData, organizationField) != organizationID {
		return "", refuse(http.StatusNotFound, "Invoice not found.")
	}
	invoice, err := s.paddle.GetTransactionInvoice(ctx, &paddle.GetTransactionInvoiceRequest{TransactionID: transactionID})
	if err != nil {
		return "", paddleError("loading Paddle invoice", err)
	}
	return invoice.URL, nil
}

// HandleWebhook acts on a signed Paddle event. Only the id is taken from it: the
// state comes from Paddle, so repeated and late events are harmless. An error
// asks Paddle to send the event again.
func (s *Service) HandleWebhook(ctx context.Context, body []byte, signature string) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, "/", strings.NewReader(string(body)))
	if err != nil {
		return err
	}
	request.Header.Set("Paddle-Signature", signature)
	if valid, err := s.verifier.Verify(request); err != nil || !valid {
		return ErrInvalidWebhook
	}
	var event struct {
		Type string `json:"event_type"`
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &event); err != nil {
		return ErrInvalidWebhook
	}
	switch {
	case event.Data.ID == "":
		return nil
	case strings.HasPrefix(event.Type, "subscription."):
		return s.Sync(ctx, event.Data.ID)
	case event.Type == "transaction.completed":
		return s.syncXLinks(ctx, event.Data.ID)
	}
	return nil
}

// Sync reads a subscription from Paddle and stores the plan it pays for.
func (s *Service) Sync(ctx context.Context, subscriptionID string) error {
	subscription, err := s.paddle.GetSubscription(ctx, &paddle.GetSubscriptionRequest{SubscriptionID: subscriptionID})
	if err != nil {
		return paddleError("loading Paddle subscription", err)
	}
	return s.apply(ctx, subscription)
}

func (s *Service) apply(ctx context.Context, subscription *paddle.Subscription) error {
	order, sold := paidFor(subscription)
	if !sold {
		slog.WarnContext(ctx, "Paddle subscription is not a PostMovo plan", "subscription", subscription.ID)
		return nil
	}
	organizationID, err := s.organization(ctx, subscription.ID, subscription.CustomData)
	if err != nil {
		return err
	}
	if organizationID == "" {
		slog.ErrorContext(ctx, "Paddle subscription belongs to no organization", "subscription", subscription.ID, "status", subscription.Status)
		return nil
	}
	state := postmovoplans.Subscription{
		Store: postmovoplans.StorePaddle, ID: subscription.ID, CustomerID: subscription.CustomerID, Status: string(subscription.Status),
		UpdatedAt: parseTime(&subscription.UpdatedAt), RenewsAt: parseTime(subscription.NextBilledAt),
	}
	if change := subscription.ScheduledChange; change != nil && change.Action == paddle.ScheduledChangeActionCancel {
		state.EndsAt = parseTime(&change.EffectiveAt)
	}
	err = s.plans.ApplySubscription(ctx, organizationID, state, order.Plan, order.Cycle)
	if !errors.Is(err, postmovoplans.ErrOtherSubscription) {
		return err
	}
	// Paid twice, from two open checkouts or here and in the phone app. The
	// first one stays; this payment has to be refunded in Paddle by hand.
	slog.ErrorContext(ctx, "second Paddle subscription canceled, refund its payment", "subscription", subscription.ID, "organization", organizationID)
	if _, err := s.paddle.CancelSubscription(ctx, &paddle.CancelSubscriptionRequest{SubscriptionID: subscription.ID, EffectiveFrom: paddle.PtrTo(paddle.EffectiveFromImmediately)}); err != nil {
		return paddleError("canceling second Paddle subscription", err)
	}
	return nil
}

// organization returns who pays: the organization the subscription is stored
// for, or the one the checkout was opened for. It is empty when there is none.
func (s *Service) organization(ctx context.Context, subscriptionID string, data paddle.CustomData) (string, error) {
	organizationID, err := s.plans.OrganizationOfSubscription(ctx, subscriptionID)
	if err != nil {
		return "", err
	}
	if organizationID == "" {
		organizationID = text(data, organizationField)
	}
	exists, err := s.plans.OrganizationExists(ctx, organizationID)
	if err != nil || !exists {
		return "", err
	}
	return organizationID, nil
}

// paidFor reads the plan and its billing cycle from the subscription's price. It
// answers false for a subscription without one of PostMovo's prices.
func paidFor(subscription *paddle.Subscription) (Order, bool) {
	for _, item := range subscription.Items {
		parts := strings.Split(text(item.Price.CustomData, priceKeyField), ":")
		if len(parts) < 2 {
			continue
		}
		order := Order{Plan: postmovoplans.Plan(parts[0]), Cycle: parts[1]}
		if order.validate() == nil {
			return order, true
		}
	}
	return Order{}, false
}

func amount(value string) int64 {
	parsed, _ := strconv.ParseInt(value, 10, 64)
	return parsed
}

func parseTime(value *string) time.Time {
	if value == nil {
		return time.Time{}
	}
	parsed, err := time.Parse(time.RFC3339, *value)
	if err != nil {
		return time.Time{}
	}
	return parsed.UTC()
}

var lockedCodes = []string{
	"subscription_locked_renewal", "subscription_locked_processing",
	"subscription_locked_pending_changes", "subscription_locked_consent_review_period",
}

// paddleError turns what the customer can act on into words for them.
func paddleError(action string, err error) error {
	var problem *paddleerr.Error
	if errors.As(err, &problem) {
		switch {
		case slices.Contains(lockedCodes, problem.Code):
			return refuse(http.StatusConflict, "Paddle is working on this subscription. Try again in half an hour.")
		case problem.Code == "subscription_payment_declined":
			return refuse(http.StatusPaymentRequired, "The payment was declined, so nothing changed. Update your payment method and try again.")
		case problem.Code == "customer_already_exists":
			return refuse(http.StatusConflict, "Another subscription already uses this email address.")
		case strings.HasPrefix(problem.Code, "customer_email_"):
			return refuse(http.StatusBadRequest, "Paddle does not accept this email address.")
		}
	}
	return fmt.Errorf("%s: %w", action, err)
}
