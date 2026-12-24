package handlers

import (
	"net/http"
	"net/url"
	"strings"

	"github.com/labstack/echo/v4"
)

// PostMovo's HTTP API can have a host of its own (POSTMOVO_API_URL), for
// example https://api.postmovo.com. It is the app's /api under a second name:
// https://api.postmovo.com/v1/workspaces is the app's /api/v1/workspaces.

const (
	apiRoute       = "/api/v1"
	apiHostRoute   = "/v1"
	apiDocsURL     = "https://postmovo.com/docs/automate/api"
	apiHostRobots  = "User-agent: *\nDisallow: /\n"
	apiHostUnknown = "Nothing is at this address. API paths start with " + apiHostRoute + "/."
)

// apiHostPrefixes are the app's paths the API host serves unchanged. Answers
// name them relative to the host that was asked: the next step of an upload,
// the schema of an object, a file of the media library.
var apiHostPrefixes = []string{apiRoute + "/", "/media/"}

// apiHostDocuments are the app's public documents the API host serves as well.
var apiHostDocuments = map[string]bool{
	"/openapi.json":            true,
	"/.well-known/api-catalog": true,
}

// APIHost routes the API's own host onto the app's routes and keeps the rest
// of the app off it. It must run before routing (Echo's Pre).
func APIHost(apiURL string) echo.MiddlewareFunc {
	host := ""
	if parsed, err := url.Parse(apiURL); err == nil {
		host = strings.ToLower(parsed.Host)
	}
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			request := c.Request()
			if host == "" || strings.ToLower(request.Host) != host {
				return next(c)
			}
			path := request.URL.Path
			if strings.HasPrefix(path, apiHostRoute+"/") {
				request.URL.Path = "/api" + path
				if request.URL.RawPath != "" {
					request.URL.RawPath = "/api" + request.URL.RawPath
				}
				return next(c)
			}
			for _, prefix := range apiHostPrefixes {
				if strings.HasPrefix(path, prefix) {
					return next(c)
				}
			}
			switch {
			case apiHostDocuments[path]:
				return next(c)
			case path == "/robots.txt":
				return c.String(http.StatusOK, apiHostRobots)
			case opensInBrowser(request):
				return c.Redirect(http.StatusFound, apiDocsURL)
			}
			return writeProblem(c, http.StatusNotFound, "", apiHostUnknown)
		}
	}
}

// preferredAPIURL is the address of the API PostMovo shows and publishes.
func preferredAPIURL(appURL, apiURL string) string {
	if apiURL != "" {
		return apiURL + apiHostRoute
	}
	return appURL + apiRoute
}
