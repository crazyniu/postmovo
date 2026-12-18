package models

import (
	"time"

	"github.com/uptrace/bun"
)

// IdeaGroup is a PostMovo Ideas board column.
type IdeaGroup struct {
	bun.BaseModel `bun:"table:idea_groups"`

	ID          string    `bun:"id,pk" json:"id"`
	WorkspaceID string    `bun:"workspace_id,notnull" json:"-"`
	Name        string    `bun:"name,notnull" json:"name"`
	Position    int       `bun:"position,notnull" json:"position"`
	CreatedAt   time.Time `bun:"created_at,notnull,default:current_timestamp" json:"-"`
	UpdatedAt   time.Time `bun:"updated_at,notnull,default:current_timestamp" json:"-"`
}

// IdeaPlacement puts a Scratchpad item in a board column.
type IdeaPlacement struct {
	bun.BaseModel `bun:"table:idea_placements"`

	ItemID      string `bun:"item_id,pk" json:"item_id"`
	WorkspaceID string `bun:"workspace_id,notnull" json:"-"`
	GroupID     string `bun:"group_id,notnull" json:"group_id"`
	Position    int    `bun:"position,notnull" json:"position"`
}
