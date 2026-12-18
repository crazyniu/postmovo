package models

import (
	"time"

	"github.com/uptrace/bun"
)

// PostTemplate is a PostMovo (Buffer) post template: a workspace's own text starter.
type PostTemplate struct {
	bun.BaseModel `bun:"table:post_templates"`

	ID          string    `bun:"id,pk" json:"id"`
	WorkspaceID string    `bun:"workspace_id,notnull" json:"-"`
	Title       string    `bun:"title,notnull" json:"title"`
	Body        string    `bun:"body,notnull" json:"body"`
	CreatedAt   time.Time `bun:"created_at,notnull,default:current_timestamp" json:"created_at"`
	UpdatedAt   time.Time `bun:"updated_at,notnull,default:current_timestamp" json:"updated_at"`
}
