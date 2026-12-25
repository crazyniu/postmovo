// Package workspacewebhooks sends a workspace's post events to endpoints the
// workspace owns (PostMovo). External applications keep their own
// subscriptions in externalwebhooks; this package reuses its signature.
package workspacewebhooks

import (
	"bytes"
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/jobregistry"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/netguard"
	servicecrypto "github.com/openpost/backend/internal/services/crypto"
	"github.com/openpost/backend/internal/services/externalwebhooks"
	"github.com/openpost/backend/internal/services/notifications"
)

// Delivery states.
const (
	StatusPending   = "pending"
	StatusDelivered = "delivered"
	StatusFailed    = "failed"
	StatusCancelled = "cancelled"
)

const (
	// MaxWebhooks bounds the endpoints of one workspace.
	MaxWebhooks = 10
	// MaxName is the length of an endpoint's name in characters.
	MaxName = 60
	// FailingAfter is the number of failed deliveries in a row that marks an
	// endpoint as failing.
	FailingAfter = 5
	// PauseAfter failed attempts in a row turn an endpoint off once they reach
	// back further than PauseAfterTime, so a short outage never does.
	PauseAfter     = 20
	PauseAfterTime = 24 * time.Hour
	// MaxAnswer is how much of an endpoint's answer is kept, in bytes.
	MaxAnswer = 4096
	// sendTimeout bounds one request to an endpoint.
	sendTimeout = 15 * time.Second
	// sendingLease is how long an attempt keeps its message to itself: the
	// request and time to write its result. When the server stops in between,
	// the message is free again after it.
	sendingLease = time.Minute
	// SendingRetry is when an attempt that found another one on its way looks
	// again.
	SendingRetry = sendTimeout
)

// Events lists the event types an endpoint can subscribe to.
var Events = []string{"post.scheduled", "post.published", "post.failed", "post.cancelled", "post.partial", "connection.completed", "account.connected", "channel.disconnected", "comment.received"}

// Why a channel stopped working, in channel.disconnected events.
const (
	// DisconnectExpired: the network's sign-in expired or was withdrawn on the
	// network; reconnecting the channel restores it.
	DisconnectExpired = "auth_expired"
	// DisconnectedInPostMovo: someone in the workspace disconnected the channel
	// or revoked its sign-in. Other reasons name the network's failure, such as
	// reconnect_required or permission.
	DisconnectedInPostMovo = "disconnected"
)

// lifecycleEvents maps publication lifecycle events to public event types.
var lifecycleEvents = map[string]string{
	"scheduled": "post.scheduled",
	"published": "post.published",
	"failed":    "post.failed",
	"cancelled": "post.cancelled",
}

var (
	ErrInvalid  = errors.New("invalid webhook")
	ErrNotFound = errors.New("webhook not found")
	ErrLimit    = fmt.Errorf("a workspace can have up to %d webhooks", MaxWebhooks)
	// ErrSending is an attempt that waits because another one for the same
	// message is on its way.
	ErrSending = errors.New("another attempt to send this message is on its way")
)

var urlPolicy = netguard.URLPolicy{Label: "webhook URL", AllowedSchemes: []string{"https"}, AllowCustomPorts: true}

type Service struct {
	db          *bun.DB
	encryptor   *servicecrypto.TokenEncryptor
	httpClient  *http.Client
	now         func() time.Time
	validateURL func(context.Context, *url.URL) error
	// notifications, when set, tells people about an endpoint that keeps failing.
	notifications *notifications.Service
}

// WithNotifications alerts the endpoint's creator and the workspace's
// administrators when an endpoint reaches FailingAfter failures in a row.
func (s *Service) WithNotifications(service *notifications.Service) *Service {
	s.notifications = service
	return s
}

func New(db *bun.DB, encryptor *servicecrypto.TokenEncryptor) *Service {
	client := netguard.NewHTTPClient(sendTimeout, urlPolicy)
	client.CheckRedirect = keepHeadersHome(client.CheckRedirect)
	return &Service{
		db: db, encryptor: encryptor,
		httpClient: client,
		now:        func() time.Time { return time.Now().UTC() },
		validateURL: func(ctx context.Context, value *url.URL) error {
			return netguard.ValidateURL(ctx, value, urlPolicy)
		},
	}
}

// EventTypes returns the events an endpoint subscribes to.
func EventTypes(webhook models.WorkspaceWebhook) []string {
	return strings.Fields(webhook.EventTypes)
}

// Failing reports whether recent deliveries keep failing.
func Failing(webhook models.WorkspaceWebhook) bool {
	return webhook.ConsecutiveFailures >= FailingAfter
}

func (s *Service) checkURL(ctx context.Context, raw string) (string, error) {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || parsed.Host == "" {
		return "", fmt.Errorf("%w: enter an https URL", ErrInvalid)
	}
	if err := s.validateURL(ctx, parsed); err != nil {
		return "", fmt.Errorf("%w: the URL must be a public https address", ErrInvalid)
	}
	return parsed.String(), nil
}

func checkEvents(events []string) (string, error) {
	out := make([]string, 0, len(events))
	for _, event := range events {
		event = strings.TrimSpace(event)
		if !slices.Contains(Events, event) {
			return "", fmt.Errorf("%w: unknown event %q", ErrInvalid, event)
		}
		if !slices.Contains(out, event) {
			out = append(out, event)
		}
	}
	if len(out) == 0 {
		return "", fmt.Errorf("%w: choose at least one event", ErrInvalid)
	}
	slices.Sort(out)
	return strings.Join(out, " "), nil
}

// Endpoint is what a new endpoint is made of.
type Endpoint struct {
	Name    string
	URL     string
	Events  []string
	Headers []WebhookHeader
}

func checkName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if utf8.RuneCountInString(name) > MaxName {
		return "", fmt.Errorf("%w: a name can have up to %d characters", ErrInvalid, MaxName)
	}
	return name, nil
}

// Create adds an endpoint and returns its signing secret, shown only now.
func (s *Service) Create(ctx context.Context, workspaceID, userID string, endpoint Endpoint) (models.WorkspaceWebhook, string, error) {
	name, err := checkName(endpoint.Name)
	if err != nil {
		return models.WorkspaceWebhook{}, "", err
	}
	address, err := s.checkURL(ctx, endpoint.URL)
	if err != nil {
		return models.WorkspaceWebhook{}, "", err
	}
	eventTypes, err := checkEvents(endpoint.Events)
	if err != nil {
		return models.WorkspaceWebhook{}, "", err
	}
	headers, err := checkHeaders(endpoint.Headers, nil)
	if err != nil {
		return models.WorkspaceWebhook{}, "", err
	}
	sealed, err := s.sealHeaders(headers)
	if err != nil {
		return models.WorkspaceWebhook{}, "", err
	}
	count, err := s.db.NewSelect().Model((*models.WorkspaceWebhook)(nil)).Where("workspace_id = ?", workspaceID).Count(ctx)
	if err != nil {
		return models.WorkspaceWebhook{}, "", err
	}
	if count >= MaxWebhooks {
		return models.WorkspaceWebhook{}, "", ErrLimit
	}
	secret, ciphertext, err := s.newSecret()
	if err != nil {
		return models.WorkspaceWebhook{}, "", err
	}
	webhook := models.WorkspaceWebhook{
		ID: uuid.NewString(), WorkspaceID: workspaceID, Name: name, URL: address, SecretEncrypted: ciphertext, HeadersEncrypted: sealed,
		EventTypes: eventTypes, Enabled: true, CreatedByID: userID, CreatedAt: s.now(),
	}
	if _, err := s.db.NewInsert().Model(&webhook).Exec(ctx); err != nil {
		return models.WorkspaceWebhook{}, "", err
	}
	return webhook, secret, nil
}

// Update is the change an Update call makes; nil fields stay as they are.
type Update struct {
	Name    *string
	URL     *string
	Events  []string
	Enabled *bool
	// Headers replaces all of them; an empty list takes them away.
	Headers []WebhookHeader
}

// Update changes an endpoint. Turning it back on clears its failure streak.
func (s *Service) Update(ctx context.Context, workspaceID, id string, change Update) (models.WorkspaceWebhook, error) {
	var webhook models.WorkspaceWebhook
	if change.URL != nil {
		// Asks the name servers, so before the endpoint is locked.
		address, err := s.checkURL(ctx, *change.URL)
		if err != nil {
			return webhook, err
		}
		change.URL = &address
	}
	err := s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		err := tx.NewSelect().Model(&webhook).Where("id = ? AND workspace_id = ?", id, workspaceID).For("UPDATE").Scan(ctx)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if err := s.apply(&webhook, change); err != nil {
			return err
		}
		_, err = tx.NewUpdate().Model(&webhook).Column("name", "url", "headers_encrypted", "event_types", "enabled", "consecutive_failures", "failing_since", "paused_at").WherePK().Exec(ctx)
		return err
	})
	return webhook, err
}

// apply makes a change whose URL is already checked.
func (s *Service) apply(webhook *models.WorkspaceWebhook, change Update) error {
	err := s.applyHeaders(webhook, change)
	if err != nil {
		return err
	}
	if change.Name != nil {
		if webhook.Name, err = checkName(*change.Name); err != nil {
			return err
		}
	}
	if change.URL != nil {
		webhook.URL = *change.URL
	}
	if change.Events != nil {
		if webhook.EventTypes, err = checkEvents(change.Events); err != nil {
			return err
		}
	}
	if change.Enabled != nil {
		if *change.Enabled && !webhook.Enabled {
			webhook.ConsecutiveFailures, webhook.FailingSince = 0, time.Time{}
		}
		webhook.PausedAt = time.Time{}
		webhook.Enabled = *change.Enabled
	}
	return nil
}

// RenewSecret gives an endpoint another signing secret, shown only now. What is
// sent from here on, a retry included, is signed with it.
func (s *Service) RenewSecret(ctx context.Context, workspaceID, id string) (models.WorkspaceWebhook, string, error) {
	webhook, err := s.Get(ctx, workspaceID, id)
	if err != nil {
		return webhook, "", err
	}
	secret, ciphertext, err := s.newSecret()
	if err != nil {
		return webhook, "", err
	}
	webhook.SecretEncrypted = ciphertext
	_, err = s.db.NewUpdate().Model(&webhook).Column("secret_encrypted").WherePK().Exec(ctx)
	return webhook, secret, err
}

func (s *Service) Get(ctx context.Context, workspaceID, id string) (models.WorkspaceWebhook, error) {
	var webhook models.WorkspaceWebhook
	err := s.db.NewSelect().Model(&webhook).Where("id = ? AND workspace_id = ?", id, workspaceID).Scan(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return webhook, ErrNotFound
	}
	return webhook, err
}

func (s *Service) List(ctx context.Context, workspaceID string) ([]models.WorkspaceWebhook, error) {
	webhooks := []models.WorkspaceWebhook{}
	err := s.db.NewSelect().Model(&webhooks).Where("workspace_id = ?", workspaceID).Order("created_at ASC", "id ASC").Scan(ctx)
	return webhooks, err
}

// Health counts what an endpoint took and refused lately. Tests don't count.
type Health struct {
	WebhookID string `bun:"webhook_id"`
	Delivered int    `bun:"delivered"`
	Failed    int    `bun:"failed"`
}

// HealthPeriod is how far Health looks back.
const HealthPeriod = 7 * 24 * time.Hour

// Healths returns the counts of a workspace's endpoints by endpoint ID; one
// without deliveries is not in it.
func (s *Service) Healths(ctx context.Context, workspaceID string) (map[string]Health, error) {
	var rows []Health
	err := s.db.NewSelect().TableExpr("workspace_webhook_deliveries AS delivery").
		ColumnExpr("delivery.webhook_id").
		ColumnExpr("COUNT(*) FILTER (WHERE delivery.status = ?) AS delivered", StatusDelivered).
		ColumnExpr("COUNT(*) FILTER (WHERE delivery.status = ?) AS failed", StatusFailed).
		Join("JOIN workspace_webhooks AS webhook ON webhook.id = delivery.webhook_id").
		Where("webhook.workspace_id = ? AND delivery.created_at >= ? AND delivery.event_type <> ?", workspaceID, s.now().Add(-HealthPeriod), TestEvent).
		GroupExpr("delivery.webhook_id").Scan(ctx, &rows)
	if err != nil {
		return nil, fmt.Errorf("count webhook deliveries: %w", err)
	}
	out := make(map[string]Health, len(rows))
	for _, row := range rows {
		out[row.WebhookID] = row
	}
	return out, nil
}

// Delivery returns one delivery of the workspace with the endpoint it goes to.
func (s *Service) Delivery(ctx context.Context, workspaceID, id string) (models.WorkspaceWebhookDelivery, models.WorkspaceWebhook, error) {
	var delivery models.WorkspaceWebhookDelivery
	err := s.db.NewSelect().Model(&delivery).Where("id = ?", id).Scan(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return delivery, models.WorkspaceWebhook{}, ErrNotFound
	}
	if err != nil {
		return delivery, models.WorkspaceWebhook{}, err
	}
	webhook, err := s.Get(ctx, workspaceID, delivery.WebhookID)
	return delivery, webhook, err
}

func (s *Service) Delete(ctx context.Context, workspaceID, id string) error {
	result, err := s.db.NewDelete().Model((*models.WorkspaceWebhook)(nil)).Where("id = ? AND workspace_id = ?", id, workspaceID).Exec(ctx)
	if err != nil {
		return err
	}
	if rows, _ := result.RowsAffected(); rows == 0 {
		return ErrNotFound
	}
	return nil
}

// Deliveries lists recent deliveries, newest first, optionally for one endpoint.
func (s *Service) Deliveries(ctx context.Context, workspaceID, webhookID string, limit int) ([]models.WorkspaceWebhookDelivery, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	deliveries := []models.WorkspaceWebhookDelivery{}
	query := s.db.NewSelect().Model(&deliveries).
		Where("webhook_id IN (SELECT id FROM workspace_webhooks WHERE workspace_id = ?)", workspaceID).
		Order("created_at DESC", "id DESC").Limit(int64(limit))
	if webhookID != "" {
		query = query.Where("webhook_id = ?", webhookID)
	}
	return deliveries, query.Scan(ctx)
}

// Resend queues a delivery again.
func (s *Service) Resend(ctx context.Context, workspaceID, deliveryID string) (models.WorkspaceWebhookDelivery, error) {
	var delivery models.WorkspaceWebhookDelivery
	err := s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		err := tx.NewSelect().Model(&delivery).
			Where("id = ?", deliveryID).
			Where("webhook_id IN (SELECT id FROM workspace_webhooks WHERE workspace_id = ?)", workspaceID).
			For("UPDATE").Scan(ctx)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		var active []models.Job
		if err := tx.NewSelect().Model(&active).Column("id", "status").
			Where("type = ? AND scope_id = ? AND status IN (?, ?)", jobregistry.TypePostmovoWebhookDelivery,
				deliveryID, jobregistry.StatusPending, jobregistry.StatusProcessing).
			Order("id ASC").For("UPDATE").Scan(ctx); err != nil {
			return err
		}
		waiting, sending := "", false
		for _, job := range active {
			if job.Status == jobregistry.StatusProcessing {
				sending = true
			} else {
				waiting = job.ID
			}
		}
		now := s.now()
		// An attempt on its way keeps its record. The job queued after it waits
		// for the result, then stops or sends the message again.
		if !sending {
			delivery.Status, delivery.UpdatedAt = StatusPending, now
			delivery.ResponseStatus, delivery.ResponseBody, delivery.LastError, delivery.DeliveredAt = 0, "", "", time.Time{}
			if _, err := tx.NewUpdate().Model(&delivery).
				Column("status", "updated_at", "response_status", "response_body", "last_error", "delivered_at").WherePK().Exec(ctx); err != nil {
				return err
			}
		}
		// A waiting job goes now, with all its attempts, instead of a second one.
		if waiting != "" {
			_, err := tx.NewUpdate().Model((*models.Job)(nil)).
				Set("run_at = LEAST(run_at, ?)", now).Set("attempts = 0").
				Where("id = ? AND status = ?", waiting, jobregistry.StatusPending).Exec(ctx)
			return err
		}
		return enqueueDelivery(ctx, tx, delivery.ID, now, uuid.NewString())
	})
	return delivery, err
}

// TestEvent is the event type of a test message. Endpoints can't subscribe to it.
const TestEvent = "webhook.test"

// Test sends one test message now and returns its delivery with the answer. It
// is not repeated, and does not change whether the endpoint counts as failing.
func (s *Service) Test(ctx context.Context, workspaceID, id string) (models.WorkspaceWebhookDelivery, error) {
	var delivery models.WorkspaceWebhookDelivery
	webhook, err := s.Get(ctx, workspaceID, id)
	if err != nil {
		return delivery, err
	}
	if !webhook.Enabled {
		return delivery, fmt.Errorf("%w: turn the webhook on first", ErrInvalid)
	}
	now, eventID := s.now(), "webhook-test:"+uuid.NewString()
	payload, err := json.Marshal(map[string]any{
		"id": eventID, "type": TestEvent, "created_at": now.Format(time.RFC3339Nano),
		"workspace_id": workspaceID, "data": map[string]any{"webhook_id": webhook.ID},
	})
	if err != nil {
		return delivery, err
	}
	delivery = models.WorkspaceWebhookDelivery{
		ID: uuid.NewString(), WebhookID: webhook.ID, EventID: eventID, EventType: TestEvent,
		PayloadJSON: string(payload), Status: StatusPending, SendingUntil: now.Add(sendingLease), CreatedAt: now, UpdatedAt: now,
	}
	if _, err := s.db.NewInsert().Model(&delivery).Exec(ctx); err != nil {
		return delivery, err
	}
	given, sendErr := s.send(ctx, webhook, delivery)
	delivery.Status, delivery.ResponseStatus, delivery.ResponseBody, delivery.AttemptCount = StatusDelivered, given.status, given.body, 1
	delivery.UpdatedAt, delivery.SendingUntil = s.now(), time.Time{}
	if sendErr != nil {
		delivery.Status, delivery.LastError = StatusFailed, sendErr.Error()
	} else {
		delivery.DeliveredAt = delivery.UpdatedAt
	}
	// The endpoint has the message, so its result is kept even when the caller left.
	_, err = s.db.NewUpdate().Model(&delivery).
		Column("status", "response_status", "response_body", "attempt_count", "updated_at", "sending_until", "last_error", "delivered_at").
		WherePK().Exec(context.WithoutCancel(ctx))
	return delivery, err
}

type jobPayload struct {
	DeliveryID string `json:"delivery_id"`
}

func enqueueDelivery(ctx context.Context, db bun.IDB, deliveryID string, at time.Time, attempt string) error {
	payload, err := json.Marshal(jobPayload{DeliveryID: deliveryID})
	if err != nil {
		return err
	}
	_, _, err = jobregistry.Enqueue(ctx, db, jobregistry.Spec{
		Type: jobregistry.TypePostmovoWebhookDelivery, Payload: string(payload), RunAt: at,
		Identity: jobregistry.Identity{ScopeID: deliveryID, DedupeKey: "postmovo-webhook:" + deliveryID + ":" + attempt},
	})
	return err
}

// EnqueueEvent queues a delivery of a post event to every enabled endpoint of
// its workspace that subscribes to it. It runs in the writer's transaction.
func EnqueueEvent(ctx context.Context, db bun.IDB, event models.PublicationLifecycleEvent) error {
	eventType, ok := lifecycleEvents[event.Type]
	if !ok || event.WorkspaceID == "" {
		return nil
	}
	data := json.RawMessage(event.MetadataJSON)
	if !json.Valid(data) {
		data = json.RawMessage(`{}`)
	}
	if eventType == "post.failed" && anotherTryFollows(data) {
		return nil
	}
	createdAt := event.CreatedAt
	if createdAt.IsZero() {
		createdAt = time.Now().UTC()
	}
	payload, err := json.Marshal(map[string]any{
		"id": event.ID, "type": eventType, "created_at": createdAt.UTC().Format(time.RFC3339Nano),
		"workspace_id": event.WorkspaceID, "post_id": event.PublicationID, "variant_id": event.RenditionID,
		"status": event.Status, "message": event.Message, "data": data,
	})
	if err != nil {
		return err
	}
	return enqueueToSubscribers(ctx, db, event.WorkspaceID, event.ID, eventType, string(payload), createdAt)
}

// EnqueueConnection queues a connection.completed event: an end user
// connected accounts through a hosted connect link. It runs in the writer's
// transaction.
func EnqueueConnection(ctx context.Context, db bun.IDB, workspaceID, linkID string, accountIDs []string, at time.Time) error {
	payload, err := json.Marshal(map[string]any{
		"id": "connect-link:" + linkID, "type": "connection.completed", "created_at": at.UTC().Format(time.RFC3339Nano),
		"workspace_id": workspaceID, "data": map[string]any{"connect_link_id": linkID, "account_ids": accountIDs},
	})
	if err != nil {
		return err
	}
	return enqueueToSubscribers(ctx, db, workspaceID, "connect-link:"+linkID, "connection.completed", string(payload), at)
}

// EnqueueChannelDisconnected queues a channel.disconnected event: a channel
// can no longer publish until it is reconnected. key separates repeated
// disconnections of one channel, such as its credential failure generation.
// It runs in the writer's transaction.
func EnqueueChannelDisconnected(ctx context.Context, db bun.IDB, account models.SocialAccount, reason, key string, at time.Time) error {
	if account.WorkspaceID == "" {
		return nil
	}
	eventID := "channel-disconnected:" + account.ID + ":" + key
	payload, err := json.Marshal(map[string]any{
		"id": eventID, "type": "channel.disconnected", "created_at": at.UTC().Format(time.RFC3339Nano),
		"workspace_id": account.WorkspaceID, "data": map[string]any{
			"account_id": account.ID, "platform": account.Platform, "username": account.AccountUsername, "reason": reason,
		},
	})
	if err != nil {
		return err
	}
	return enqueueToSubscribers(ctx, db, account.WorkspaceID, eventID, "channel.disconnected", string(payload), at)
}

func enqueueToSubscribers(ctx context.Context, db bun.IDB, workspaceID, eventID, eventType, payload string, at time.Time) error {
	var webhooks []models.WorkspaceWebhook
	if err := db.NewSelect().Model(&webhooks).Where("workspace_id = ? AND enabled", workspaceID).Scan(ctx); err != nil {
		return err
	}
	for _, webhook := range webhooks {
		if !slices.Contains(EventTypes(webhook), eventType) {
			continue
		}
		delivery := models.WorkspaceWebhookDelivery{
			ID: uuid.NewString(), WebhookID: webhook.ID, EventID: eventID, EventType: eventType,
			PayloadJSON: payload, Status: StatusPending, CreatedAt: at, UpdatedAt: at,
		}
		result, err := db.NewInsert().Model(&delivery).On("CONFLICT (webhook_id, event_id) DO NOTHING").Exec(ctx)
		if err != nil {
			return err
		}
		if rows, _ := result.RowsAffected(); rows == 0 {
			continue
		}
		if err := enqueueDelivery(ctx, db, delivery.ID, at, "first"); err != nil {
			return err
		}
	}
	return nil
}

// HandleJob sends one delivery. A failed send returns an error so the job
// retries with backoff; ErrSending asks it to come back after SendingRetry.
func (s *Service) HandleJob(ctx context.Context, payload string) error {
	var job jobPayload
	if json.Unmarshal([]byte(payload), &job) != nil || job.DeliveryID == "" {
		return ErrInvalid
	}
	var delivery models.WorkspaceWebhookDelivery
	if err := s.db.NewSelect().Model(&delivery).Where("id = ?", job.DeliveryID).Scan(ctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		return err
	}
	if delivery.Status == StatusDelivered || delivery.Status == StatusCancelled {
		return nil
	}
	var webhook models.WorkspaceWebhook
	if err := s.db.NewSelect().Model(&webhook).Where("id = ?", delivery.WebhookID).Scan(ctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		return err
	}
	if !webhook.Enabled {
		return s.recordOutcome(ctx, webhook.ID, delivery, StatusCancelled, answer{}, "the webhook is turned off")
	}
	delivery, err := s.claim(ctx, delivery.ID)
	if err != nil {
		return err
	}
	answered, sendErr := s.send(ctx, webhook, delivery)
	if sendErr != nil {
		if err := s.recordOutcome(ctx, webhook.ID, delivery, StatusFailed, answered, sendErr.Error()); err != nil {
			return err
		}
		// An explicit test resend gets its answer, but a failed test is not
		// another production attempt to retry.
		if delivery.EventType == TestEvent {
			return nil
		}
		return sendErr
	}
	return s.recordOutcome(ctx, webhook.ID, delivery, StatusDelivered, answered, "")
}

// claim keeps a message to one attempt until its result is written, so that a
// resend during a slow request does not reach the endpoint a second time.
func (s *Service) claim(ctx context.Context, deliveryID string) (models.WorkspaceWebhookDelivery, error) {
	var delivery models.WorkspaceWebhookDelivery
	now := s.now()
	err := s.db.NewUpdate().Model(&delivery).
		Set("sending_until = ?", now.Add(sendingLease)).
		Where("id = ?", deliveryID).
		Where("status NOT IN (?, ?)", StatusDelivered, StatusCancelled).
		Where("sending_until IS NULL OR sending_until <= ?", now).
		Returning("*").Scan(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return delivery, ErrSending
	}
	return delivery, err
}

// answer is what an endpoint said to one attempt.
type answer struct {
	status int
	body   string
}

func (s *Service) send(ctx context.Context, webhook models.WorkspaceWebhook, delivery models.WorkspaceWebhookDelivery) (answer, error) {
	secret, err := s.encryptor.Decrypt(webhook.SecretEncrypted)
	if err != nil {
		return answer{}, err
	}
	headers, err := s.headers(webhook)
	if err != nil {
		return answer{}, err
	}
	timestamp := s.now().Format(time.RFC3339Nano)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, webhook.URL, bytes.NewBufferString(delivery.PayloadJSON))
	if err != nil {
		return answer{}, err
	}
	for name, value := range headers {
		req.Header.Set(name, value)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "PostMovo-Webhooks/1.0")
	req.Header.Set("X-PostMovo-Delivery", delivery.ID)
	req.Header.Set("X-PostMovo-Event", delivery.EventType)
	req.Header.Set("X-PostMovo-Timestamp", timestamp)
	req.Header.Set("X-PostMovo-Signature", "v1="+externalwebhooks.Signature(secret, timestamp, delivery.PayloadJSON))
	response, err := s.httpClient.Do(req)
	if err != nil {
		return answer{}, err
	}
	defer response.Body.Close()
	given := answer{status: response.StatusCode, body: readAnswer(response.Body)}
	if given.status < 200 || given.status >= 300 {
		return given, fmt.Errorf("webhook returned HTTP %d", given.status)
	}
	return given, nil
}

// readAnswer keeps the start of an answer as text the database can store. The
// rest is read up to a bound so the connection can serve again; an answer that
// breaks off counts as far as it came, because its status has arrived.
func readAnswer(body io.Reader) string {
	start, err := io.ReadAll(io.LimitReader(body, MaxAnswer))
	if err == nil {
		_, _ = io.Copy(io.Discard, io.LimitReader(body, 64*1024))
	}
	return strings.ReplaceAll(strings.ToValidUTF8(string(start), ""), "\x00", "")
}

// recordOutcome writes the delivery and the endpoint's counters together. A
// failure counts only while the delivery is as its attempt claimed it: one that
// comes back after its lease leaves the message to the attempt that followed.
// A message that arrived counts whatever else happened.
func (s *Service) recordOutcome(ctx context.Context, webhookID string, delivery models.WorkspaceWebhookDelivery, status string, given answer, message string) error {
	var webhook models.WorkspaceWebhook
	err := s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		now := s.now()
		query := tx.NewUpdate().Model((*models.WorkspaceWebhookDelivery)(nil)).
			Set("status = ?", status).Set("response_status = ?", given.status).Set("response_body = ?", given.body).
			Set("last_error = ?", message).Set("updated_at = ?", now).Set("sending_until = NULL").
			Where("id = ?", delivery.ID)
		if status == StatusDelivered {
			query = query.Set("delivered_at = ?", now).Where("status <> ?", StatusDelivered)
		} else {
			query = query.Where("attempt_count = ? AND updated_at = ? AND status = ?", delivery.AttemptCount, delivery.UpdatedAt, delivery.Status).
				Where("sending_until IS NOT DISTINCT FROM ?", bun.NullTime{Time: delivery.SendingUntil})
		}
		if status == StatusFailed || status == StatusDelivered {
			query = query.Set("attempt_count = attempt_count + 1")
		}
		result, err := query.Exec(ctx)
		if err != nil {
			return err
		}
		rows, err := result.RowsAffected()
		if err != nil || rows == 0 {
			return err
		}
		// Keep a test's own delivery result without changing production
		// endpoint health, including when someone resends it.
		if delivery.EventType == TestEvent {
			return nil
		}
		switch status {
		case StatusFailed:
			return s.countFailure(ctx, tx, &webhook, webhookID, now)
		case StatusDelivered:
			_, err := tx.NewUpdate().Model((*models.WorkspaceWebhook)(nil)).
				Set("consecutive_failures = 0").Set("failing_since = NULL").Set("last_delivery_at = ?", now).Where("id = ?", webhookID).Exec(ctx)
			return err
		default:
			return nil
		}
	})
	pausedNow := !webhook.PausedAt.IsZero()
	if err == nil && (pausedNow || webhook.ConsecutiveFailures == FailingAfter) {
		s.alertFailing(ctx, webhook, delivery.ID)
	}
	return err
}

// countFailure adds a failed attempt to the endpoint and turns it off when it
// has failed for long enough. An endpoint that is off already stays as it is.
func (s *Service) countFailure(ctx context.Context, tx bun.Tx, webhook *models.WorkspaceWebhook, webhookID string, now time.Time) error {
	if err := tx.NewUpdate().Model(webhook).Set("consecutive_failures = consecutive_failures + 1").
		Set("failing_since = COALESCE(failing_since, ?)", now).
		Where("id = ?", webhookID).Returning("*").Scan(ctx); err != nil {
		return err
	}
	if !webhook.Enabled || webhook.ConsecutiveFailures < PauseAfter || now.Sub(webhook.FailingSince) < PauseAfterTime {
		webhook.PausedAt = time.Time{}
		return nil
	}
	webhook.Enabled, webhook.PausedAt = false, now
	_, err := tx.NewUpdate().Model(webhook).Column("enabled", "paused_at").WherePK().Exec(ctx)
	return err
}

func (s *Service) alertFailing(ctx context.Context, webhook models.WorkspaceWebhook, deliveryID string) {
	if s.notifications == nil {
		return
	}
	recipients, err := notifications.WebhookFailingRecipients(ctx, s.db, webhook.WorkspaceID, webhook.CreatedByID)
	if err != nil {
		log.Printf("[Webhooks] Failed to resolve recipients for failing webhook %s: %v", webhook.ID, err)
		return
	}
	for _, recipientID := range recipients {
		outcome, err := notifications.NewWebhookFailingOutcome(notifications.WebhookFailingFacts{
			RecipientUserID: recipientID, WorkspaceID: webhook.WorkspaceID, WebhookID: webhook.ID,
			URL: webhook.URL, Streak: deliveryID, Failures: webhook.ConsecutiveFailures, Paused: !webhook.PausedAt.IsZero(),
		})
		if err == nil {
			err = s.notifications.Record(ctx, outcome)
		}
		if err != nil {
			log.Printf("[Webhooks] Failed to alert about failing webhook %s: %v", webhook.ID, err)
		}
	}
}

// newSecret makes a signing secret, plain and as it is stored.
func (s *Service) newSecret() (string, []byte, error) {
	value := make([]byte, 32)
	if _, err := rand.Read(value); err != nil {
		return "", nil, err
	}
	secret := "whsec_" + base64.RawURLEncoding.EncodeToString(value)
	ciphertext, err := s.encryptor.Encrypt(secret)
	return secret, ciphertext, err
}
