package handlers

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/openpost/backend/internal/api/middleware"
	account_saver "github.com/openpost/backend/internal/services/account_saver"
	"github.com/openpost/backend/internal/services/botingress"
	"github.com/openpost/backend/internal/services/entitlements"
	"github.com/openpost/backend/internal/services/providerreadiness"
	telegramservice "github.com/openpost/backend/internal/services/telegram"
	"github.com/openpost/backend/internal/services/workspaceaccess"
	"github.com/uptrace/bun"
)

type TelegramConnectionHandler struct {
	db          *bun.DB
	auth        middleware.Authenticator
	ingress     *botingress.Service
	telegram    *telegramservice.Service
	entitlement entitlements.Service
}

type IssueTelegramConnectionCodeInput struct {
	Body struct {
		WorkspaceID    string `json:"workspace_id" minLength:"1" maxLength:"200" doc:"Workspace receiving the Telegram destination"`
		ExpectedChatID string `json:"expected_chat_id,omitempty" maxLength:"64" doc:"Numeric Telegram chat ID. When set, only that chat can redeem the command"`
	}
}

type IssueTelegramConnectionCodeResponse struct {
	ID          string    `json:"id" doc:"Identifies the command when asking what became of it"`
	Code        string    `json:"code" doc:"One-time command to post in the destination chat. Returned only by this issuance response."`
	BotUsername string    `json:"bot_username" doc:"Instance-owned Telegram bot username"`
	ExpiresAt   time.Time `json:"expires_at" doc:"When the one-time command expires"`
}

type IssueTelegramConnectionCodeOutput struct {
	Body IssueTelegramConnectionCodeResponse
}

func NewTelegramConnectionHandler(db *bun.DB, auth middleware.Authenticator, ingress *botingress.Service, telegram *telegramservice.Service, entitlement entitlements.Service) *TelegramConnectionHandler {
	return &TelegramConnectionHandler{db: db, auth: auth, ingress: ingress, telegram: telegram, entitlement: entitlement}
}

func (handler *TelegramConnectionHandler) RegisterRoutes(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "issue-telegram-connection-code",
		Method:      http.MethodPost,
		Path:        "/accounts/telegram/connection-code",
		Summary:     "Issue a one-time Telegram connection command",
		Description: "Returns the signed command exactly once. It expires after 15 minutes and is never placed in a URL, job, log, or later response.",
		Tags:        []string{tagAccounts},
		Middlewares: huma.Middlewares{middleware.AuthMiddleware(api, handler.auth)},
		Errors:      []int{400, 403, 503},
	}, handler.issueCode)

	huma.Register(api, huma.Operation{
		OperationID: "get-telegram-connection-progress",
		Method:      http.MethodGet,
		Path:        "/accounts/telegram/connection-code/{id}",
		Summary:     "Get what became of a Telegram connection command",
		Tags:        []string{tagAccounts},
		Middlewares: huma.Middlewares{middleware.AuthMiddleware(api, handler.auth)},
		Errors:      []int{403, 404, 503},
	}, handler.progress)
}

type TelegramConnectionProgressInput struct {
	ID string `path:"id" maxLength:"64" doc:"ID returned with the command"`
}

type TelegramConnectionProgressOutput struct {
	Body struct {
		State  string `json:"state" enum:"waiting,connected,failed" doc:"Whether the command was posted and the chat connected"`
		Reason string `json:"reason,omitempty" enum:"bot_not_admin,bot_cannot_post,connected_elsewhere,other" doc:"Why the chat was not connected"`
	}
}

func (handler *TelegramConnectionHandler) progress(ctx context.Context, input *TelegramConnectionProgressInput) (*TelegramConnectionProgressOutput, error) {
	if handler == nil || handler.ingress == nil {
		return nil, huma.Error503ServiceUnavailable("telegram connections are unavailable")
	}
	progress, err := handler.ingress.Progress(ctx, input.ID, middleware.GetUserID(ctx))
	if errors.Is(err, botingress.ErrInvalidNonce) {
		return nil, huma.Error404NotFound("telegram connection command not found")
	}
	if err != nil {
		return nil, huma.Error503ServiceUnavailable("telegram connections are unavailable")
	}
	// The issuer may have lost the right to connect channels since.
	if err := requireWorkspaceLevel(ctx, handler.db, progress.WorkspaceID, middleware.GetUserID(ctx), workspaceaccess.LevelConnect); err != nil {
		return nil, err
	}
	output := &TelegramConnectionProgressOutput{}
	output.Body.State = "waiting"
	switch {
	case progress.Done:
		output.Body.State = "connected"
	case progress.ErrorCode != "":
		output.Body.State = "failed"
		output.Body.Reason = connectionFailureReason(telegramservice.ErrorCode(progress.ErrorCode))
	}
	return output, nil
}

func connectionFailureReason(code telegramservice.ErrorCode) string {
	switch code {
	case telegramservice.CodeBotNotMember:
		return "bot_not_admin"
	case telegramservice.CodeInsufficientPermissions:
		return "bot_cannot_post"
	case telegramservice.CodeChatAlreadyConnected:
		return "connected_elsewhere"
	default:
		return "other"
	}
}

func canonicalChatID(value string) bool {
	chatID, err := strconv.ParseInt(value, 10, 64)
	return err == nil && chatID != 0 && strconv.FormatInt(chatID, 10) == value
}

func (handler *TelegramConnectionHandler) issueCode(ctx context.Context, input *IssueTelegramConnectionCodeInput) (*IssueTelegramConnectionCodeOutput, error) {
	if handler == nil || handler.db == nil || handler.ingress == nil || handler.telegram == nil || !handler.telegram.Available() ||
		!handler.telegram.OperationReady(ctx, providerreadiness.OperationConnect) {
		return nil, huma.Error503ServiceUnavailable("telegram connections are unavailable")
	}
	workspaceID := strings.TrimSpace(input.Body.WorkspaceID)
	if err := requireWorkspaceLevel(ctx, handler.db, workspaceID, middleware.GetUserID(ctx), workspaceaccess.LevelConnect); err != nil {
		return nil, err
	}
	if err := account_saver.NewAccountSaver(handler.db, nil, handler.entitlement).
		CheckSocialAccountQuota(ctx, middleware.GetUserID(ctx), workspaceID); err != nil {
		return nil, huma.Error403Forbidden("social account limit exceeded")
	}
	expectedChatID := strings.TrimSpace(input.Body.ExpectedChatID)
	if expectedChatID != "" && !canonicalChatID(expectedChatID) {
		return nil, huma.Error400BadRequest("expected_chat_id must be a canonical non-zero numeric Telegram chat ID")
	}
	issued, err := handler.ingress.IssueNonce(ctx, botingress.IssueNonceInput{
		Provider: "telegram", WorkspaceID: workspaceID,
		CreatedByUserID: middleware.GetUserID(ctx), ExpectedSubjectReference: expectedChatID,
	})
	if err != nil {
		return nil, huma.Error503ServiceUnavailable("telegram connection code is unavailable")
	}
	// This authenticated response is the only plaintext delivery boundary for
	// the credential. Persistence stores only its digest.
	return &IssueTelegramConnectionCodeOutput{Body: IssueTelegramConnectionCodeResponse{
		ID: issued.ID, Code: "/connect " + issued.Credential,
		BotUsername: handler.telegram.BotUsername(), ExpiresAt: issued.ExpiresAt,
	}}, nil
}
