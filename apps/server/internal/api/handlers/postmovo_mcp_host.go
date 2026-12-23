package handlers

import (
	"context"
	"net/http"
	"net/url"
	"strings"

	"github.com/labstack/echo/v4"
)

// PostMovo's MCP endpoint can have a host of its own (POSTMOVO_MCP_URL), for
// example https://mcp.postmovo.com. It is the app's /mcp under a second name:
// sign-in, consent and tokens stay with the app, and a token made for one
// address is good for the other.

const (
	mcpRoute                  = "/mcp"
	mcpCodeRoute              = "/mcp/code"
	mcpDocsURL                = "https://postmovo.com/docs/mcp/"
	mcpResourceMetadataRoute  = "/.well-known/oauth-protected-resource"
	mcpAuthorizationMetaRoute = "/.well-known/oauth-authorization-server"
)

// mcpHostEndpoints are the paths of the MCP host that answer as the endpoint,
// each with the app's route behind it. People paste the bare host; /mcp is what
// clients add out of habit.
var mcpHostEndpoints = []struct{ path, route string }{
	{"", mcpRoute},
	{mcpRoute, mcpRoute},
	{"/code", mcpCodeRoute},
	{mcpCodeRoute, mcpCodeRoute},
}

// mcpHostDocuments are the app's public documents the MCP host serves as well.
var mcpHostDocuments = map[string]bool{
	mcpAuthorizationMetaRoute:           true,
	"/.well-known/mcp/server-card.json": true,
	"/mcp/server-card":                  true,
	"/robots.txt":                       true,
}

type mcpHostPathKey struct{}

// MCPHost routes the MCP endpoint's own host onto the app's routes and keeps
// the rest of the app off it. It must run before routing (Echo's Pre).
func MCPHost(mcpURL string) echo.MiddlewareFunc {
	host := ""
	if parsed, err := url.Parse(mcpURL); err == nil {
		host = strings.ToLower(parsed.Host)
	}
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			request := c.Request()
			if host == "" || strings.ToLower(request.Host) != host {
				return next(c)
			}
			path := strings.TrimRight(request.URL.Path, "/")
			if mcpHostDocuments[path] {
				return next(c)
			}
			prefix := ""
			if strings.HasPrefix(path, mcpResourceMetadataRoute) {
				prefix, path = mcpResourceMetadataRoute, strings.TrimPrefix(path, mcpResourceMetadataRoute)
			}
			for _, endpoint := range mcpHostEndpoints {
				if path != endpoint.path {
					continue
				}
				if prefix == "" && opensInBrowser(request) {
					return c.Redirect(http.StatusFound, mcpDocsURL)
				}
				request = request.WithContext(context.WithValue(request.Context(), mcpHostPathKey{}, endpoint.path))
				request.URL.Path, request.URL.RawPath = prefix+endpoint.route, ""
				c.SetRequest(request)
				return next(c)
			}
			if opensInBrowser(request) {
				return c.Redirect(http.StatusFound, mcpDocsURL)
			}
			return echo.ErrNotFound
		}
	}
}

// opensInBrowser tells a person who follows the address from a client.
func opensInBrowser(request *http.Request) bool {
	return request.Method == http.MethodGet && strings.Contains(request.Header.Get(echo.HeaderAccept), echo.MIMETextHTML)
}

// mcpResources lists the addresses of the endpoint a client may name as its
// OAuth resource. The app's own comes first: it is the default.
func mcpResources(appURL, mcpURL string) []string {
	resources := []string{appURL + mcpRoute}
	if mcpURL != "" {
		for _, endpoint := range mcpHostEndpoints {
			resources = append(resources, mcpURL+endpoint.path)
		}
	}
	return resources
}

// preferredMCPURL is the address PostMovo shows and publishes.
func preferredMCPURL(appURL, mcpURL string) string {
	if mcpURL != "" {
		return mcpURL
	}
	return appURL + mcpRoute
}

// SetMCPURL sets the origin where the endpoint has a host of its own.
func (h *MCPHandler) SetMCPURL(mcpURL string) { h.mcpURL = mcpURL }

// SetMCPURL sets the origin where the endpoint has a host of its own.
func (h *MCPOAuthHandler) SetMCPURL(mcpURL string) { h.mcpURL = mcpURL }

// mcpAddress returns the endpoint's address as the client used it, and the
// address of the metadata that describes it. Clients compare the two.
func (h *MCPHandler) mcpAddress(r *http.Request) (resource, metadata string) {
	if path, ok := r.Context().Value(mcpHostPathKey{}).(string); ok {
		return h.mcpURL + path, h.mcpURL + mcpResourceMetadataRoute + path
	}
	appURL := h.externalBaseURL(r)
	return appURL + mcpRoute, appURL + mcpResourceMetadataRoute
}
