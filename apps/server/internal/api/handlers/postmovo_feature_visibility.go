package handlers

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/openpost/backend/internal/api/middleware"
)

// FeatureVisibilityHandler tells clients what this instance cannot serve, so
// they leave it out, and where its MCP endpoint is.
type FeatureVisibilityHandler struct {
	auth        middleware.Authenticator
	unavailable []string
	mcpURL      string
}

func NewFeatureVisibilityHandler(auth middleware.Authenticator, unavailable []string, mcpURL string) *FeatureVisibilityHandler {
	return &FeatureVisibilityHandler{auth: auth, unavailable: append([]string{}, unavailable...), mcpURL: mcpURL}
}

type FeatureVisibilityResponse struct {
	Hidden []string `json:"hidden" enum:"links,link_domains,stock_media" doc:"Features this instance is not set up to serve"`
	MCPURL string   `json:"mcp_url,omitempty" doc:"Address of the MCP endpoint when it has a host of its own. Otherwise it is /mcp on the app's address"`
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
		Description: "Lists the features this instance is not set up to serve.",
		Tags:        []string{tagAccounts},
		Middlewares: huma.Middlewares{middleware.AuthMiddleware(api, h.auth)},
		Errors:      []int{401},
	}, func(_ context.Context, _ *struct{}) (*FeatureVisibilityOutput, error) {
		return &FeatureVisibilityOutput{Body: FeatureVisibilityResponse{Hidden: h.unavailable, MCPURL: h.mcpURL}}, nil
	})
}
