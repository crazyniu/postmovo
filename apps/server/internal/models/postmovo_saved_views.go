package models

import (
	"time"

	"github.com/uptrace/bun"
)

// SavedView is one person's named shortcut to a page and its filters.
type SavedView struct {
	bun.BaseModel `bun:"table:saved_views"`

	ID          string    `bun:"id,pk" json:"id"`
	WorkspaceID string    `bun:"workspace_id,notnull" json:"-"`
	UserID      string    `bun:"user_id,notnull" json:"-"`
	Name        string    `bun:"name,notnull" json:"name"`
	Path        string    `bun:"path,notnull" json:"path" doc:"The app page and its filters, as a local path with a query"`
	Position    int       `bun:"position,notnull" json:"-"`
	CreatedAt   time.Time `bun:"created_at,nullzero,notnull,default:current_timestamp" json:"-"`
}
