package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humaecho"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/require"
)

func featureVisibilityRequest(t *testing.T, adminOnly []string, token string) (*httptest.ResponseRecorder, FeatureVisibilityResponse) {
	t.Helper()
	e := echo.New()
	api := humaecho.NewV4WithGroup(e, e.Group("/api/v1"), huma.DefaultConfig("Test", "1.0.0"))
	NewFeatureVisibilityHandler(browserSessionTestAuthenticator(), adminOnly, "https://mcp.example.test").RegisterRoutes(api)

	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/v1/feature-visibility", nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	var body FeatureVisibilityResponse
	if rec.Code == http.StatusOK {
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	}
	return rec, body
}

func TestFeatureVisibilityHidesAdminOnlyFeaturesFromEveryone(t *testing.T) {
	rec, body := featureVisibilityRequest(t, []string{"media_library", "links"}, "web-token")
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Equal(t, []string{"media_library", "links"}, body.AdminOnly)
	require.Equal(t, []string{"media_library", "links"}, body.Hidden)
}

func TestFeatureVisibilityWithoutAdminOnlyFeaturesHidesNothing(t *testing.T) {
	rec, body := featureVisibilityRequest(t, nil, "web-token")
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var raw map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &raw))
	require.JSONEq(t, `[]`, string(raw["admin_only"]))
	require.JSONEq(t, `[]`, string(raw["hidden"]))
	require.Empty(t, body.Hidden)
}

func TestFeatureVisibilityRequiresAuthentication(t *testing.T) {
	rec, _ := featureVisibilityRequest(t, []string{"media_library"}, "")
	require.Equal(t, http.StatusUnauthorized, rec.Code)
}
