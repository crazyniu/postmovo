package handlers

import (
	"context"
	"errors"
	"log"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
	"github.com/openpost/backend/internal/ai"
	"github.com/openpost/backend/internal/api/middleware"
	"github.com/openpost/backend/internal/services/aiusage"
	"github.com/openpost/backend/internal/services/postgeneration"
	"github.com/openpost/backend/internal/services/workspaceaccess"
)

const (
	appWritingProject = "app-writing"
	// An organization shares these; every request to the model counts, repairs too.
	appWritingCallsPerDay = 200
)

var appWritingLanguage = regexp.MustCompile(`^[A-Za-z]{2,3}(-[A-Za-z0-9]{2,8}){0,3}$`)

type appWritingTarget struct {
	ID            string `json:"id" minLength:"1" maxLength:"64"`
	Platform      string `json:"platform,omitempty" maxLength:"64"`
	MaxCharacters int    `json:"max_characters,omitempty" minimum:"0" maximum:"100000"`
}

type appWritingInput struct {
	Body struct {
		WorkspaceID string             `json:"workspace_id"`
		Task        string             `json:"task" enum:"shorter,warmer,hook,spelling,fit,translate"`
		Text        string             `json:"text" minLength:"1" maxLength:"12000"`
		Language    string             `json:"language,omitempty" maxLength:"35" doc:"Language tag to translate into"`
		Targets     []appWritingTarget `json:"targets" minItems:"1" maxItems:"20"`
		Earlier     []string           `json:"earlier,omitempty" maxItems:"3" doc:"Suggestions the person has turned down"`
	}
}

type appWritingOutput struct {
	Body struct {
		Suggestions []postgeneration.WritingSuggestion `json:"suggestions"`
	}
}

// Whether the key is shown at all comes from GET /publication-builds/config,
// which depends on the same model.
func (h *PostBuilderHandler) registerAppWriting(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID:  "suggest-app-writing",
		Method:       http.MethodPost,
		Path:         "/post-builder/app-writing",
		Summary:      "Suggest another wording in the phone app",
		Tags:         []string{tagPublications},
		Hidden:       true,
		MaxBodyBytes: 128 * 1024,
		Middlewares:  huma.Middlewares{middleware.AuthMiddleware(api, h.auth)},
		Errors:       []int{400, 403, 429, 502, 503},
	}, h.suggestAppWriting)
}

func (h *PostBuilderHandler) suggestAppWriting(ctx context.Context, input *appWritingInput) (*appWritingOutput, error) {
	if h.db == nil || h.builder == nil {
		return nil, huma.Error503ServiceUnavailable("AI writing help is not configured")
	}
	body, userID := input.Body, middleware.GetUserID(ctx)
	workspaceID := strings.TrimSpace(body.WorkspaceID)
	if err := requireWorkspaceLevel(ctx, h.db, workspaceID, userID, workspaceaccess.LevelEdit); err != nil {
		return nil, err
	}
	if body.Language != "" && !appWritingLanguage.MatchString(body.Language) {
		return nil, huma.Error400BadRequest("language must be a language tag")
	}
	if !h.limiter.Allow("post-builder:"+userID, postBuilderRequestsPerMinute, time.Minute) {
		return nil, huma.Error429TooManyRequests("AI writing help limit reached; try again in one minute")
	}
	usage := aiusage.NewService(h.db)
	used, err := usage.CountForOrganization(ctx, workspaceID, appWritingProject, time.Now().Add(-24*time.Hour))
	if err != nil {
		return nil, huma.Error503ServiceUnavailable("AI writing help is unavailable")
	}
	if used >= appWritingCallsPerDay {
		return nil, huma.Error429TooManyRequests("AI writing help limit reached for today")
	}

	request := postgeneration.WritingInput{
		Task: postgeneration.WritingTask(body.Task), Text: body.Text, Language: body.Language,
	}
	for _, target := range body.Targets {
		request.Targets = append(request.Targets, postgeneration.WritingTarget(target))
	}
	for _, earlier := range body.Earlier {
		if len(earlier) <= len(body.Text)*4+2000 {
			request.Earlier = append(request.Earlier, earlier)
		}
	}
	identity := aiusage.EditorIdentity{
		WorkspaceID: workspaceID, UserID: userID, ProjectID: appWritingProject,
		RunID: uuid.NewString(), Operation: "writing_" + body.Task,
	}
	suggestions, err := h.builder.Write(ctx, request, func(ctx context.Context, generator ai.Generator, request ai.GenerateRequest) (ai.GenerateResult, error) {
		identity.Step++
		return usage.Generate(ctx, identity, generator, request)
	})
	if err != nil {
		if errors.Is(err, postgeneration.ErrInvalidResponse) {
			if markErr := usage.Invalid(ctx, identity.RunID, identity.Step); markErr != nil {
				log.Printf("AI writing help: marking the call failed (%T)", markErr)
			}
		}
		log.Printf("AI writing help failed for workspace %s (%T)", workspaceID, err)
		return nil, postBuilderError(err)
	}
	out := &appWritingOutput{}
	out.Body.Suggestions = suggestions
	return out, nil
}
