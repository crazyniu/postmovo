package models

import (
	"time"

	"github.com/uptrace/bun"
)

// Snippet is a PostMovo (Buffer) snippet: text a workspace adds to posts often.
// AutoAdd marks the one snippet added to every new post, such as a sign-off.
type Snippet struct {
	bun.BaseModel `bun:"table:snippets"`

	ID          string    `bun:"id,pk" json:"id"`
	WorkspaceID string    `bun:"workspace_id,notnull" json:"-"`
	Title       string    `bun:"title,notnull" json:"title"`
	Body        string    `bun:"body,notnull" json:"body"`
	AutoAdd     bool      `bun:"auto_add,notnull" json:"auto_add"`
	CreatedAt   time.Time `bun:"created_at,notnull,default:current_timestamp" json:"created_at"`
	UpdatedAt   time.Time `bun:"updated_at,notnull,default:current_timestamp" json:"updated_at"`
}
