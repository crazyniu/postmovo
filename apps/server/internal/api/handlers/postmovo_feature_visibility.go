package handlers

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/openpost/backend/internal/api/middleware"
)

// FeatureVisibilityHandler tells clients what this instance cannot serve, so
// they leave it out, and where its MCP endpoint and its API are.
type FeatureVisibilityHandler struct {
	auth        middleware.Authenticator
	unavailable []string
	mcpURL      string
	apiURL      string
}

func NewFeatureVisibilityHandler(auth middleware.Authenticator, unavailable []string, mcpURL, apiURL string) *FeatureVisibilityHandler {
	return &FeatureVisibilityHandler{auth: auth, unavailable: append([]string{}, unavailable...), mcpURL: mcpURL, apiURL: apiURL}
}

type FeatureVisibilityResponse struct {
	Hidden []string `json:"hidden" enum:"links,link_domains,stock_media" doc:"Features this instance is not set up to serve"`
	MCPURL string   `json:"mcp_url,omitempty" doc:"Address of the MCP endpoint when it has a host of its own. Otherwise it is /mcp on the app's address"`
	APIURL string   `json:"api_url,omitempty" doc:"Base address of the API when it has a host of its own. Otherwise it is /api/v1 on the app's address"`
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
		body := FeatureVisibilityResponse{Hidden: h.unavailable, MCPURL: h.mcpURL}
		if h.apiURL != "" {
			body.APIURL = preferredAPIURL("", h.apiURL)
		}
		return &FeatureVisibilityOutput{Body: body}, nil
	})
}
