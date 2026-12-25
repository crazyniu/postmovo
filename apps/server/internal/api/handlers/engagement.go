package handlers

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/openpost/backend/internal/api/middleware"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/engagement"
)

type EngagementHandler struct {
	auth       middleware.Authenticator
	engagement *engagement.Service
}

func NewEngagementHandler(auth middleware.Authenticator, engagementService *engagement.Service) *EngagementHandler {
	return &EngagementHandler{auth: auth, engagement: engagementService}
}

type ListEngagementInput struct {
	Kind          string `query:"kind" enum:"comment,mention,review" doc:"Filter account activity by kind; omit for all engagement"`
	WorkspaceID   string `query:"workspace_id" required:"true"`
	Platform      string `query:"platform"`
	AccountID     string `query:"account_id"`
	AccountIDs    string `query:"account_ids" maxLength:"8000" doc:"Comma-separated channels; items of any of them"`
	PublicationID string `query:"publication_id"`
	IncludeOwn    bool   `query:"include_own" doc:"Also list what this workspace wrote under its posts (is_ours)"`
	Order         string `query:"order" enum:"newest,oldest" default:"newest"`
	Search        string `query:"search" maxLength:"200" doc:"Match comment, mention or review text and author name or handle, ignoring case"`
	UnreadOnly    bool   `query:"unread_only"`
	AnsweredOnly  bool   `query:"answered_only" doc:"Only items someone answered or marked answered"`
	FollowUpOnly  bool   `query:"follow_up_only" doc:"Only items flagged for follow-up"`
	Archived      bool   `query:"archived"`
	Limit         int    `query:"limit" default:"50" minimum:"1" maximum:"100"`
	Offset        int    `query:"offset" default:"0" minimum:"0"`
	Cursor        string `query:"cursor" doc:"Opaque cursor for stable older-page pagination"`
}

type EngagementPage struct {
	Items      []models.EngagementItem `json:"items"`
	Total      int                     `json:"total"`
	SyncStates []EngagementSyncState   `json:"sync_states"`
	NextCursor string                  `json:"next_cursor,omitempty"`
}

type ListEngagementOutput struct{ Body EngagementPage }

type SetEngagementStateInput struct {
	Body struct {
		WorkspaceID string   `json:"workspace_id" required:"true"`
		IDs         []string `json:"ids" required:"true"`
		Read        *bool    `json:"read,omitempty"`
		Archived    *bool    `json:"archived,omitempty"`
		FollowUp    *bool    `json:"follow_up,omitempty" doc:"Flag or clear follow-up for the Workspace, independently of read and archive state"`

		DiscardReply bool `json:"discard_reply,omitempty" doc:"Throw away prepared_reply of these comments"`
	}
}

type EngagementActionInput struct {
	ItemID string `path:"item_id"`
	Body   struct {
		WorkspaceID       string `json:"workspace_id" required:"true"`
		Action            string `json:"action" enum:"reply,comment,delete_reply,hide,unhide,delete,like,unlike" required:"true" doc:"comment writes a new comment on the post this item belongs to; unhide shows a hidden comment again"`
		Message           string `json:"message,omitempty"`
		ClientOperationID string `json:"client_operation_id,omitempty" maxLength:"128"`
	}
}

// EngagementSyncState exposes durable, safe collection health without provider
// cursors or raw response data.
type EngagementSyncState struct {
	Feed            string    `json:"feed,omitempty"`
	ID              string    `json:"id"`
	RenditionID     string    `json:"rendition_id"`
	SocialAccountID string    `json:"social_account_id"`
	Platform        string    `json:"platform"`
	Status          string    `json:"status"`
	ErrorCode       string    `json:"error_code"`
	ErrorMessage    string    `json:"error_message"`
	LastSuccessAt   time.Time `json:"last_success_at,omitempty,omitzero"`
	NextSyncAt      time.Time `json:"next_sync_at,omitempty,omitzero"`
}

type RefreshCapabilitiesInput struct {
	Body struct {
		WorkspaceID string `json:"workspace_id" required:"true"`
	}
}

type RefreshCapabilityOutcome struct {
	JobIDs    []string `json:"job_ids,omitempty" doc:"Durable collection jobs to observe before presenting upstream refresh completion"`
	Status    string   `json:"status" enum:"queued,failed,unavailable"`
	Queued    int      `json:"queued"`
	ErrorCode string   `json:"error_code,omitempty"`
}

type RefreshCapabilityOutput struct {
	Body RefreshCapabilityOutcome
}

type engagementCursorPayload struct {
	OccurredAt time.Time `json:"occurred_at"`
	CreatedAt  time.Time `json:"created_at"`
	ID         string    `json:"id"`
}

func encodeEngagementCursor(cursor *engagement.Cursor) string {
	if cursor == nil {
		return ""
	}
	payload, err := json.Marshal(engagementCursorPayload{
		OccurredAt: cursor.OccurredAt, CreatedAt: cursor.CreatedAt, ID: cursor.ID,
	})
	if err != nil {
		return ""
	}
	return base64.RawURLEncoding.EncodeToString(payload)
}

func parseEngagementCursor(value string) (*engagement.Cursor, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, nil
	}
	payload, err := base64.RawURLEncoding.DecodeString(value)
	if err != nil {
		return nil, err
	}
	var cursor engagementCursorPayload
	if err := json.Unmarshal(payload, &cursor); err != nil {
		return nil, err
	}
	if cursor.OccurredAt.IsZero() || cursor.CreatedAt.IsZero() || strings.TrimSpace(cursor.ID) == "" {
		return nil, errors.New("engagement cursor is incomplete")
	}
	return &engagement.Cursor{
		OccurredAt: cursor.OccurredAt.UTC(), CreatedAt: cursor.CreatedAt.UTC(), ID: cursor.ID,
	}, nil
}

func (h *EngagementHandler) RegisterRoutes(api huma.API) {
	h.registerBulkEngagementRead(api)
	h.registerInboxFreshnessRoutes(api)
	huma.Register(api, huma.Operation{
		OperationID: "list-engagement",
		Method:      http.MethodGet, Path: "/engagement", Summary: "List stored replies and comments",
		Tags: []string{tagEngagement}, Middlewares: huma.Middlewares{middleware.AuthMiddleware(api, h.auth)},
	}, h.listEngagement)

	huma.Register(api, huma.Operation{
		OperationID: "set-engagement-state",
		Method:      http.MethodPost, Path: "/engagement/state", Summary: "Mark engagement read or archived",
		Tags: []string{tagEngagement}, Middlewares: huma.Middlewares{middleware.AuthMiddleware(api, h.auth)},
	}, h.setEngagementState)

	huma.Register(api, huma.Operation{
		OperationID: "queue-engagement-action",
		Method:      http.MethodPost, Path: "/engagement/{item_id}/actions", Summary: "Queue a reply or moderation action",
		Tags: []string{tagEngagement}, Middlewares: huma.Middlewares{middleware.AuthMiddleware(api, h.auth)},
	}, h.queueEngagementAction)

	huma.Register(api, huma.Operation{
		OperationID: "refresh-engagement",
		Method:      http.MethodPost, Path: "/engagement/refresh", Summary: "Queue engagement collection",
		Tags: []string{tagEngagement}, Middlewares: huma.Middlewares{middleware.AuthMiddleware(api, h.auth)},
	}, h.refreshEngagement)
}

func (h *EngagementHandler) listEngagement(ctx context.Context, input *ListEngagementInput) (*ListEngagementOutput, error) {
	if h.engagement == nil {
		return nil, huma.Error503ServiceUnavailable("engagement service is unavailable")
	}
	cursor, err := parseEngagementCursor(input.Cursor)
	if err != nil || (cursor != nil && input.Offset != 0) {
		return nil, huma.Error400BadRequest("invalid engagement cursor")
	}
	page, err := h.engagement.ListEngagement(ctx, engagementActor(ctx), engagement.Query{
		WorkspaceID: input.WorkspaceID, Platform: input.Platform, AccountID: input.AccountID, AccountIDs: strings.FieldsFunc(input.AccountIDs, func(separator rune) bool { return separator == ',' }),
		IncludeOwn: input.IncludeOwn, OldestFirst: input.Order == "oldest",
		PublicationID: input.PublicationID, Kind: input.Kind, Search: input.Search, UnreadOnly: input.UnreadOnly, AnsweredOnly: input.AnsweredOnly,
		FollowUpOnly: input.FollowUpOnly, Archived: input.Archived, Limit: input.Limit, Offset: input.Offset, Cursor: cursor,
	})
	if err != nil {
		return nil, engagementHTTPError(err, "failed to load engagement")
	}
	states, err := h.engagement.ListEngagementSyncStates(ctx, engagementActor(ctx), input.WorkspaceID)
	if err != nil {
		return nil, engagementHTTPError(err, "failed to load engagement sync state")
	}
	safeStates := make([]EngagementSyncState, 0, len(states))
	for _, state := range states {
		safeStates = append(safeStates, EngagementSyncState{
			Feed: state.Feed,
			ID:   state.ID, RenditionID: state.RenditionID, SocialAccountID: state.SocialAccountID,
			Platform: state.Platform, Status: state.Status, ErrorCode: state.ErrorCode,
			ErrorMessage: state.ErrorMessage, LastSuccessAt: state.LastSuccessAt, NextSyncAt: state.NextSyncAt,
		})
	}
	return &ListEngagementOutput{Body: EngagementPage{
		Items: page.Items, Total: page.Total, SyncStates: safeStates,
		NextCursor: encodeEngagementCursor(page.NextCursor),
	}}, nil
}

func (h *EngagementHandler) setEngagementState(ctx context.Context, input *SetEngagementStateInput) (*struct{}, error) {
	if h.engagement == nil {
		return nil, huma.Error503ServiceUnavailable("engagement service is unavailable")
	}
	if input.Body.Read == nil && input.Body.Archived == nil && input.Body.FollowUp == nil && !input.Body.DiscardReply {
		return nil, huma.Error400BadRequest("read, archived or follow_up is required")
	}
	change := engagement.StateChange{Read: input.Body.Read, Archived: input.Body.Archived, FollowUp: input.Body.FollowUp, DiscardReply: input.Body.DiscardReply}
	if err := h.engagement.SetEngagementState(ctx, engagementActor(ctx), input.Body.WorkspaceID, input.Body.IDs, change); err != nil {
		return nil, engagementHTTPError(err, "failed to update engagement")
	}
	return nil, nil
}

type EngagementActionOutput struct {
	Body EngagementActionOutputBody
}

// EngagementActionOutputBody answers a queued action.
type EngagementActionOutputBody struct {
	JobID            string `json:"job_id"`
	AwaitingApproval bool   `json:"awaiting_approval,omitempty" doc:"True for a YouTube reply that goes out only once a person sends it in PostMovo. There is no job then."`
}

func (h *EngagementHandler) queueEngagementAction(ctx context.Context, input *EngagementActionInput) (*EngagementActionOutput, error) {
	if h.engagement == nil {
		return nil, huma.Error503ServiceUnavailable("engagement service is unavailable")
	}
	if input.Body.Action == "reply" && strings.TrimSpace(input.Body.Message) == "" {
		return nil, huma.Error400BadRequest("message is required for a reply")
	}
	actor := engagementActor(ctx)
	if actor.CredentialWorkspaceID != "" && actor.CredentialWorkspaceID != input.Body.WorkspaceID {
		return nil, huma.Error403Forbidden("workspace access denied")
	}
	actor.CredentialWorkspaceID = input.Body.WorkspaceID
	jobID, err := h.engagement.QueueEngagementActionReceipt(ctx, actor, input.ItemID, input.Body.Action, input.Body.Message, input.Body.ClientOperationID)
	if err != nil {
		if errors.Is(err, engagement.ErrOperationConflict) || errors.Is(err, engagement.ErrReviewReplyBusy) {
			return nil, huma.Error409Conflict(err.Error())
		}
		if refused := replyRefusal(err); refused != nil {
			return nil, refused
		}
		if errors.Is(err, engagement.ErrAccessDenied) || errors.Is(err, engagement.ErrNotFound) {
			return nil, engagementHTTPError(err, "failed to queue engagement action")
		}
		return nil, huma.Error400BadRequest(err.Error())
	}
	return &EngagementActionOutput{Body: EngagementActionOutputBody{JobID: jobID, AwaitingApproval: jobID == ""}}, nil
}

func (h *EngagementHandler) refreshEngagement(ctx context.Context, input *RefreshCapabilitiesInput) (*RefreshCapabilityOutput, error) {
	if h.engagement == nil {
		return &RefreshCapabilityOutput{Body: RefreshCapabilityOutcome{Status: "unavailable", ErrorCode: "service_unavailable"}}, nil
	}
	queued, err := h.engagement.RefreshWorkspace(ctx, engagementActor(ctx), input.Body.WorkspaceID, true)
	if err != nil {
		code := "refresh_failed"
		if errors.Is(err, engagement.ErrAccessDenied) {
			code = "access_denied"
		}
		return &RefreshCapabilityOutput{Body: RefreshCapabilityOutcome{Status: "failed", ErrorCode: code}}, nil
	}
	outcome := RefreshCapabilityOutcome{Status: "queued", Queued: queued}
	outcome.JobIDs, err = h.engagement.ActiveRefreshJobIDs(ctx, engagementActor(ctx), input.Body.WorkspaceID)
	if err != nil {
		return nil, engagementHTTPError(err, "failed to inspect collection jobs")
	}
	return &RefreshCapabilityOutput{Body: outcome}, nil
}

func engagementActor(ctx context.Context) engagement.Actor {
	return engagement.Actor{
		UserID: middleware.GetUserID(ctx), SessionID: middleware.GetSessionID(ctx), TokenID: middleware.GetTokenID(ctx),
		CredentialWorkspaceID: middleware.GetWorkspaceID(ctx),
	}
}

func engagementHTTPError(err error, fallback string) error {
	switch {
	case errors.Is(err, engagement.ErrAccessDenied):
		return huma.Error403Forbidden("workspace access denied")
	case errors.Is(err, engagement.ErrNotFound):
		return huma.Error404NotFound("engagement item not found")
	default:
		return huma.Error500InternalServerError(fallback)
	}
}
