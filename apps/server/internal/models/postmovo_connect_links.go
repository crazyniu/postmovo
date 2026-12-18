package models

import (
	"time"

	"github.com/uptrace/bun"
)

// ConnectLink is a hosted page an API customer sends their end user to, to
// connect a social account to the customer's workspace (PostMovo).
type ConnectLink struct {
	bun.BaseModel `bun:"table:connect_links"`

	ID             string    `bun:",pk"`
	WorkspaceID    string    `bun:"workspace_id,notnull"`
	CreatedByID    string    `bun:"created_by_id,notnull"`
	TokenHash      string    `bun:"token_hash,notnull"`
	TokenEncrypted []byte    `bun:"token_encrypted,notnull"`
	ReturnURL      string    `bun:"return_url,notnull"`
	Platforms      string    `bun:"platforms,notnull"`
	Status         string    `bun:"status,notnull"`
	Platform       string    `bun:"platform,notnull"`
	BrowserHash    string    `bun:"browser_hash,notnull"`
	SelectionID    string    `bun:"selection_id,notnull"`
	AccountIDs     string    `bun:"account_ids,notnull"`
	ErrorReason    string    `bun:"error_reason,notnull"`
	ExpiresAt      time.Time `bun:"expires_at,notnull"`
	CompletedAt    time.Time `bun:"completed_at,nullzero"`
	CreatedAt      time.Time `bun:"created_at,notnull,default:current_timestamp"`
	UpdatedAt      time.Time `bun:"updated_at,notnull,default:current_timestamp"`
}
