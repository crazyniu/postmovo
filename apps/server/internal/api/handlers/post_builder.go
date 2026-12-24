package handlers

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/openpost/backend/internal/ai"
	"github.com/openpost/backend/internal/api/middleware"
	"github.com/openpost/backend/internal/services/postgeneration"
	"github.com/openpost/backend/internal/services/ratelimit"
	"github.com/openpost/backend/internal/services/workspaceaccess"
	"github.com/uptrace/bun"
)

const postBuilderRequestsPerMinute = 15

type PostBuilderHandler struct {
	db      *bun.DB
	auth    middleware.Authenticator
	builder postgeneration.Builder
	limiter *ratelimit.Limiter
}

type ShortenPostInput struct {
	Body struct {
		WorkspaceID   string `json:"workspace_id" required:"true" doc:"Workspace ID"`
		Text          string `json:"text" required:"true" minLength:"1" maxLength:"12000" doc:"Post text to shorten"`
		Platform      string `json:"platform" required:"true" minLength:"1" maxLength:"64" doc:"Destination platform that counts the text"`
		MaxCharacters int    `json:"max_characters" required:"true" minimum:"1" maximum:"100000" doc:"Character limit the text must fit"`
	}
}

type ShortenPostOutput struct {
	Body postgeneration.ShortenResult
}

func NewPostBuilderHandler(db *bun.DB, auth middleware.Authenticator, builder postgeneration.Builder) *PostBuilderHandler {
	return &PostBuilderHandler{db: db, auth: auth, builder: builder, limiter: ratelimit.New()}
}

func (h *PostBuilderHandler) RegisterRoutes(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "shorten-post",
		Method:      http.MethodPost,
		Path:        "/post-builder/shorten",
		Summary:     "Shorten post text to fit a character limit",
		Description: "Returns lightly edited copy that fits the limit, or truncated copy when meaning cannot be kept. It does not save anything.",
		Tags:        []string{tagPublications},
		Middlewares: huma.Middlewares{middleware.AuthMiddleware(api, h.auth)},
		Errors:      []int{400, 403, 429, 502, 503},
	}, h.shorten)
	h.registerAppWriting(api)
}

func (h *PostBuilderHandler) shorten(ctx context.Context, input *ShortenPostInput) (*ShortenPostOutput, error) {
	if h.db == nil {
		return nil, huma.Error503ServiceUnavailable("post builder is unavailable")
	}
	workspaceID := strings.TrimSpace(input.Body.WorkspaceID)
	userID := middleware.GetUserID(ctx)
	if err := requireWorkspaceLevel(ctx, h.db, workspaceID, userID, workspaceaccess.LevelEdit); err != nil {
		return nil, err
	}
	if h.builder == nil {
		return nil, huma.Error503ServiceUnavailable("AI post building is not configured")
	}
	if !h.limiter.Allow("post-builder:"+userID, postBuilderRequestsPerMinute, time.Minute) {
		return nil, huma.Error429TooManyRequests("AI post building limit reached; try again in one minute")
	}
	result, err := h.builder.Shorten(ctx, postgeneration.ShortenInput{
		Text:          input.Body.Text,
		Platform:      input.Body.Platform,
		MaxCharacters: input.Body.MaxCharacters,
	})
	if err != nil {
		log.Printf("AI post shortening failed for workspace %s (%T)", workspaceID, err)
		return nil, postBuilderError(err)
	}
	return &ShortenPostOutput{Body: result}, nil
}

func postBuilderError(err error) error {
	if errors.Is(err, postgeneration.ErrInvalidInput) {
		return huma.Error400BadRequest("This text could not be shortened. Check that it is not empty and try again.")
	}
	var providerErr *ai.ProviderError
	if errors.As(err, &providerErr) && providerErr.StatusCode == http.StatusTooManyRequests {
		return huma.Error429TooManyRequests("AI post building is rate limited; try again later")
	}
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		return huma.Error503ServiceUnavailable("AI post building timed out")
	}
	return huma.Error502BadGateway("AI post building failed")
}
