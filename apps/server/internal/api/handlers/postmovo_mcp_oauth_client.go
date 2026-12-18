package handlers

import (
	"context"
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/openpost/backend/internal/api/middleware"
)

// PostMovo's consent screen names the MCP client by its published client
// name (for example "Claude Code") instead of the client ID's host.

type GetMCPOAuthClientInput struct {
	ClientID    string `query:"client_id" required:"true" doc:"OAuth client ID from the authorization request"`
	RedirectURI string `query:"redirect_uri" required:"true" doc:"Redirect URI from the authorization request"`
	Scope       string `query:"scope" doc:"Scope from the authorization request"`
}

type GetMCPOAuthClientOutput struct {
	Body struct {
		Name         string `json:"name" doc:"The client's display name"`
		RedirectHost string `json:"redirect_host" doc:"Host the browser returns to after the decision"`
		Local        bool   `json:"local" doc:"True when the client runs on this computer (loopback redirect)"`
	}
}

// RegisterPostMovoClientPreview adds the signed-in client preview the consent
// screen reads before showing the decision.
func (h *MCPOAuthHandler) RegisterPostMovoClientPreview(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "get-mcp-oauth-client",
		Method:      http.MethodGet,
		Path:        "/mcp/oauth/client",
		Summary:     "Describe an MCP OAuth client for consent",
		Description: "Resolves the client of an MCP authorization request the same way authorization does and returns its display name.",
		Tags:        []string{tagAuth},
		Middlewares: huma.Middlewares{middleware.AuthMiddleware(api, h.authenticator)},
		Errors:      []int{400, 401, 403},
	}, func(ctx context.Context, input *GetMCPOAuthClientInput) (*GetMCPOAuthClientOutput, error) {
		if strings.TrimSpace(middleware.GetSessionID(ctx)) == "" {
			return nil, huma.Error403Forbidden("a signed-in browser session is required to review MCP access")
		}
		preview, err := h.service.PreviewClient(ctx, input.ClientID, input.RedirectURI, input.Scope)
		if err != nil {
			return nil, mcpOAuthHumaError(err)
		}
		out := &GetMCPOAuthClientOutput{}
		out.Body.Name, out.Body.RedirectHost, out.Body.Local = preview.Name, preview.RedirectHost, preview.Local
		return out, nil
	})
}
