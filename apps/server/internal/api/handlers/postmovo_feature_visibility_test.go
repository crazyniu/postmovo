package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humaecho"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/require"
)

func featureVisibilityRequest(t *testing.T, unavailable []string, token string) *httptest.ResponseRecorder {
	t.Helper()
	e := echo.New()
	api := humaecho.NewV4WithGroup(e, e.Group("/api/v1"), huma.DefaultConfig("Test", "1.0.0"))
	NewFeatureVisibilityHandler(browserSessionTestAuthenticator(), unavailable, "https://mcp.example.test", "https://api.example.test").RegisterRoutes(api)

	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/v1/feature-visibility", nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	return rec
}

func TestFeatureVisibilityNamesWhatTheInstanceCannotServe(t *testing.T) {
	rec := featureVisibilityRequest(t, []string{"links"}, "web-token")
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Contains(t, rec.Body.String(), `"hidden":["links"]`)
	require.Contains(t, rec.Body.String(), `"mcp_url":"https://mcp.example.test"`)
	require.Contains(t, rec.Body.String(), `"api_url":"https://api.example.test/v1"`)

	rec = featureVisibilityRequest(t, nil, "web-token")
	require.Contains(t, rec.Body.String(), `"hidden":[]`)
}

func TestFeatureVisibilityRequiresAuthentication(t *testing.T) {
	require.Equal(t, http.StatusUnauthorized, featureVisibilityRequest(t, nil, "").Code)
}
