package models

import (
	"time"

	"github.com/uptrace/bun"
)

// WorkspaceWebhook is an endpoint a workspace sends signed events to
// (PostMovo). API keys and the app manage the same endpoints.
type WorkspaceWebhook struct {
	bun.BaseModel `bun:"table:workspace_webhooks"`

	ID                  string    `bun:",pk" json:"id"`
	WorkspaceID         string    `bun:"workspace_id,notnull" json:"workspace_id"`
	Name                string    `bun:"name,notnull" json:"name"`
	URL                 string    `bun:"url,notnull" json:"url"`
	SecretEncrypted     []byte    `bun:"secret_encrypted,notnull" json:"-"`
	HeadersEncrypted    []byte    `bun:"headers_encrypted,nullzero" json:"-"`
	EventTypes          string    `bun:"event_types,notnull" json:"-"`
	Enabled             bool      `bun:"enabled,notnull" json:"enabled"`
	ConsecutiveFailures int       `bun:"consecutive_failures,notnull" json:"consecutive_failures"`
	LastDeliveryAt      time.Time `bun:"last_delivery_at,nullzero" json:"last_delivery_at,omitempty"`
	// FailingSince is when the present run of failures began.
	FailingSince time.Time `bun:"failing_since,nullzero" json:"-"`
	// PausedAt is set while PostMovo keeps the endpoint off because it failed.
	PausedAt    time.Time `bun:"paused_at,nullzero" json:"-"`
	CreatedByID string    `bun:"created_by_id,notnull" json:"-"`
	CreatedAt   time.Time `bun:"created_at,notnull,default:current_timestamp" json:"created_at"`
}

// WorkspaceWebhookDelivery is one event sent, or waiting to be sent, to a
// workspace webhook.
type WorkspaceWebhookDelivery struct {
	bun.BaseModel `bun:"table:workspace_webhook_deliveries"`

	ID             string `bun:",pk" json:"id"`
	WebhookID      string `bun:"webhook_id,notnull" json:"webhook_id"`
	EventID        string `bun:"event_id,notnull" json:"event_id"`
	EventType      string `bun:"event_type,notnull" json:"event_type"`
	PayloadJSON    string `bun:"payload_json,notnull" json:"-"`
	Status         string `bun:"status,notnull" json:"status"`
	AttemptCount   int    `bun:"attempt_count,notnull" json:"attempt_count"`
	ResponseStatus int    `bun:"response_status,notnull" json:"response_status"`
	// ResponseBody is the start of the endpoint's last answer.
	ResponseBody string    `bun:"response_body,notnull" json:"-"`
	LastError    string    `bun:"last_error,notnull" json:"last_error,omitempty"`
	DeliveredAt  time.Time `bun:"delivered_at,nullzero" json:"delivered_at,omitempty"`
	// SendingUntil is set while an attempt is on its way.
	SendingUntil time.Time `bun:"sending_until,nullzero" json:"-"`
	CreatedAt    time.Time `bun:"created_at,notnull,default:current_timestamp" json:"created_at"`
	UpdatedAt    time.Time `bun:"updated_at,notnull,default:current_timestamp" json:"updated_at"`
}
