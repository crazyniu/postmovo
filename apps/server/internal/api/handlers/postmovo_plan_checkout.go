package handlers

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/labstack/echo/v4"

	"github.com/openpost/backend/internal/api/middleware"
	"github.com/openpost/backend/internal/services/postmovobilling"
	"github.com/openpost/backend/internal/services/postmovoplans"
	"github.com/openpost/backend/internal/services/workspaceaccess"
)

// Buying, changing and ending a plan. Everything here needs workspace admin
// access and a signed-in person: an API key cannot spend money.

const maxPlanWebhookBytes = 1 << 20

type PlanOrder struct {
	Plan         string `json:"plan" enum:"essentials,team,agency"`
	BillingCycle string `json:"billing_cycle" enum:"monthly,yearly"`
}

func (o PlanOrder) order() postmovobilling.Order {
	return postmovobilling.Order{Plan: postmovoplans.Plan(o.Plan), Cycle: o.BillingCycle}
}

type PlanOrderInput struct {
	ID   string `path:"id" doc:"Workspace ID"`
	Body PlanOrder
}

type PlanCheckoutOutput struct {
	Body struct {
		TransactionID string `json:"transaction_id" doc:"Paddle transaction the browser opens"`
		Email         string `json:"email" doc:"Billing email the checkout starts with"`
		Trial         bool   `json:"trial" doc:"Nothing is charged today: the free trial comes first and the card is charged when it ends"`
	}
}

type ConfirmPlanCheckoutInput struct {
	ID   string `path:"id" doc:"Workspace ID"`
	Body struct {
		TransactionID string `json:"transaction_id" maxLength:"64"`
	}
}

type PlanChangePreviewOutput struct {
	Body struct {
		Currency string     `json:"currency" doc:"ISO 4217 code"`
		DueNow   int64      `json:"due_now" doc:"Charged at once, in the currency's smallest unit, tax included"`
		Credit   int64      `json:"credit" doc:"Kept for the next invoices, in the currency's smallest unit"`
		Renewal  int64      `json:"renewal" doc:"Each later payment, in the currency's smallest unit, tax included"`
		RenewsAt *time.Time `json:"renews_at,omitempty"`
	}
}

type PlanCostOutput struct {
	Body struct {
		Currency string `json:"currency" doc:"ISO 4217 code"`
		Total    int64  `json:"total" doc:"In the currency's smallest unit, tax included"`
	}
}

type PlanLinkOutput struct {
	Body struct {
		URL string `json:"url" doc:"Short-lived link"`
	}
}

type PlanInvoice struct {
	ID       string     `json:"id" doc:"Paddle transaction ID"`
	Number   string     `json:"number"`
	BilledAt *time.Time `json:"billed_at,omitempty"`
	Total    int64      `json:"total" doc:"In the currency's smallest unit, tax included"`
	Currency string     `json:"currency" doc:"ISO 4217 code"`
	Paid     bool       `json:"paid"`
}

type PlanInvoicesOutput struct {
	Body []PlanInvoice
}

type PlanInvoiceInput struct {
	ID            string `path:"id" doc:"Workspace ID"`
	TransactionID string `path:"transaction_id" maxLength:"64" doc:"Paddle transaction ID"`
}

type PlanCheckoutConfigOutput struct {
	Body struct {
		ClientToken string `json:"client_token" doc:"Paddle's public token for the browser"`
		Environment string `json:"environment" enum:"sandbox,production"`
	}
}

func (h *PlansHandler) registerCheckoutRoutes(api huma.API) {
	operation := func(id, method, path, summary, description string) huma.Operation {
		return huma.Operation{
			OperationID: id, Method: method, Path: path, Summary: summary, Description: description,
			Tags:        []string{tagWorkspaces},
			Middlewares: huma.Middlewares{middleware.AuthMiddleware(api, h.auth)},
			Errors:      []int{400, 402, 403, 404, 409, 501, 502},
		}
	}
	huma.Register(api, operation("start-plan-checkout", http.MethodPost, "/workspaces/{id}/plan/checkout",
		"Start buying a plan", "Prepares the payment of the organization's first subscription, which starts with the free trial when it still has one, and returns the Paddle transaction to open in the browser."), h.startCheckout)
	huma.Register(api, operation("confirm-plan-checkout", http.MethodPost, "/workspaces/{id}/plan/checkout/confirm",
		"Confirm a paid checkout", "Reads the transaction from Paddle and starts the plan, or adds the pack, when it is paid. Returns the plan either way."), h.confirmCheckout)
	huma.Register(api, operation("preview-plan-change", http.MethodPost, "/workspaces/{id}/plan/change/preview",
		"Preview changing the plan", "What moving the subscription to another plan or billing cycle costs now and at each renewal. In the free trial nothing is due before it ends."), h.previewChange)
	huma.Register(api, operation("change-plan", http.MethodPost, "/workspaces/{id}/plan/change",
		"Change the plan", "Moves the subscription at once and charges or credits the rest of the period. A declined payment changes nothing."), h.changePlan)
	huma.Register(api, operation("preview-x-links", http.MethodPost, "/workspaces/{id}/plan/x-links/preview",
		"Preview more X posts with a link", "What a pack of X posts with a link costs the organization."), h.previewXLinks)
	huma.Register(api, operation("buy-x-links", http.MethodPost, "/workspaces/{id}/plan/x-links",
		"Buy more X posts with a link", "Charges a pack once to the subscription's payment method, also in the free trial, and adds it. A declined payment changes nothing."), h.buyXLinks)
	huma.Register(api, operation("checkout-x-links", http.MethodPost, "/workspaces/{id}/plan/x-links/checkout",
		"Pay for more X posts with a link in the browser", "Prepares the one-time payment of a pack for a plan bought in the phone app, which has no payment method here, and returns the Paddle transaction to open in the browser. Confirm it like a plan's checkout."), h.checkoutXLinks)
	huma.Register(api, operation("preview-paid-plan", http.MethodPost, "/workspaces/{id}/plan/start/preview",
		"Preview ending the free trial now", "What the first month or year costs the organization."), h.previewStart)
	huma.Register(api, operation("start-paid-plan", http.MethodPost, "/workspaces/{id}/plan/start",
		"End the free trial now", "Charges the first month or year now, so that the plan has everything a paid one has. A plan that is paid already stays as it is."), h.startPlan)
	huma.Register(api, operation("cancel-plan", http.MethodPost, "/workspaces/{id}/plan/cancel",
		"Cancel the subscription", "The plan stays until the paid period or the free trial ends. Nothing is charged afterwards."), h.cancelPlan)
	huma.Register(api, operation("keep-plan", http.MethodPost, "/workspaces/{id}/plan/keep",
		"Take a cancellation back", "Keeps a subscription that is set to end with the paid period."), h.keepPlan)
	huma.Register(api, operation("open-plan-payment-method", http.MethodPost, "/workspaces/{id}/plan/payment-method",
		"Change how the plan is paid", "Returns a one-time link to Paddle's page for the payment method."), h.paymentMethod)
	huma.Register(api, operation("list-plan-invoices", http.MethodGet, "/workspaces/{id}/plan/invoices",
		"List invoices", "The latest payments of the organization's subscription, newest first."), h.invoices)
	huma.Register(api, operation("open-plan-invoice", http.MethodPost, "/workspaces/{id}/plan/invoices/{transaction_id}/link",
		"Open an invoice", "Returns a short-lived link to the invoice's PDF."), h.invoiceLink)
	huma.Register(api, huma.Operation{
		OperationID: "get-plan-checkout-config", Method: http.MethodGet, Path: "/plan-checkout-config",
		Summary:     "Get the public checkout settings",
		Description: "What the checkout page needs to load Paddle. Public: Paddle's payment links open for people who are not signed in.",
		Tags:        []string{tagWorkspaces},
		Errors:      []int{501},
	}, h.checkoutConfig)
}

// RegisterWebhook takes the events of Paddle and the phone stores. The signature is over the raw body,
// so the route is outside the API framework.
func (h *PlansHandler) RegisterWebhook(e *echo.Echo) {
	if h.billing != nil {
		e.POST("/api/v1/plans/paddle/webhook", h.paddleWebhook)
	}
	h.registerStoreNotifications(e)
}

func (h *PlansHandler) paddleWebhook(c echo.Context) error {
	body, err := io.ReadAll(http.MaxBytesReader(c.Response(), c.Request().Body, maxPlanWebhookBytes))
	if err != nil {
		return c.NoContent(http.StatusBadRequest)
	}
	ctx := c.Request().Context()
	err = h.billing.HandleWebhook(ctx, body, c.Request().Header.Get("Paddle-Signature"))
	switch {
	case errors.Is(err, postmovobilling.ErrInvalidWebhook):
		return c.NoContent(http.StatusUnauthorized)
	case err != nil:
		slog.ErrorContext(ctx, "Paddle webhook failed", "error", err)
		return c.NoContent(http.StatusInternalServerError)
	}
	return c.NoContent(http.StatusOK)
}

// billingOrganization checks that the caller may spend the organization's
// money and that plans can be bought here.
func (h *PlansHandler) billingOrganization(ctx context.Context, workspaceID string) (string, error) {
	if middleware.GetSessionID(ctx) == "" {
		return "", huma.Error403Forbidden("Sign in to PostMovo to manage the plan.")
	}
	if err := requireWorkspaceLevel(ctx, h.db, workspaceID, middleware.GetUserID(ctx), workspaceaccess.LevelAdminister); err != nil {
		return "", err
	}
	if h.billing == nil {
		return "", huma.Error501NotImplemented("Paid plans are not on sale here yet.")
	}
	organizationID, err := h.plans.OrganizationOfWorkspace(ctx, workspaceID)
	if err != nil {
		return "", planLoadError(err)
	}
	return organizationID, nil
}

// planAfter returns the plan once the billing step is done.
func (h *PlansHandler) planAfter(ctx context.Context, workspaceID, organizationID string, err error) (*PlanOutput, error) {
	if err != nil {
		return nil, planBillingError(ctx, err)
	}
	standing, err := h.plans.Standing(ctx, organizationID)
	if err != nil {
		return nil, planLoadError(err)
	}
	return h.output(ctx, workspaceID, middleware.GetUserID(ctx), standing)
}

func planBillingError(ctx context.Context, err error) error {
	if refusal := (*postmovobilling.CustomerError)(nil); errors.As(err, &refusal) {
		return huma.NewError(refusal.Status, refusal.Message)
	}
	slog.ErrorContext(ctx, "plan billing failed", "error", err)
	return huma.Error502BadGateway("The payment service did not answer. Try again in a minute.")
}

func planTime(value time.Time) *time.Time {
	if value.IsZero() {
		return nil
	}
	return &value
}

func (h *PlansHandler) startCheckout(ctx context.Context, input *PlanOrderInput) (*PlanCheckoutOutput, error) {
	organizationID, err := h.billingOrganization(ctx, input.ID)
	if err != nil {
		return nil, err
	}
	checkout, err := h.billing.StartCheckout(ctx, organizationID, input.Body.order())
	return h.openCheckout(ctx, organizationID, checkout, err)
}

// openCheckout returns a prepared payment with the address it starts with.
func (h *PlansHandler) openCheckout(ctx context.Context, organizationID string, checkout postmovobilling.Checkout, err error) (*PlanCheckoutOutput, error) {
	if err != nil {
		return nil, planBillingError(ctx, err)
	}
	standing, err := h.plans.Standing(ctx, organizationID)
	if err != nil {
		return nil, planLoadError(err)
	}
	contact, err := h.plans.Contact(ctx, organizationID, standing.BillingEmail)
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to load the billing email")
	}
	output := &PlanCheckoutOutput{}
	output.Body.TransactionID, output.Body.Trial, output.Body.Email = checkout.TransactionID, checkout.Trial, contact.Email
	return output, nil
}

func (h *PlansHandler) confirmCheckout(ctx context.Context, input *ConfirmPlanCheckoutInput) (*PlanOutput, error) {
	organizationID, err := h.billingOrganization(ctx, input.ID)
	if err != nil {
		return nil, err
	}
	added, err := h.billing.ConfirmCheckout(ctx, organizationID, input.Body.TransactionID)
	return h.planAfterXLinks(ctx, input.ID, organizationID, added, err)
}

func (h *PlansHandler) previewChange(ctx context.Context, input *PlanOrderInput) (*PlanChangePreviewOutput, error) {
	organizationID, err := h.billingOrganization(ctx, input.ID)
	if err != nil {
		return nil, err
	}
	change, err := h.billing.PreviewChange(ctx, organizationID, input.Body.order())
	if err != nil {
		return nil, planBillingError(ctx, err)
	}
	output := &PlanChangePreviewOutput{}
	output.Body.Currency = change.Currency
	output.Body.DueNow, output.Body.Credit, output.Body.Renewal = change.DueNow, change.Credit, change.Renewal
	output.Body.RenewsAt = planTime(change.RenewsAt)
	return output, nil
}

func (h *PlansHandler) changePlan(ctx context.Context, input *PlanOrderInput) (*PlanOutput, error) {
	organizationID, err := h.billingOrganization(ctx, input.ID)
	if err != nil {
		return nil, err
	}
	return h.planAfter(ctx, input.ID, organizationID, h.billing.ChangePlan(ctx, organizationID, input.Body.order()))
}

func (h *PlansHandler) previewStart(ctx context.Context, input *WorkspacePlanInput) (*PlanCostOutput, error) {
	organizationID, err := h.billingOrganization(ctx, input.ID)
	if err != nil {
		return nil, err
	}
	cost, err := h.billing.PreviewStart(ctx, organizationID)
	return planCost(ctx, cost, err)
}

func (h *PlansHandler) startPlan(ctx context.Context, input *WorkspacePlanInput) (*PlanOutput, error) {
	organizationID, err := h.billingOrganization(ctx, input.ID)
	if err != nil {
		return nil, err
	}
	return h.planAfter(ctx, input.ID, organizationID, h.billing.Start(ctx, organizationID))
}

func (h *PlansHandler) cancelPlan(ctx context.Context, input *WorkspacePlanInput) (*PlanOutput, error) {
	organizationID, err := h.billingOrganization(ctx, input.ID)
	if err != nil {
		return nil, err
	}
	return h.planAfter(ctx, input.ID, organizationID, h.billing.Cancel(ctx, organizationID))
}

func (h *PlansHandler) keepPlan(ctx context.Context, input *WorkspacePlanInput) (*PlanOutput, error) {
	organizationID, err := h.billingOrganization(ctx, input.ID)
	if err != nil {
		return nil, err
	}
	return h.planAfter(ctx, input.ID, organizationID, h.billing.Keep(ctx, organizationID))
}

func (h *PlansHandler) paymentMethod(ctx context.Context, input *WorkspacePlanInput) (*PlanLinkOutput, error) {
	organizationID, err := h.billingOrganization(ctx, input.ID)
	if err != nil {
		return nil, err
	}
	return planLink(ctx, func() (string, error) { return h.billing.PaymentMethodURL(ctx, organizationID) })
}

func (h *PlansHandler) invoices(ctx context.Context, input *WorkspacePlanInput) (*PlanInvoicesOutput, error) {
	organizationID, err := h.billingOrganization(ctx, input.ID)
	if err != nil {
		return nil, err
	}
	invoices, err := h.billing.Invoices(ctx, organizationID)
	if err != nil {
		return nil, planBillingError(ctx, err)
	}
	output := &PlanInvoicesOutput{Body: make([]PlanInvoice, 0, len(invoices))}
	for _, invoice := range invoices {
		output.Body = append(output.Body, PlanInvoice{
			ID: invoice.ID, Number: invoice.Number, BilledAt: planTime(invoice.BilledAt),
			Total: invoice.Total, Currency: invoice.Currency, Paid: invoice.Paid,
		})
	}
	return output, nil
}

func (h *PlansHandler) invoiceLink(ctx context.Context, input *PlanInvoiceInput) (*PlanLinkOutput, error) {
	organizationID, err := h.billingOrganization(ctx, input.ID)
	if err != nil {
		return nil, err
	}
	return planLink(ctx, func() (string, error) { return h.billing.InvoiceURL(ctx, organizationID, input.TransactionID) })
}

func planCost(ctx context.Context, cost postmovobilling.Cost, err error) (*PlanCostOutput, error) {
	if err != nil {
		return nil, planBillingError(ctx, err)
	}
	output := &PlanCostOutput{}
	output.Body.Currency, output.Body.Total = cost.Currency, cost.Total
	return output, nil
}

func planLink(ctx context.Context, load func() (string, error)) (*PlanLinkOutput, error) {
	url, err := load()
	if err != nil {
		return nil, planBillingError(ctx, err)
	}
	output := &PlanLinkOutput{}
	output.Body.URL = url
	return output, nil
}

func (h *PlansHandler) checkoutConfig(context.Context, *struct{}) (*PlanCheckoutConfigOutput, error) {
	if h.billing == nil {
		return nil, huma.Error501NotImplemented("Paid plans are not on sale here yet.")
	}
	browser := h.billing.Browser()
	output := &PlanCheckoutConfigOutput{}
	output.Body.ClientToken, output.Body.Environment = browser.ClientToken, browser.Environment
	return output, nil
}
