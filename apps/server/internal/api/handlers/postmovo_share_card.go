package handlers

import (
	"context"
	"encoding/base64"
	"errors"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/openpost/backend/internal/api/middleware"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/publicationcards"
	"github.com/openpost/backend/internal/services/workspaceaccess"
	"github.com/openpost/backend/internal/textcards"
)

// PostMovo: Insights shares its summary as an image carrying one
// channel's name and photo. It uses the publishing text-card renderer, but
// for any network: the image is attached to a new post, not converted for
// one destination, so upstream's per-format support check does not apply.

type ShareCardInput struct {
	Body struct {
		SocialAccountID string `json:"social_account_id" doc:"Channel whose name and photo appear on the image"`
		Text            string `json:"text" minLength:"1" maxLength:"2200" doc:"Summary text"`
		Format          string `json:"format,omitempty" enum:"square,portrait,story" default:"portrait" doc:"1080 pixels wide; 1080, 1350 or 1920 high"`
	}
}

type ShareCardOutput struct {
	CacheControl string `header:"Cache-Control"`
	Body         TextCardPreviewImage
}

// RegisterShareCardRoutes adds rendering the Insights share image.
func (h *PublicationHandler) RegisterShareCardRoutes(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID:  "render-insights-share-card",
		Method:       http.MethodPost,
		Path:         "/insights/share-card",
		Summary:      "Render an Analytics summary as an image",
		Description:  "Draws the summary text as a JPEG with the channel's name and photo, for downloading or attaching to a new post. Nothing is saved.",
		Tags:         []string{tagPublications},
		MaxBodyBytes: 32 * 1024,
		Middlewares:  huma.Middlewares{middleware.AuthMiddleware(api, h.auth)},
		Errors:       []int{400, 403, 404, 429, 503},
	}, func(ctx context.Context, input *ShareCardInput) (*ShareCardOutput, error) {
		return h.shareCardForUser(ctx, middleware.GetUserID(ctx), input)
	})
}

func (h *PublicationHandler) shareCardForUser(ctx context.Context, userID string, input *ShareCardInput) (*ShareCardOutput, error) {
	var account models.SocialAccount
	if err := h.db.NewSelect().Model(&account).Where("id = ?", input.Body.SocialAccountID).Scan(ctx); err != nil {
		return nil, huma.Error404NotFound("Account not found")
	}
	if err := requireWorkspaceLevel(ctx, h.db, account.WorkspaceID, userID, workspaceaccess.LevelRead); err != nil {
		return nil, err
	}
	if h.textCards == nil {
		return nil, huma.Error503ServiceUnavailable("Image rendering is unavailable")
	}
	if !textCardPreviewLimiter.Allow("text-card-preview:"+userID, 600, time.Minute) {
		return nil, huma.Error429TooManyRequests("Too many images; try again shortly")
	}
	style, err := textcards.Parse(nil)
	if err != nil {
		return nil, err
	}
	images, err := h.textCards.Preview(ctx, account, input.Body.Text, "summary."+input.Body.Format, style, 0)
	if errors.Is(err, publicationcards.ErrRenderBusy) {
		return nil, huma.Error429TooManyRequests("Image rendering is busy; try again shortly")
	}
	if err != nil {
		return nil, huma.Error400BadRequest(err.Error())
	}
	if len(images) == 0 {
		return nil, huma.Error400BadRequest("The summary produced no image")
	}
	first := images[0]
	return &ShareCardOutput{
		CacheControl: "private, no-store",
		Body: TextCardPreviewImage{
			DataURL: "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(first.JPEG),
			Width:   first.Width,
			Height:  first.Height,
		},
	}, nil
}
