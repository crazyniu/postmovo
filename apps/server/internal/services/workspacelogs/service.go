// Package workspacelogs reads what a workspace's records say happened: events
// sent to its webhooks, posts sent to networks, channels that were connected,
// and calls AI tools made. It stores nothing of its own.
package workspacelogs

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/textsearch"
)

// The kinds of entries.
const (
	KindWebhook    = "webhook"
	KindTool       = "tool"
	KindPublishing = "publishing"
	KindConnection = "connection"
)

// The ways an entry can stand.
const (
	StateOK      = "ok"
	StateFailed  = "failed"
	StatePending = "pending"
)

const (
	MaxLimit = 200
	// MaxBars bounds the steps a period is cut into.
	MaxBars = 60
)

// ErrCursor is a cursor this package did not make.
var ErrCursor = errors.New("invalid cursor")

// Entry is one thing that happened. Which of the later fields are set depends
// on its kind.
type Entry struct {
	Kind string `bun:"kind"`
	// ID is unique among one kind.
	ID       string    `bun:"id"`
	At       time.Time `bun:"at"`
	State    string    `bun:"state"`
	Activity string    `bun:"activity"`
	Source   string    `bun:"source"`
	Error    string    `bun:"error"`
	// Duration in milliseconds, measured for tool calls.
	Duration int64 `bun:"duration"`

	WebhookID      string `bun:"webhook_id"`
	Endpoint       string `bun:"endpoint"`
	EventID        string `bun:"event_id"`
	DeliveryStatus string `bun:"delivery_status"`
	Attempts       int    `bun:"attempts"`
	ResponseStatus int    `bun:"response_status"`
	Scope          string `bun:"scope"`
	PublicationID  string `bun:"publication_id"`
	AccountID      string `bun:"account_id"`
	Platform       string `bun:"platform"`
}

// Filter says which entries to read. The reader's user ID limits tool calls to
// their own; Everything is for members who may see the other kinds.
type Filter struct {
	WorkspaceID string
	UserID      string
	Everything  bool
	Kinds       []string
	States      []string
	WebhookID   string
	Search      string
	From        time.Time
	To          time.Time
}

// Page is a stretch of the entries.
type Page struct {
	Cursor string
	Limit  int
	// Oldest reads from the start of the period on.
	Oldest bool
}

type Service struct{ db *bun.DB }

func NewService(db *bun.DB) *Service { return &Service{db: db} }

const columns = "kind, id, at, state, activity, source, error, duration, webhook_id, endpoint, event_id, delivery_status, attempts, response_status, scope, publication_id, account_id, platform"

// sources names the same columns for every kind, in the order of columns. The
// first three values are the workspace and the period. A thread's parts record
// their own "published"; only the one of the whole post is an entry.
var sources = map[string]string{
	KindWebhook: `SELECT 'webhook', delivery.id, delivery.created_at,
		CASE delivery.status WHEN 'delivered' THEN 'ok' WHEN 'pending' THEN 'pending' ELSE 'failed' END,
		delivery.event_type, COALESCE(NULLIF(webhook.name, ''), webhook.url), delivery.last_error, 0::bigint,
		webhook.id, webhook.url, delivery.event_id, delivery.status, delivery.attempt_count, delivery.response_status, '', '', '', ''
		FROM workspace_webhook_deliveries AS delivery JOIN workspace_webhooks AS webhook ON webhook.id = delivery.webhook_id
		WHERE webhook.workspace_id = ? AND delivery.created_at >= ? AND delivery.created_at < ?`,
	KindTool: `SELECT 'tool', call.id, call.created_at, CASE call.status WHEN 'success' THEN 'ok' ELSE 'failed' END,
		call.tool_name, COALESCE(call.client_name, ''), COALESCE(call.error_message, ''), call.duration_ms,
		'', '', '', '', 0, 0, COALESCE(call.client_scope, ''), '', '', ''
		FROM mcp_tool_calls AS call
		WHERE COALESCE(call.workspace_id, '') IN ('', ?) AND call.created_at >= ? AND call.created_at < ? AND call.user_id = ?`,
	KindPublishing: `SELECT 'publishing', event.id, event.created_at, CASE event.type WHEN 'published' THEN 'ok' WHEN 'failed' THEN 'failed' ELSE 'pending' END,
		'post.' || event.type, COALESCE(NULLIF(account.display_name, ''), account.account_username, ''),
		CASE event.type WHEN 'published' THEN '' ELSE event.message END, 0::bigint,
		'', '', '', '', 0, 0, '', event.publication_id, COALESCE(account.id, ''), COALESCE(account.platform, rendition.platform, '')
		FROM publication_lifecycle_events AS event
		LEFT JOIN renditions AS rendition ON rendition.id = event.rendition_id
		LEFT JOIN social_accounts AS account ON account.id = rendition.social_account_id
		WHERE event.workspace_id = ? AND event.created_at >= ? AND event.created_at < ? AND event.type IN ('published', 'failed', 'retried')
			AND (event.type <> 'published' OR event.metadata_json::jsonb ->> 'segment_id' IS NULL)`,
	KindConnection: `SELECT 'connection', account.id, account.created_at, CASE WHEN account.is_active THEN 'ok' ELSE 'failed' END,
		'channel.connected', COALESCE(NULLIF(account.display_name, ''), account.account_username, ''),
		CASE WHEN account.is_active THEN '' ELSE COALESCE(account.error_message, '') END, 0::bigint,
		'', '', '', '', 0, 0, '', '', account.id, account.platform
		FROM social_accounts AS account
		WHERE account.workspace_id = ? AND account.created_at >= ? AND account.created_at < ?`,
}

// entries is the query every read starts from: the sources of the wanted kinds
// put together, then narrowed. It is nil when no kind is left.
func (s *Service) entries(filter Filter) *bun.SelectQuery {
	kinds := []string{KindTool}
	if filter.Everything {
		kinds = append(kinds, KindWebhook, KindPublishing, KindConnection)
	}
	parts, arguments := []string{}, []any{}
	for _, kind := range kinds {
		if len(filter.Kinds) > 0 && !slices.Contains(filter.Kinds, kind) {
			continue
		}
		parts, arguments = append(parts, sources[kind]), append(arguments, filter.WorkspaceID, filter.From.UTC(), filter.To.UTC())
		if kind == KindTool {
			arguments = append(arguments, filter.UserID)
		}
	}
	if len(parts) == 0 {
		return nil
	}
	query := s.db.NewSelect().TableExpr("("+strings.Join(parts, " UNION ALL ")+") AS entry ("+columns+")", arguments...)
	if len(filter.States) > 0 {
		query = query.Where("entry.state IN (?)", bun.List(filter.States))
	}
	if filter.WebhookID != "" {
		query = query.Where("entry.webhook_id = ?", filter.WebhookID)
	}
	if filter.Search != "" {
		// Someone who types a status code means the endpoint's answer.
		pattern := textsearch.ContainsPattern(filter.Search)
		query = query.Where("("+strings.Join([]string{
			textsearch.Contains("entry.activity"), textsearch.Contains("entry.source"), textsearch.Contains("entry.error"),
			textsearch.Contains("entry.endpoint"), "entry.response_status::text = ?",
		}, " OR ")+")", pattern, pattern, pattern, pattern, filter.Search)
	}
	return query
}

// List reads one page and the cursor of the next, empty at the end.
func (s *Service) List(ctx context.Context, filter Filter, page Page) ([]Entry, string, error) {
	entries := []Entry{}
	query := s.entries(filter)
	if query == nil {
		return entries, "", nil
	}
	after, direction := "<", "DESC"
	if page.Oldest {
		after, direction = ">", "ASC"
	}
	if page.Cursor != "" {
		at, id, err := readCursor(page.Cursor)
		if err != nil {
			return nil, "", err
		}
		query = query.Where("(entry.at, entry.kind || entry.id) "+after+" (?, ?)", at, id)
	}
	limit := min(max(page.Limit, 1), MaxLimit)
	if err := query.ColumnExpr(columns).OrderExpr("entry.at "+direction+", entry.kind || entry.id "+direction).Limit(int64(limit)+1).Scan(ctx, &entries); err != nil {
		return nil, "", fmt.Errorf("list workspace logs: %w", err)
	}
	if len(entries) <= limit {
		return entries, "", nil
	}
	entries = entries[:limit]
	last := entries[limit-1]
	return entries, strconv.FormatInt(last.At.UnixMicro(), 10) + "_" + last.Kind + last.ID, nil
}

func readCursor(cursor string) (time.Time, string, error) {
	at, id, found := strings.Cut(cursor, "_")
	micros, err := strconv.ParseInt(at, 10, 64)
	if !found || err != nil {
		return time.Time{}, "", ErrCursor
	}
	return time.UnixMicro(micros).UTC(), id, nil
}

// Bar is one step of the period and what happened in it.
type Bar struct {
	Step   int `bun:"step"`
	Total  int `bun:"total"`
	Failed int `bun:"failed"`
}

// Bars cuts the period into equal steps and counts each; an empty step is left out.
func (s *Service) Bars(ctx context.Context, filter Filter, steps int) ([]Bar, error) {
	bars := []Bar{}
	query := s.entries(filter)
	if query == nil {
		return bars, nil
	}
	steps = min(max(steps, 1), MaxBars)
	err := query.
		ColumnExpr("width_bucket(extract(epoch FROM entry.at), extract(epoch FROM ?::timestamptz), extract(epoch FROM ?::timestamptz), ?) - 1 AS step", filter.From.UTC(), filter.To.UTC(), steps).
		ColumnExpr("COUNT(*) AS total").
		ColumnExpr("COUNT(*) FILTER (WHERE entry.state = ?) AS failed", StateFailed).
		GroupExpr("1").OrderExpr("1").Scan(ctx, &bars)
	if err != nil {
		return nil, fmt.Errorf("count workspace logs: %w", err)
	}
	return bars, nil
}
