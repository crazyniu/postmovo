// Package postmovofeeds keeps the RSS and Atom feeds a workspace follows on
// Create (PostMovo, Buffer's Feeds). Adding or refreshing a feed reads it at
// once; a self-scheduling job reads each feed again every hour.
package postmovofeeds

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/jobregistry"
	"github.com/openpost/backend/internal/models"
)

// MaxFeeds bounds how many feeds one workspace follows.
const MaxFeeds = 20

// keepItems is how many of a feed's newest items stay stored.
const keepItems = 50

// RefreshEvery is how often the background job reads each feed.
const RefreshEvery = time.Hour

// Reader fetches and parses one feed; HTTPReader in production.
type Reader interface {
	ReadFeed(ctx context.Context, address string) (FeedDocument, error)
}

type Service struct {
	db     *bun.DB
	reader Reader
}

func New(db *bun.DB, reader Reader) *Service {
	return &Service{db: db, reader: reader}
}

// ReadError is a feed that could not be read or parsed. Its message is safe
// to show: the reader words it for people.
type ReadError struct{ Err error }

func (e *ReadError) Error() string { return e.Err.Error() }
func (e *ReadError) Unwrap() error { return e.Err }

// Refresh reads the feed now and stores its newest items. A failed read is
// recorded on the feed as its last error and returned as a *ReadError.
func (s *Service) Refresh(ctx context.Context, feed *models.ContentFeed) error {
	document, readErr := s.reader.ReadFeed(ctx, feed.URL)
	now := time.Now().UTC()
	if readErr != nil {
		feed.LastError = readErr.Error()
		if _, err := s.db.NewUpdate().Model(feed).Column("last_error").WherePK().Exec(ctx); err != nil {
			return err
		}
		return &ReadError{Err: readErr}
	}
	feed.LastError = ""
	feed.FetchedAt = &now
	if document.Title != "" {
		feed.Title = document.Title
	}
	feed.SiteURL = document.SiteURL
	return s.db.RunInTx(ctx, &sql.TxOptions{}, func(ctx context.Context, tx bun.Tx) error {
		if _, err := tx.NewUpdate().Model(feed).Column("title", "site_url", "fetched_at", "last_error").WherePK().Exec(ctx); err != nil {
			return err
		}
		items := newestItems(document.Items, keepItems)
		for _, entry := range items {
			item := models.ContentFeedItem{
				ID: uuid.NewString(), FeedID: feed.ID, WorkspaceID: feed.WorkspaceID, GUID: entry.GUID,
				Title: entry.Title, Excerpt: entry.Excerpt, URL: entry.URL, PublishedAt: entry.PublishedAt,
			}
			if _, err := tx.NewInsert().Model(&item).
				On("CONFLICT (feed_id, guid) DO UPDATE").
				Set("title = EXCLUDED.title, excerpt = EXCLUDED.excerpt, url = EXCLUDED.url, published_at = EXCLUDED.published_at").
				Exec(ctx); err != nil {
				return err
			}
		}
		// Keep only the newest items; items without a date count from when they arrived.
		_, err := tx.NewDelete().Model((*models.ContentFeedItem)(nil)).
			Where("feed_id = ?", feed.ID).
			Where("id NOT IN (?)", tx.NewSelect().Model((*models.ContentFeedItem)(nil)).Column("id").
				Where("feed_id = ?", feed.ID).OrderExpr("COALESCE(published_at, created_at) DESC, id").Limit(keepItems)).
			Exec(ctx)
		return err
	})
}

// newestItems keeps the limit newest entries. An entry without a date counts as
// new, as it does when old items are removed; equal ones keep the feed's order.
func newestItems(entries []FeedEntry, limit int) []FeedEntry {
	newest := slices.Clone(entries)
	slices.SortStableFunc(newest, func(a, b FeedEntry) int {
		switch {
		case a.PublishedAt == nil && b.PublishedAt == nil:
			return 0
		case a.PublishedAt == nil:
			return -1
		case b.PublishedAt == nil:
			return 1
		default:
			return b.PublishedAt.Compare(*a.PublishedAt)
		}
	})
	return newest[:min(len(newest), limit)]
}

type jobPayload struct {
	FeedID string `json:"feed_id"`
}

// Schedule queues the feed's next background read for the hour after now.
// Reads due in the same hour share one job, so a manual refresh never
// starts a second chain.
func Schedule(ctx context.Context, db bun.IDB, feed models.ContentFeed, now time.Time) error {
	payload, err := json.Marshal(jobPayload{FeedID: feed.ID})
	if err != nil {
		return err
	}
	next := now.UTC().Truncate(RefreshEvery).Add(RefreshEvery)
	_, _, err = jobregistry.Enqueue(ctx, db, jobregistry.Spec{
		Type: jobregistry.TypePostmovoFeedRefresh, Payload: string(payload), RunAt: next,
		Identity: jobregistry.Identity{ScopeID: feed.WorkspaceID, DedupeKey: feed.ID + ":" + strconv.FormatInt(next.Unix(), 10)},
		Coalesce: true,
	})
	return err
}

// HandleJob queues the feed's next read and then reads it, so no failure of this
// read ends the chain. A feed removed since the job was queued ends it; a failed
// read is kept on the feed.
func (s *Service) HandleJob(ctx context.Context, payload string) error {
	var decoded jobPayload
	if err := json.Unmarshal([]byte(payload), &decoded); err != nil || decoded.FeedID == "" {
		return fmt.Errorf("decode feed refresh job: %w", errors.Join(err, errors.New("feed refresh job has no feed ID")))
	}
	var feed models.ContentFeed
	err := s.db.NewSelect().Model(&feed).Where("id = ?", decoded.FeedID).Scan(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if err := Schedule(ctx, s.db, feed, time.Now()); err != nil {
		return err
	}
	var readErr *ReadError
	if err := s.Refresh(ctx, &feed); err != nil && !errors.As(err, &readErr) {
		return err
	}
	return nil
}
