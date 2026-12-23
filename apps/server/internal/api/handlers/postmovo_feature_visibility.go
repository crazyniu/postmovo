package handlers

import (
	"context"
	"net/http"
	"slices"

	"github.com/danielgtaylor/huma/v2"

	"github.com/openpost/backend/internal/api/middleware"
)

// FeatureVisibilityHandler tells clients which PostMovo feature areas the app
// offers. Features in the admin-only list are hidden from everyone, the
// instance admin included: operators use the separate admin console, and in the
// app they see what a customer sees.
type FeatureVisibilityHandler struct {
	auth              middleware.Authenticator
	adminOnlyFeatures []string
	mcpURL            string
}

func NewFeatureVisibilityHandler(auth middleware.Authenticator, adminOnlyFeatures []string, mcpURL string) *FeatureVisibilityHandler {
	return &FeatureVisibilityHandler{auth: auth, adminOnlyFeatures: slices.Clone(adminOnlyFeatures), mcpURL: mcpURL}
}

type FeatureVisibilityResponse struct {
	AdminOnly []string `json:"admin_only" doc:"Feature areas whose API only the instance admin can use"`
	Hidden    []string `json:"hidden" doc:"Feature areas the app hides"`
	MCPURL    string   `json:"mcp_url,omitempty" doc:"Address of the MCP endpoint when it has a host of its own. Otherwise it is /mcp on the app's address"`
}

type FeatureVisibilityOutput struct {
	Body FeatureVisibilityResponse
}

func (h *FeatureVisibilityHandler) RegisterRoutes(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "get-feature-visibility",
		Method:      http.MethodGet,
		Path:        "/feature-visibility",
		Summary:     "Get feature visibility",
		Description: "Lists the feature areas the app hides. Only the instance admin can use their API.",
		Tags:        []string{tagAccounts},
		Middlewares: huma.Middlewares{middleware.AuthMiddleware(api, h.auth)},
		Errors:      []int{401},
	}, h.get)
}

func (h *FeatureVisibilityHandler) get(ctx context.Context, _ *struct{}) (*FeatureVisibilityOutput, error) {
	if middleware.GetUserID(ctx) == "" {
		return nil, huma.Error401Unauthorized("unauthorized")
	}
	hidden := append([]string{}, h.adminOnlyFeatures...)
	return &FeatureVisibilityOutput{Body: FeatureVisibilityResponse{
		AdminOnly: hidden,
		Hidden:    slices.Clone(hidden),
		MCPURL:    h.mcpURL,
	}}, nil
}
