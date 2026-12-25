package handlers

// PostMovo fork: webhooks a workspace owns. The web app and API keys manage
// the same endpoints; delivery lives in services/workspacewebhooks.

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/api/middleware"
	"github.com/openpost/backend/internal/models"
	servicecrypto "github.com/openpost/backend/internal/services/crypto"
	"github.com/openpost/backend/internal/services/workspaceaccess"
	"github.com/openpost/backend/internal/services/workspacewebhooks"
)

const tagWebhooks = "Webhooks"

type WebhooksHandler struct {
	db       *bun.DB
	auth     middleware.Authenticator
	webhooks *workspacewebhooks.Service
}

func NewWebhooksHandler(db *bun.DB, auth middleware.Authenticator, encryptor *servicecrypto.TokenEncryptor) *WebhooksHandler {
	return &WebhooksHandler{db: db, auth: auth, webhooks: workspacewebhooks.New(db, encryptor)}
}

// Webhook is an endpoint as the API shows it.
type Webhook struct {
	ID                  string     `json:"id"`
	WorkspaceID         string     `json:"workspace_id"`
	Name                string     `json:"name" doc:"What the workspace calls it; empty when it has no name"`
	URL                 string     `json:"url"`
	HeaderNames         []string   `json:"header_names" doc:"The headers added to every request. Their values are not returned"`
	Events              []string   `json:"events" doc:"Subscribed event types"`
	Enabled             bool       `json:"enabled"`
	Failing             bool       `json:"failing" doc:"Recent deliveries keep failing"`
	ConsecutiveFailures int        `json:"consecutive_failures"`
	PausedAt            *time.Time `json:"paused_at,omitempty" doc:"Set while PostMovo keeps the endpoint off because it failed for a day. Turning it on again clears it"`
	LastDeliveryAt      *time.Time `json:"last_delivery_at,omitempty"`
	CreatedAt           time.Time  `json:"created_at"`
}

func (h *WebhooksHandler) response(webhook models.WorkspaceWebhook) (Webhook, error) {
	headers, err := h.webhooks.HeaderNames(webhook)
	if err != nil {
		return Webhook{}, webhookError(err)
	}
	out := Webhook{
		ID: webhook.ID, WorkspaceID: webhook.WorkspaceID, Name: webhook.Name, URL: webhook.URL, HeaderNames: append([]string{}, headers...), Events: workspacewebhooks.EventTypes(webhook),
		Enabled: webhook.Enabled, Failing: workspacewebhooks.Failing(webhook), ConsecutiveFailures: webhook.ConsecutiveFailures,
		CreatedAt: webhook.CreatedAt,
	}
	if !webhook.LastDeliveryAt.IsZero() {
		out.LastDeliveryAt = &webhook.LastDeliveryAt
	}
	if !webhook.PausedAt.IsZero() {
		out.PausedAt = &webhook.PausedAt
	}
	return out, nil
}

// ListedWebhook is an endpoint with how its deliveries went lately.
type ListedWebhook struct {
	Webhook
	Delivered int `json:"delivered_7d" doc:"Deliveries of the last 7 days that arrived"`
	Failed    int `json:"failed_7d" doc:"Deliveries of the last 7 days that failed"`
}

type WebhookListOutput struct {
	Body struct {
		Webhooks []ListedWebhook `json:"webhooks"`
		Events   []string        `json:"events" doc:"Event types an endpoint can subscribe to"`
	}
}

type WebhookOutput struct {
	Body Webhook
}

// CreatedWebhookOutput is an endpoint with a secret that was just made.
type CreatedWebhookOutput struct {
	Body struct {
		Webhook
		Secret string `json:"secret" doc:"Signing secret; returned only now"`
	}
}

type WebhookWorkspaceInput struct {
	WorkspaceID string `query:"workspace_id" required:"true" doc:"Workspace ID"`
}

type CreateWebhookInput struct {
	Body struct {
		WorkspaceID string                            `json:"workspace_id" minLength:"1"`
		Name        string                            `json:"name,omitempty" maxLength:"60" doc:"What to call it"`
		URL         string                            `json:"url" minLength:"1" maxLength:"2048" doc:"A public https URL"`
		Events      []string                          `json:"events" minItems:"1" doc:"Event types to send"`
		Headers     []workspacewebhooks.WebhookHeader `json:"headers,omitempty" maxItems:"10" doc:"Headers to add to every request, such as a key your server asks for"`
	}
}

type UpdateWebhookInput struct {
	ID   string `path:"id"`
	Body struct {
		WorkspaceID string                            `json:"workspace_id" minLength:"1"`
		Name        *string                           `json:"name,omitempty" maxLength:"60"`
		URL         *string                           `json:"url,omitempty" maxLength:"2048"`
		Events      []string                          `json:"events,omitempty"`
		Enabled     *bool                             `json:"enabled,omitempty"`
		Headers     []workspacewebhooks.WebhookHeader `json:"headers,omitempty" maxItems:"10" doc:"Replaces all of them; an empty list takes them away"`
	}
}

type WebhookIDInput struct {
	ID          string `path:"id"`
	WorkspaceID string `query:"workspace_id" required:"true" doc:"Workspace ID"`
}

type WebhookDeliveriesInput struct {
	WorkspaceID string `query:"workspace_id" required:"true" doc:"Workspace ID"`
	WebhookID   string `query:"webhook_id" doc:"Only this endpoint's deliveries"`
	Limit       int    `query:"limit" minimum:"0" maximum:"100" doc:"At most this many, newest first (default 20)"`
}

// WebhookDelivery is one event sent, or waiting to be sent, to an endpoint.
type WebhookDelivery struct {
	ID             string     `json:"id"`
	WebhookID      string     `json:"webhook_id"`
	EventID        string     `json:"event_id"`
	EventType      string     `json:"event_type"`
	Status         string     `json:"status" enum:"pending,delivered,failed,cancelled"`
	AttemptCount   int        `json:"attempt_count"`
	ResponseStatus int        `json:"response_status,omitempty" doc:"The endpoint's last HTTP status"`
	LastError      string     `json:"last_error,omitempty"`
	DeliveredAt    *time.Time `json:"delivered_at,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
}

func deliveryResponse(delivery models.WorkspaceWebhookDelivery) WebhookDelivery {
	out := WebhookDelivery{
		ID: delivery.ID, WebhookID: delivery.WebhookID, EventID: delivery.EventID, EventType: delivery.EventType,
		Status: delivery.Status, AttemptCount: delivery.AttemptCount, ResponseStatus: delivery.ResponseStatus,
		LastError: delivery.LastError, CreatedAt: delivery.CreatedAt,
	}
	if !delivery.DeliveredAt.IsZero() {
		out.DeliveredAt = &delivery.DeliveredAt
	}
	return out
}

type WebhookDeliveryDetailOutput struct {
	Body struct {
		WebhookDelivery
		URL          string   `json:"url" doc:"Where it goes"`
		HeaderNames  []string `json:"header_names" doc:"The headers the endpoint adds. Their values are not returned"`
		Payload      string   `json:"payload" doc:"The JSON body as it is sent"`
		ResponseBody string   `json:"response_body,omitempty" doc:"The start of the endpoint's last answer, up to 4096 bytes"`
	}
}

type WebhookDeliveriesOutput struct {
	Body struct {
		Deliveries []WebhookDelivery `json:"deliveries"`
	}
}

type ResendWebhookDeliveryInput struct {
	ID   string `path:"id"`
	Body struct {
		WorkspaceID string `json:"workspace_id" minLength:"1"`
	}
}

// WebhookActionInput names an endpoint to do something with.
type WebhookActionInput struct {
	ID   string `path:"id"`
	Body struct {
		WorkspaceID string `json:"workspace_id" minLength:"1"`
	}
}

type WebhookDeliveryOutput struct {
	Body WebhookDelivery
}

func (h *WebhooksHandler) RegisterRoutes(api huma.API) {
	auth := huma.Middlewares{middleware.AuthMiddleware(api, h.auth)}
	op := func(id, method, path, summary, description string, errs ...int) huma.Operation {
		return huma.Operation{OperationID: id, Method: method, Path: path, Summary: summary, Description: description,
			Tags: []string{tagWebhooks}, Middlewares: auth, Errors: append([]int{403}, errs...)}
	}
	huma.Register(api, op("list-webhooks", http.MethodGet, "/webhooks", "List webhooks",
		"Lists the workspace's webhook endpoints and the events they can subscribe to.", 400), h.list)
	huma.Register(api, op("create-webhook", http.MethodPost, "/webhooks", "Add a webhook",
		"Adds an https endpoint that receives signed events. The signing secret is returned only in this response. Each request carries X-PostMovo-Signature: v1= followed by the hex HMAC-SHA256 of timestamp + \".\" + body, keyed with the secret, with the timestamp in X-PostMovo-Timestamp.", 400, 409), h.create)
	huma.Register(api, op("update-webhook", http.MethodPatch, "/webhooks/{id}", "Change a webhook",
		"Changes an endpoint's name, URL, events, headers, or whether it is on. Turning it back on clears its failure count. Another URL needs the header values again, or an empty list of headers.", 400, 404), h.update)
	huma.Register(api, op("renew-webhook-secret", http.MethodPost, "/webhooks/{id}/secret", "Make a new signing secret",
		"Gives an endpoint another signing secret and returns it only in this response. The old one stops at once: every later request, a retry included, is signed with the new one.", 404), h.renewSecret)
	huma.Register(api, op("delete-webhook", http.MethodDelete, "/webhooks/{id}", "Delete a webhook",
		"Deletes an endpoint and its delivery history.", 404), h.delete)
	huma.Register(api, op("list-webhook-deliveries", http.MethodGet, "/webhooks/deliveries", "List webhook deliveries",
		"Lists recent deliveries, newest first.", 400), h.deliveries)
	huma.Register(api, op("get-webhook-delivery", http.MethodGet, "/webhooks/deliveries/{id}", "Get a webhook delivery",
		"One delivery with what was sent and what the endpoint answered.", 404), h.delivery)
	huma.Register(api, op("resend-webhook-delivery", http.MethodPost, "/webhooks/deliveries/{id}/resend", "Resend a delivery",
		"Sends a delivery again.", 404), h.resend)
	huma.Register(api, op("test-webhook", http.MethodPost, "/webhooks/{id}/test", "Send a test event",
		"Sends one signed webhook.test event to the endpoint now and returns its delivery with the endpoint's answer. A test is not repeated and does not count as a failure of the endpoint.", 400, 404), h.test)
}

// Editors and admins manage webhooks; viewers and approvers don't see them.
func (h *WebhooksHandler) authorize(ctx context.Context, workspaceID string) error {
	return requireWorkspaceLevel(ctx, h.db, workspaceID, middleware.GetUserID(ctx), workspaceaccess.LevelEdit)
}

func webhookError(err error) error {
	switch {
	case errors.Is(err, workspacewebhooks.ErrInvalid):
		return huma.Error400BadRequest(strings.TrimPrefix(err.Error(), workspacewebhooks.ErrInvalid.Error()+": "))
	case errors.Is(err, workspacewebhooks.ErrNotFound):
		return huma.Error404NotFound("Webhook not found.")
	case errors.Is(err, workspacewebhooks.ErrLimit):
		return huma.Error409Conflict(err.Error())
	default:
		return huma.Error500InternalServerError("failed to change webhooks")
	}
}

func (h *WebhooksHandler) list(ctx context.Context, input *WebhookWorkspaceInput) (*WebhookListOutput, error) {
	if err := h.authorize(ctx, input.WorkspaceID); err != nil {
		return nil, err
	}
	webhooks, err := h.webhooks.List(ctx, input.WorkspaceID)
	if err != nil {
		return nil, webhookError(err)
	}
	healths, err := h.webhooks.Healths(ctx, input.WorkspaceID)
	if err != nil {
		return nil, webhookError(err)
	}
	out := &WebhookListOutput{}
	out.Body.Events = workspacewebhooks.Events
	out.Body.Webhooks = make([]ListedWebhook, 0, len(webhooks))
	for _, webhook := range webhooks {
		shown, err := h.response(webhook)
		if err != nil {
			return nil, err
		}
		health := healths[webhook.ID]
		out.Body.Webhooks = append(out.Body.Webhooks, ListedWebhook{Webhook: shown, Delivered: health.Delivered, Failed: health.Failed})
	}
	return out, nil
}

func (h *WebhooksHandler) create(ctx context.Context, input *CreateWebhookInput) (*CreatedWebhookOutput, error) {
	if err := h.authorize(ctx, input.Body.WorkspaceID); err != nil {
		return nil, err
	}
	webhook, secret, err := h.webhooks.Create(ctx, input.Body.WorkspaceID, middleware.GetUserID(ctx), workspacewebhooks.Endpoint{
		Name: input.Body.Name, URL: input.Body.URL, Events: input.Body.Events, Headers: input.Body.Headers,
	})
	if err != nil {
		return nil, webhookError(err)
	}
	return h.withSecret(webhook, secret)
}

func (h *WebhooksHandler) withSecret(webhook models.WorkspaceWebhook, secret string) (*CreatedWebhookOutput, error) {
	shown, err := h.response(webhook)
	if err != nil {
		return nil, err
	}
	out := &CreatedWebhookOutput{}
	out.Body.Webhook, out.Body.Secret = shown, secret
	return out, nil
}

func (h *WebhooksHandler) renewSecret(ctx context.Context, input *WebhookActionInput) (*CreatedWebhookOutput, error) {
	if err := h.authorize(ctx, input.Body.WorkspaceID); err != nil {
		return nil, err
	}
	webhook, secret, err := h.webhooks.RenewSecret(ctx, input.Body.WorkspaceID, input.ID)
	if err != nil {
		return nil, webhookError(err)
	}
	return h.withSecret(webhook, secret)
}

func (h *WebhooksHandler) update(ctx context.Context, input *UpdateWebhookInput) (*WebhookOutput, error) {
	if err := h.authorize(ctx, input.Body.WorkspaceID); err != nil {
		return nil, err
	}
	webhook, err := h.webhooks.Update(ctx, input.Body.WorkspaceID, input.ID, workspacewebhooks.Update{
		Name: input.Body.Name, URL: input.Body.URL, Events: input.Body.Events, Enabled: input.Body.Enabled, Headers: input.Body.Headers,
	})
	if err != nil {
		return nil, webhookError(err)
	}
	shown, err := h.response(webhook)
	if err != nil {
		return nil, err
	}
	return &WebhookOutput{Body: shown}, nil
}

func (h *WebhooksHandler) delete(ctx context.Context, input *WebhookIDInput) (*struct{}, error) {
	if err := h.authorize(ctx, input.WorkspaceID); err != nil {
		return nil, err
	}
	if err := h.webhooks.Delete(ctx, input.WorkspaceID, input.ID); err != nil {
		return nil, webhookError(err)
	}
	return &struct{}{}, nil
}

func (h *WebhooksHandler) deliveries(ctx context.Context, input *WebhookDeliveriesInput) (*WebhookDeliveriesOutput, error) {
	if err := h.authorize(ctx, input.WorkspaceID); err != nil {
		return nil, err
	}
	deliveries, err := h.webhooks.Deliveries(ctx, input.WorkspaceID, input.WebhookID, input.Limit)
	if err != nil {
		return nil, webhookError(err)
	}
	out := &WebhookDeliveriesOutput{}
	out.Body.Deliveries = make([]WebhookDelivery, 0, len(deliveries))
	for _, delivery := range deliveries {
		out.Body.Deliveries = append(out.Body.Deliveries, deliveryResponse(delivery))
	}
	return out, nil
}

func (h *WebhooksHandler) delivery(ctx context.Context, input *WebhookIDInput) (*WebhookDeliveryDetailOutput, error) {
	if err := h.authorize(ctx, input.WorkspaceID); err != nil {
		return nil, err
	}
	delivery, webhook, err := h.webhooks.Delivery(ctx, input.WorkspaceID, input.ID)
	if err != nil {
		return nil, webhookError(err)
	}
	headers, err := h.webhooks.HeaderNames(webhook)
	if err != nil {
		return nil, webhookError(err)
	}
	out := &WebhookDeliveryDetailOutput{}
	out.Body.WebhookDelivery, out.Body.URL = deliveryResponse(delivery), webhook.URL
	out.Body.HeaderNames = append([]string{}, headers...)
	out.Body.Payload, out.Body.ResponseBody = delivery.PayloadJSON, delivery.ResponseBody
	return out, nil
}

func (h *WebhooksHandler) resend(ctx context.Context, input *ResendWebhookDeliveryInput) (*WebhookDeliveryOutput, error) {
	if err := h.authorize(ctx, input.Body.WorkspaceID); err != nil {
		return nil, err
	}
	delivery, err := h.webhooks.Resend(ctx, input.Body.WorkspaceID, input.ID)
	if err != nil {
		return nil, webhookError(err)
	}
	return &WebhookDeliveryOutput{Body: deliveryResponse(delivery)}, nil
}

func (h *WebhooksHandler) test(ctx context.Context, input *WebhookActionInput) (*WebhookDeliveryOutput, error) {
	if err := h.authorize(ctx, input.Body.WorkspaceID); err != nil {
		return nil, err
	}
	delivery, err := h.webhooks.Test(ctx, input.Body.WorkspaceID, input.ID)
	if err != nil {
		return nil, webhookError(err)
	}
	return &WebhookDeliveryOutput{Body: deliveryResponse(delivery)}, nil
}
