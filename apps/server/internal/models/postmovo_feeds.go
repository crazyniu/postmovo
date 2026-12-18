package models

import (
	"time"

	"github.com/uptrace/bun"
)

// ContentFeed is an RSS or Atom feed a workspace follows (PostMovo, Buffer's Feeds).
type ContentFeed struct {
	bun.BaseModel `bun:"table:content_feeds,alias:cf"`

	ID          string     `bun:"id,pk" json:"id"`
	WorkspaceID string     `bun:"workspace_id,notnull" json:"-"`
	URL         string     `bun:"url,notnull" json:"url"`
	Title       string     `bun:"title,notnull" json:"title"`
	SiteURL     string     `bun:"site_url,notnull" json:"site_url"`
	FetchedAt   *time.Time `bun:"fetched_at" json:"fetched_at,omitempty"`
	LastError   string     `bun:"last_error,notnull" json:"last_error"`
	CreatedAt   time.Time  `bun:"created_at,notnull,default:current_timestamp" json:"created_at"`
}

// ContentFeedItem is one of a feed's latest items.
type ContentFeedItem struct {
	bun.BaseModel `bun:"table:content_feed_items"`

	ID          string     `bun:"id,pk" json:"id"`
	FeedID      string     `bun:"feed_id,notnull" json:"feed_id"`
	WorkspaceID string     `bun:"workspace_id,notnull" json:"-"`
	GUID        string     `bun:"guid,notnull" json:"-"`
	Title       string     `bun:"title,notnull" json:"title"`
	Excerpt     string     `bun:"excerpt,notnull" json:"excerpt"`
	URL         string     `bun:"url,notnull" json:"url"`
	PublishedAt *time.Time `bun:"published_at" json:"published_at,omitempty"`
	CreatedAt   time.Time  `bun:"created_at,notnull,default:current_timestamp" json:"created_at"`
}
