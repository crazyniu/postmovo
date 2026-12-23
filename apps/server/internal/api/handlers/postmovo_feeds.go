package handlers

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/api/middleware"
	"github.com/openpost/backend/internal/database"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/postmovofeeds"
	"github.com/openpost/backend/internal/services/workspaceaccess"
)

// PostMovo, as Buffer: Create › Feeds. A workspace follows RSS and Atom
// feeds and turns their items into ideas or posts. Everyone who can read the
// workspace sees them; editors add, refresh and remove them.

const tagContentFeeds = "Feeds"

// FeedsHandler serves a workspace's feeds and their latest items.
type FeedsHandler struct {
	db    *bun.DB
	auth  middleware.Authenticator
	feeds *postmovofeeds.Service
}

func NewFeedsHandler(db *bun.DB, auth middleware.Authenticator, reader postmovofeeds.Reader) *FeedsHandler {
	return &FeedsHandler{db: db, auth: auth, feeds: postmovofeeds.New(db, reader)}
}

// FeedSummary is a followed feed with how many items it holds.
type FeedSummary struct {
	models.ContentFeed `bun:",extend"`
	ItemCount          int `json:"item_count" bun:"item_count"`
}

type FeedListOutput struct {
	Body struct {
		Feeds []FeedSummary `json:"feeds"`
	}
}

type FeedOutput struct {
	Body models.ContentFeed
}

type FeedItemsOutput struct {
	Body struct {
		Items []models.ContentFeedItem `json:"items"`
	}
}

type FeedWorkspaceInput struct {
	WorkspaceID string `query:"workspace_id" required:"true" doc:"Workspace ID"`
}

type FeedItemsInput struct {
	WorkspaceID string `query:"workspace_id" required:"true" doc:"Workspace ID"`
	FeedID      string `query:"feed_id" doc:"Only this feed's items"`
	Offset      int    `query:"offset" default:"0" minimum:"0" doc:"Items to skip; one page holds 100"`
}

type AddFeedInput struct {
	Body struct {
		WorkspaceID string `json:"workspace_id" minLength:"1"`
		URL         string `json:"url" minLength:"1" maxLength:"2048" doc:"The feed's address, http or https"`
	}
}

type RefreshFeedInput struct {
	ID   string `path:"id"`
	Body struct {
		WorkspaceID string `json:"workspace_id" minLength:"1"`
	}
}

type DeleteFeedInput struct {
	ID          string `path:"id"`
	WorkspaceID string `query:"workspace_id" required:"true"`
}

func (h *FeedsHandler) RegisterRoutes(api huma.API) {
	op := func(id, method, path, summary string) huma.Operation {
		return huma.Operation{
			OperationID: id, Method: method, Path: "/feeds" + path, Summary: summary,
			Tags:        []string{tagContentFeeds},
			Middlewares: huma.Middlewares{middleware.AuthMiddleware(api, h.auth)},
			Errors:      []int{400, 403, 404, 409},
		}
	}

	huma.Register(api, op("list-feeds", http.MethodGet, "", "List the feeds the workspace follows"), h.listFeeds)
	huma.Register(api, op("add-feed", http.MethodPost, "", "Follow a feed; it is read at once"), h.addFeed)
	huma.Register(api, op("refresh-feed", http.MethodPost, "/{id}/refresh", "Read a feed again now"), h.refreshFeed)
	huma.Register(api, op("delete-feed", http.MethodDelete, "/{id}", "Stop following a feed and drop its items"), h.deleteFeed)
	huma.Register(api, op("list-feed-items", http.MethodGet, "/items", "List the newest feed items, newest first"), h.listFeedItems)
}

func (h *FeedsHandler) listFeeds(ctx context.Context, input *FeedWorkspaceInput) (*FeedListOutput, error) {
	if err := h.require(ctx, input.WorkspaceID, workspaceaccess.LevelRead); err != nil {
		return nil, err
	}
	out := &FeedListOutput{}
	out.Body.Feeds = []FeedSummary{}
	err := h.db.NewSelect().Model(&out.Body.Feeds).
		ColumnExpr("cf.*").
		ColumnExpr("(SELECT COUNT(*) FROM content_feed_items i WHERE i.feed_id = cf.id) AS item_count").
		Where("cf.workspace_id = ?", input.WorkspaceID).OrderExpr("cf.created_at, cf.id").Scan(ctx)
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to load the feeds")
	}
	return out, nil
}

func (h *FeedsHandler) addFeed(ctx context.Context, input *AddFeedInput) (*FeedOutput, error) {
	body := input.Body
	if err := h.require(ctx, body.WorkspaceID, workspaceaccess.LevelEdit); err != nil {
		return nil, err
	}
	address, err := feedAddress(body.URL)
	if err != nil {
		return nil, err
	}
	count, err := h.db.NewSelect().Model((*models.ContentFeed)(nil)).Where("workspace_id = ?", body.WorkspaceID).Count(ctx)
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to add the feed")
	}
	if count >= postmovofeeds.MaxFeeds {
		return nil, huma.Error400BadRequest("a workspace can follow up to 20 feeds; remove one first")
	}
	feed := models.ContentFeed{ID: uuid.NewString(), WorkspaceID: body.WorkspaceID, URL: address}
	if _, err := h.db.NewInsert().Model(&feed).Returning("created_at").Exec(ctx); err != nil {
		if database.IsUniqueViolation(err) {
			return nil, huma.Error409Conflict("this workspace already follows that feed")
		}
		return nil, huma.Error500InternalServerError("failed to add the feed")
	}
	// A feed that cannot be read is not kept, so a typo fails here, not an hour later.
	if err := h.feeds.Refresh(ctx, &feed); err != nil {
		_, _ = h.db.NewDelete().Model(&feed).WherePK().Exec(context.WithoutCancel(ctx))
		return nil, feedReadError(err, "failed to add the feed")
	}
	if err := postmovofeeds.Schedule(ctx, h.db, feed, time.Now()); err != nil {
		return nil, huma.Error500InternalServerError("failed to add the feed")
	}
	return &FeedOutput{Body: feed}, nil
}

func (h *FeedsHandler) refreshFeed(ctx context.Context, input *RefreshFeedInput) (*FeedOutput, error) {
	if err := h.require(ctx, input.Body.WorkspaceID, workspaceaccess.LevelEdit); err != nil {
		return nil, err
	}
	var feed models.ContentFeed
	err := h.db.NewSelect().Model(&feed).Where("id = ? AND workspace_id = ?", input.ID, input.Body.WorkspaceID).Scan(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, huma.Error404NotFound("feed not found")
	}
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to refresh the feed")
	}
	if err := h.feeds.Refresh(ctx, &feed); err != nil {
		return nil, feedReadError(err, "failed to refresh the feed")
	}
	if err := postmovofeeds.Schedule(ctx, h.db, feed, time.Now()); err != nil {
		return nil, huma.Error500InternalServerError("failed to refresh the feed")
	}
	return &FeedOutput{Body: feed}, nil
}

func (h *FeedsHandler) deleteFeed(ctx context.Context, input *DeleteFeedInput) (*struct{}, error) {
	if err := h.require(ctx, input.WorkspaceID, workspaceaccess.LevelEdit); err != nil {
		return nil, err
	}
	res, err := h.db.NewDelete().Model((*models.ContentFeed)(nil)).
		Where("id = ? AND workspace_id = ?", input.ID, input.WorkspaceID).Exec(ctx)
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to remove the feed")
	}
	if rows, _ := res.RowsAffected(); rows == 0 {
		return nil, huma.Error404NotFound("feed not found")
	}
	return nil, nil
}

func (h *FeedsHandler) listFeedItems(ctx context.Context, input *FeedItemsInput) (*FeedItemsOutput, error) {
	if err := h.require(ctx, input.WorkspaceID, workspaceaccess.LevelRead); err != nil {
		return nil, err
	}
	out := &FeedItemsOutput{}
	out.Body.Items = []models.ContentFeedItem{}
	query := h.db.NewSelect().Model(&out.Body.Items).Where("workspace_id = ?", input.WorkspaceID)
	if input.FeedID != "" {
		query = query.Where("feed_id = ?", input.FeedID)
	}
	if err := query.OrderExpr("COALESCE(published_at, created_at) DESC, id").Offset(int64(input.Offset)).Limit(100).Scan(ctx); err != nil {
		return nil, huma.Error500InternalServerError("failed to load the feed items")
	}
	return out, nil
}

func (h *FeedsHandler) require(ctx context.Context, workspaceID string, level workspaceaccess.Level) error {
	return requireWorkspaceLevel(ctx, h.db, workspaceID, middleware.GetUserID(ctx), level)
}

// feedAddress accepts an absolute http or https address without credentials.
func feedAddress(raw string) (string, error) {
	address := strings.TrimSpace(raw)
	parsed, err := url.Parse(address)
	if err != nil || (parsed.Scheme != "https" && parsed.Scheme != "http") || parsed.Host == "" || parsed.User != nil {
		return "", huma.Error400BadRequest("enter the feed's full address, starting with https://")
	}
	return parsed.String(), nil
}

// feedReadError shows why a feed could not be read; other failures stay generic.
func feedReadError(err error, fallback string) error {
	var readErr *postmovofeeds.ReadError
	if errors.As(err, &readErr) {
		return huma.Error400BadRequest(readErr.Error())
	}
	return huma.Error500InternalServerError(fallback)
}
