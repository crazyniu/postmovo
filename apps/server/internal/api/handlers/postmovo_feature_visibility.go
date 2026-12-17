package handlers

import (
	"context"
	"net/http"
	"slices"

	"github.com/danielgtaylor/huma/v2"
	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/api/middleware"
	"github.com/openpost/backend/internal/models"
)

// FeatureVisibilityHandler tells clients which PostMovo feature areas the
// current user may see. Features in the admin-only list are hidden from
// everyone except the instance admin.
type FeatureVisibilityHandler struct {
	db                *bun.DB
	auth              middleware.Authenticator
	adminOnlyFeatures []string
}

func NewFeatureVisibilityHandler(db *bun.DB, auth middleware.Authenticator, adminOnlyFeatures []string) *FeatureVisibilityHandler {
	return &FeatureVisibilityHandler{db: db, auth: auth, adminOnlyFeatures: slices.Clone(adminOnlyFeatures)}
}

type FeatureVisibilityResponse struct {
	AdminOnly []string `json:"admin_only" doc:"Feature areas limited to the instance admin"`
	Hidden    []string `json:"hidden" doc:"Feature areas hidden from the current user"`
}

type FeatureVisibilityOutput struct {
	Body FeatureVisibilityResponse
}

func (h *FeatureVisibilityHandler) RegisterRoutes(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "get-feature-visibility",
		Method:      http.MethodGet,
		Path:        "/feature-visibility",
		Summary:     "Get feature visibility for the current user",
		Description: "Lists the feature areas limited to the instance admin and the ones hidden from the current user.",
		Tags:        []string{tagAccounts},
		Middlewares: huma.Middlewares{middleware.AuthMiddleware(api, h.auth)},
		Errors:      []int{401},
	}, h.get)
}

func (h *FeatureVisibilityHandler) get(ctx context.Context, _ *struct{}) (*FeatureVisibilityOutput, error) {
	userID := middleware.GetUserID(ctx)
	if userID == "" {
		return nil, huma.Error401Unauthorized("unauthorized")
	}
	out := &FeatureVisibilityOutput{Body: FeatureVisibilityResponse{
		AdminOnly: slices.Clone(h.adminOnlyFeatures),
		Hidden:    []string{},
	}}
	if out.Body.AdminOnly == nil {
		out.Body.AdminOnly = []string{}
	}
	if len(h.adminOnlyFeatures) == 0 {
		return out, nil
	}
	var isAdmin bool
	if err := h.db.NewSelect().
		Model((*models.User)(nil)).
		Column("is_admin").
		Where("id = ?", userID).
		Scan(ctx, &isAdmin); err != nil {
		return nil, huma.Error500InternalServerError("failed to load user")
	}
	if !isAdmin {
		out.Body.Hidden = slices.Clone(h.adminOnlyFeatures)
	}
	return out, nil
}
