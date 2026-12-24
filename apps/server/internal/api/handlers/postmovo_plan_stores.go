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
	"github.com/openpost/backend/internal/services/postmovoplans"
	"github.com/openpost/backend/internal/services/postmovostores"
	"github.com/openpost/backend/internal/services/workspaceaccess"
)

// Plans bought in the phone app. The routes are for that app alone and stay out
// of the public API description.

type phoneStores struct {
	// Open names the stores that sell plans here.
	Open []postmovoplans.Store `json:"open"`
	// Account goes into the purchase, so that it names who it pays for. Only for
	// callers who can manage the plan.
	Account string         `json:"account,omitempty"`
	Next    *phonePlanNext `json:"next,omitempty"`
}

// phonePlanNext is the smaller plan that follows when the paid period ends.
type phonePlanNext struct {
	Plan         string    `json:"plan"`
	Channels     int       `json:"channels"`
	BillingCycle string    `json:"billing_cycle"`
	At           time.Time `json:"at"`
}

func (h *PlansHandler) phoneStores(ctx context.Context, standing postmovoplans.Standing, canManage bool) (any, error) {
	if h.stores == nil {
		return nil, nil
	}
	offer, err := h.stores.Offer(ctx, standing)
	if err != nil {
		return nil, err
	}
	out := phoneStores{Open: offer.Open}
	if canManage {
		out.Account = standing.OrganizationID
	}
	if next := offer.Next; next != nil {
		out.Next = &phonePlanNext{Plan: string(next.Plan), Channels: next.Channels, BillingCycle: next.Cycle, At: next.At}
	}
	return out, nil
}

type storePurchaseInput struct {
	ID   string `path:"id"`
	Body struct {
		Store string `json:"store" enum:"app_store,google_play"`
		Proof string `json:"proof" minLength:"1" maxLength:"32768" doc:"Apple's signed transaction or Google's purchase token"`
	}
}

func (h *PlansHandler) registerStoreRoutes(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "claim-store-purchase", Method: http.MethodPost, Path: "/workspaces/{id}/plan/store-purchase",
		Summary: "Give the organization the plan bought in the phone app", Tags: []string{tagWorkspaces}, Hidden: true,
		Middlewares: huma.Middlewares{middleware.AuthMiddleware(api, h.auth)},
		Errors:      []int{403, 404, 409, 422, 501, 502},
	}, h.claimStorePurchase)
}

func (h *PlansHandler) claimStorePurchase(ctx context.Context, input *storePurchaseInput) (*PlanOutput, error) {
	if middleware.GetSessionID(ctx) == "" {
		return nil, huma.Error403Forbidden("Sign in to PostMovo to manage the plan.")
	}
	userID := middleware.GetUserID(ctx)
	if err := requireWorkspaceLevel(ctx, h.db, input.ID, userID, workspaceaccess.LevelAdminister); err != nil {
		return nil, err
	}
	if h.plans == nil {
		return nil, storeProblem(ctx, postmovostores.ErrClosed)
	}
	organizationID, err := h.plans.OrganizationOfWorkspace(ctx, input.ID)
	if err != nil {
		return nil, planLoadError(err)
	}
	if err := h.stores.Claim(ctx, organizationID, postmovoplans.Store(input.Body.Store), input.Body.Proof); err != nil {
		return nil, storeProblem(ctx, err)
	}
	standing, err := h.plans.Standing(ctx, organizationID)
	if err != nil {
		return nil, planLoadError(err)
	}
	return h.output(ctx, input.ID, userID, standing)
}

func storeProblem(ctx context.Context, err error) error {
	if refusal := (*postmovostores.Refusal)(nil); errors.As(err, &refusal) {
		return newProblem(refusal.Status, refusal.Code, refusal.Message)
	}
	slog.ErrorContext(ctx, "store purchase could not be checked", "error", err)
	return huma.Error502BadGateway("The store did not answer. Try again in a minute.")
}

// registerStoreNotifications takes the stores' own messages. Both are proven by
// a signature, not by a session.
func (h *PlansHandler) registerStoreNotifications(e *echo.Echo) {
	if h.stores == nil {
		return
	}
	e.POST("/api/v1/plans/app-store/notifications", func(c echo.Context) error {
		return storeNotification(c, h.stores.AppStoreNotification)
	})
	e.POST(postmovostores.PushPath, func(c echo.Context) error {
		return storeNotification(c, func(ctx context.Context, body []byte) error {
			return h.stores.GooglePlayNotification(ctx, c.Request().Header.Get("Authorization"), body)
		})
	})
}

func storeNotification(c echo.Context, handle func(context.Context, []byte) error) error {
	body, err := io.ReadAll(http.MaxBytesReader(c.Response(), c.Request().Body, maxPlanWebhookBytes))
	if err != nil {
		return c.NoContent(http.StatusBadRequest)
	}
	ctx := c.Request().Context()
	switch err := handle(ctx, body); {
	case errors.Is(err, postmovostores.ErrInvalidNotification):
		return c.NoContent(http.StatusUnauthorized)
	case err != nil:
		slog.ErrorContext(ctx, "store notification failed", "error", err)
		return c.NoContent(http.StatusInternalServerError)
	}
	return c.NoContent(http.StatusOK)
}
