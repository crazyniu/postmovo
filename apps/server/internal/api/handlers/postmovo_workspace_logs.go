package handlers

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/api/middleware"
	"github.com/openpost/backend/internal/services/workspaceaccess"
	"github.com/openpost/backend/internal/services/workspacelogs"
)

// WorkspaceLogsHandler serves the Logs page (PostMovo): one list of what the
// workspace's webhooks, posts, channels and AI tools did.
type WorkspaceLogsHandler struct {
	db   *bun.DB
	auth middleware.Authenticator
	logs *workspacelogs.Service
}

func NewWorkspaceLogsHandler(db *bun.DB, auth middleware.Authenticator) *WorkspaceLogsHandler {
	return &WorkspaceLogsHandler{db: db, auth: auth, logs: workspacelogs.NewService(db)}
}

// WorkspaceLogFilter is what the list and its bars share.
type WorkspaceLogFilter struct {
	PathID    string    `path:"id" doc:"Workspace ID"`
	From      time.Time `query:"from" required:"true" doc:"Start of the period"`
	To        time.Time `query:"to" required:"true" doc:"End of the period, not included. At most 90 days after its start"`
	Kinds     string    `query:"kinds" doc:"Comma-separated: webhook, publishing, connection, tool. Empty reads all"`
	States    string    `query:"states" doc:"Comma-separated: ok, failed, pending. Empty reads all"`
	WebhookID string    `query:"webhook_id" doc:"Only what was sent to this endpoint"`
	Search    string    `query:"search" maxLength:"200" doc:"Finds the activity, where it went, the error, or the endpoint's HTTP status"`
}

type ListWorkspaceLogsInput struct {
	WorkspaceLogFilter
	Order  string `query:"order" enum:"newest,oldest" default:"newest"`
	Cursor string `query:"cursor" maxLength:"200" doc:"next_cursor of the page before"`
	Limit  int    `query:"limit" minimum:"1" maximum:"200" default:"50"`
}

type WorkspaceLogEntry struct {
	Kind           string    `json:"kind" enum:"webhook,publishing,connection,tool"`
	ID             string    `json:"id" doc:"ID of the record, unique among its kind"`
	CreatedAt      time.Time `json:"created_at"`
	State          string    `json:"state" enum:"ok,failed,pending"`
	Activity       string    `json:"activity" doc:"The event type or the tool"`
	Source         string    `json:"source" doc:"The endpoint, the channel, or the app that called"`
	Error          string    `json:"error,omitempty"`
	DurationMs     int64     `json:"duration_ms,omitempty" doc:"Measured for tool calls"`
	WebhookID      string    `json:"webhook_id,omitempty"`
	URL            string    `json:"url,omitempty" doc:"The webhook's address"`
	EventID        string    `json:"event_id,omitempty"`
	DeliveryStatus string    `json:"delivery_status,omitempty" enum:"pending,delivered,failed,cancelled"`
	Attempts       int       `json:"attempts,omitempty"`
	ResponseStatus int       `json:"response_status,omitempty" doc:"The endpoint's last HTTP status"`
	Scope          string    `json:"scope,omitempty" doc:"What the calling app may do"`
	PostID         string    `json:"post_id,omitempty"`
	AccountID      string    `json:"account_id,omitempty" doc:"The channel"`
	Platform       string    `json:"platform,omitempty"`
}

type ListWorkspaceLogsOutput struct {
	Body struct {
		Entries    []WorkspaceLogEntry `json:"entries"`
		NextCursor string              `json:"next_cursor,omitempty" doc:"Empty at the end"`
	}
}

type SummarizeWorkspaceLogsInput struct {
	WorkspaceLogFilter
	Bars int `query:"bars" minimum:"1" maximum:"60" default:"30" doc:"Equal steps the period is cut into"`
}

type WorkspaceLogBar struct {
	Step   int `json:"step" doc:"Which step of the period, from 0"`
	Total  int `json:"total"`
	Failed int `json:"failed"`
}

type SummarizeWorkspaceLogsOutput struct {
	Body struct {
		Total  int               `json:"total"`
		Failed int               `json:"failed"`
		Bars   []WorkspaceLogBar `json:"bars" doc:"Steps without an entry are left out"`
	}
}

func (h *WorkspaceLogsHandler) RegisterRoutes(api huma.API) {
	operation := func(id, path, summary string) huma.Operation {
		return huma.Operation{
			OperationID: id, Method: http.MethodGet, Path: path, Summary: summary, Tags: []string{tagWorkspaces},
			Description: "Deliveries to webhooks, attempts to publish, connected channels and your own AI tool calls. Without the right to edit the workspace only the tool calls.",
			Middlewares: huma.Middlewares{middleware.AuthMiddleware(api, h.auth)}, Errors: []int{400, 403, 404},
		}
	}
	huma.Register(api, operation("list-workspace-logs", "/workspaces/{id}/logs", "List what happened in a workspace"), h.list)
	huma.Register(api, operation("summarize-workspace-logs", "/workspaces/{id}/logs/summary", "Count what happened in a workspace"), h.summarize)
}

const longestLogPeriod = 90 * 24 * time.Hour

func (h *WorkspaceLogsHandler) filter(ctx context.Context, input WorkspaceLogFilter) (workspacelogs.Filter, error) {
	userID := middleware.GetUserID(ctx)
	if err := requireWorkspaceLevel(ctx, h.db, input.PathID, userID, workspaceaccess.LevelRead); err != nil {
		return workspacelogs.Filter{}, err
	}
	everything, err := workspaceEditAllowed(ctx, h.db, input.PathID, userID)
	if err != nil {
		return workspacelogs.Filter{}, huma.Error500InternalServerError("failed to check workspace access")
	}
	if !input.From.Before(input.To) || input.To.Sub(input.From) > longestLogPeriod {
		return workspacelogs.Filter{}, huma.Error400BadRequest("choose a period of up to 90 days")
	}
	kinds, known := chosenOf(input.Kinds, workspacelogs.KindWebhook, workspacelogs.KindPublishing, workspacelogs.KindConnection, workspacelogs.KindTool)
	if !known {
		return workspacelogs.Filter{}, huma.Error400BadRequest("unknown kind of log entry")
	}
	states, known := chosenOf(input.States, workspacelogs.StateOK, workspacelogs.StateFailed, workspacelogs.StatePending)
	if !known {
		return workspacelogs.Filter{}, huma.Error400BadRequest("unknown state of a log entry")
	}
	return workspacelogs.Filter{
		WorkspaceID: input.PathID, UserID: userID, Everything: everything, Kinds: kinds, States: states,
		WebhookID: input.WebhookID, Search: strings.TrimSpace(input.Search), From: input.From, To: input.To,
	}, nil
}

// chosenOf splits a comma-separated choice and reports whether every part is one of the known.
func chosenOf(text string, known ...string) ([]string, bool) {
	chosen := strings.FieldsFunc(text, func(r rune) bool { return r == ',' || r == ' ' })
	return chosen, !slices.ContainsFunc(chosen, func(value string) bool { return !slices.Contains(known, value) })
}

func (h *WorkspaceLogsHandler) list(ctx context.Context, input *ListWorkspaceLogsInput) (*ListWorkspaceLogsOutput, error) {
	filter, err := h.filter(ctx, input.WorkspaceLogFilter)
	if err != nil {
		return nil, err
	}
	entries, next, err := h.logs.List(ctx, filter, workspacelogs.Page{Cursor: input.Cursor, Limit: input.Limit, Oldest: input.Order == "oldest"})
	if errors.Is(err, workspacelogs.ErrCursor) {
		return nil, huma.Error400BadRequest("invalid cursor")
	}
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to load the logs")
	}
	out := &ListWorkspaceLogsOutput{}
	out.Body.NextCursor = next
	out.Body.Entries = make([]WorkspaceLogEntry, len(entries))
	for index, entry := range entries {
		out.Body.Entries[index] = WorkspaceLogEntry{
			Kind: entry.Kind, ID: entry.ID, CreatedAt: entry.At.UTC(), State: entry.State, Activity: entry.Activity, Source: entry.Source,
			Error: entry.Error, DurationMs: entry.Duration, WebhookID: entry.WebhookID, URL: entry.Endpoint, EventID: entry.EventID,
			DeliveryStatus: entry.DeliveryStatus, Attempts: entry.Attempts, ResponseStatus: entry.ResponseStatus, Scope: entry.Scope,
			PostID: entry.PublicationID, AccountID: entry.AccountID, Platform: entry.Platform,
		}
	}
	return out, nil
}

func (h *WorkspaceLogsHandler) summarize(ctx context.Context, input *SummarizeWorkspaceLogsInput) (*SummarizeWorkspaceLogsOutput, error) {
	filter, err := h.filter(ctx, input.WorkspaceLogFilter)
	if err != nil {
		return nil, err
	}
	bars, err := h.logs.Bars(ctx, filter, input.Bars)
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to count the logs")
	}
	out := &SummarizeWorkspaceLogsOutput{}
	out.Body.Bars = make([]WorkspaceLogBar, len(bars))
	for index, bar := range bars {
		out.Body.Bars[index] = WorkspaceLogBar{Step: bar.Step, Total: bar.Total, Failed: bar.Failed}
		out.Body.Total += bar.Total
		out.Body.Failed += bar.Failed
	}
	return out, nil
}
