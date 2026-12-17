package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humaecho"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/testdb"
)

func featureVisibilityRequest(t *testing.T, isAdmin bool, adminOnly []string, token string) (*httptest.ResponseRecorder, FeatureVisibilityResponse) {
	t.Helper()
	db := testdb.New(t)
	_, err := db.NewInsert().Model(&models.User{
		ID:           "user-1",
		Email:        "user@example.com",
		PasswordHash: "hash",
		IsAdmin:      isAdmin,
		CreatedAt:    time.Now().UTC(),
	}).Exec(context.Background())
	require.NoError(t, err)

	e := echo.New()
	api := humaecho.NewV4WithGroup(e, e.Group("/api/v1"), huma.DefaultConfig("Test", "1.0.0"))
	NewFeatureVisibilityHandler(db, browserSessionTestAuthenticator(), adminOnly).RegisterRoutes(api)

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

func TestFeatureVisibilityHidesAdminOnlyFeaturesFromCustomers(t *testing.T) {
	rec, body := featureVisibilityRequest(t, false, []string{"studio", "links"}, "web-token")
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Equal(t, []string{"studio", "links"}, body.AdminOnly)
	require.Equal(t, []string{"studio", "links"}, body.Hidden)
}

func TestFeatureVisibilityShowsEverythingToTheInstanceAdmin(t *testing.T) {
	rec, body := featureVisibilityRequest(t, true, []string{"studio", "links"}, "web-token")
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Equal(t, []string{"studio", "links"}, body.AdminOnly)
	require.Empty(t, body.Hidden)
}

func TestFeatureVisibilityWithoutAdminOnlyFeaturesHidesNothing(t *testing.T) {
	rec, body := featureVisibilityRequest(t, false, nil, "web-token")
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var raw map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &raw))
	require.JSONEq(t, `[]`, string(raw["admin_only"]))
	require.JSONEq(t, `[]`, string(raw["hidden"]))
	require.Empty(t, body.Hidden)
}

func TestFeatureVisibilityRequiresAuthentication(t *testing.T) {
	rec, _ := featureVisibilityRequest(t, false, []string{"studio"}, "")
	require.Equal(t, http.StatusUnauthorized, rec.Code)
}
