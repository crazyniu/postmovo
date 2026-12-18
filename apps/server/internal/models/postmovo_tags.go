package models

import (
	"time"

	"github.com/uptrace/bun"
)

// ContentTag is a PostMovo (Buffer) tag for posts and ideas.
type ContentTag struct {
	bun.BaseModel `bun:"table:content_tags"`

	ID             string    `bun:"id,pk" json:"id"`
	WorkspaceID    string    `bun:"workspace_id,notnull" json:"-"`
	Name           string    `bun:"name,notnull" json:"name"`
	NormalizedName string    `bun:"normalized_name,notnull" json:"-"`
	Color          string    `bun:"color,notnull" json:"color" enum:"blue,green,pink,amber,violet,teal,red,gray"`
	CreatedAt      time.Time `bun:"created_at,notnull,default:current_timestamp" json:"-"`
}

// PublicationTag puts a tag on a post.
type PublicationTag struct {
	bun.BaseModel `bun:"table:publication_tags"`

	PublicationID string `bun:"publication_id,pk" json:"publication_id"`
	TagID         string `bun:"tag_id,pk" json:"tag_id"`
	WorkspaceID   string `bun:"workspace_id,notnull" json:"-"`
}

// IdeaTag puts a tag on an idea (a Scratchpad item).
type IdeaTag struct {
	bun.BaseModel `bun:"table:idea_tags"`

	ItemID      string `bun:"item_id,pk" json:"item_id"`
	TagID       string `bun:"tag_id,pk" json:"tag_id"`
	WorkspaceID string `bun:"workspace_id,notnull" json:"-"`
}
