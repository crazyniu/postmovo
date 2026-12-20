package models

import (
	"time"

	"github.com/uptrace/bun"
)

// WorkspaceExternalID is an API customer's own ID for a workspace (PostMovo).
type WorkspaceExternalID struct {
	bun.BaseModel `bun:"table:workspace_external_ids"`

	WorkspaceID    string    `bun:"workspace_id,pk" json:"workspace_id"`
	OrganizationID string    `bun:"organization_id,notnull" json:"-"`
	ExternalID     string    `bun:"external_id,notnull" json:"external_id"`
	UpdatedAt      time.Time `bun:"updated_at,notnull,default:current_timestamp" json:"updated_at"`
}
