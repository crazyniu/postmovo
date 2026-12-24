package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humaecho"
	"github.com/labstack/echo/v4"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/platform"
	analyticsservice "github.com/openpost/backend/internal/services/analytics"
	"github.com/openpost/backend/internal/testdb"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"
)

type analyticsHandlerAdapter struct {
	platform.Adapter
}

func (analyticsHandlerAdapter) AnalyticsSupport() platform.AnalyticsSupport {
	return platform.AnalyticsSupport{Account: true}
}

func (analyticsHandlerAdapter) FetchAccountAnalytics(context.Context, string, platform.AccountAnalyticsRequest) (platform.AnalyticsValues, error) {
	return platform.AnalyticsValues{platform.MetricFollowers: 10}, nil
}

func (analyticsHandlerAdapter) FetchContentAnalytics(context.Context, string, platform.ContentAnalyticsRequest) (platform.AnalyticsValues, error) {
	return nil, platform.NewAnalyticsError(platform.AnalyticsStatusUnsupported, "content")
}

type analyticsHandlerTokenSource struct{}

func (analyticsHandlerTokenSource) GetValidAccessToken(context.Context, string) (string, error) {
	return "token", nil
}

func TestAnalyticsOverviewAllowsViewerButRefreshRequiresEditor(t *testing.T) {
	t.Parallel()
	db := newAnalyticsHandlerTestDB(t, "ws-1")
	ctx := context.Background()
	_, err := db.NewInsert().Model(&models.WorkspaceMember{
		WorkspaceID: "ws-1",
		UserID:      "user-1",
		Role:        models.WorkspaceRoleViewer,
	}).Exec(ctx)
	require.NoError(t, err)
	_, err = db.NewInsert().Model(&models.SocialAccount{
		ID:              "account-1",
		WorkspaceID:     "ws-1",
		Slug:            "x-account",
		Platform:        "x",
		AccountID:       "x-user",
		AccountUsername: "@person",
		AccessTokenEnc:  []byte("encrypted"),
		IsActive:        true,
		CreatedAt:       time.Now().UTC(),
	}).Exec(ctx)
	require.NoError(t, err)
	_, err = db.NewInsert().Model(&models.AnalyticsSyncState{
		ID:              "account:account-1",
		WorkspaceID:     "ws-1",
		SubjectType:     "account",
		SubjectID:       "account-1",
		SocialAccountID: "account-1",
		Platform:        "x",
		Status:          string(platform.AnalyticsStatusOK),
		MetricsJSON:     `{"followers":10}`,
		LastSuccessAt:   time.Now().UTC(),
	}).Exec(ctx)
	require.NoError(t, err)

	service := analyticsservice.NewService(db, analyticsHandlerTokenSource{})
	service.SetProvider("x", analyticsHandlerAdapter{})
	e := echo.New()
	api := humaecho.NewV4WithGroup(e, e.Group("/api/v1"), huma.DefaultConfig("Test", "1.0.0"))
	NewAnalyticsHandler(db, testAuthenticator{}, service).RegisterRoutes(api)

	getRequest := httptest.NewRequestWithContext(ctx, http.MethodGet, "/api/v1/analytics?workspace_id=ws-1&days=30", nil)
	getRequest.Header.Set("Authorization", "Bearer web-token")
	getResponse := httptest.NewRecorder()
	e.ServeHTTP(getResponse, getRequest)
	require.Equal(t, http.StatusOK, getResponse.Code, getResponse.Body.String())
	var overview analyticsservice.Overview
	require.NoError(t, json.Unmarshal(getResponse.Body.Bytes(), &overview))
	require.Len(t, overview.Accounts, 1)
	require.Equal(t, int64(10), overview.Summary.Followers.Value)
	require.Equal(t, platform.AnalyticsMetricUnitCount, overview.Accounts[0].MetricMetadata[platform.MetricFollowers].Unit)
	require.Equal(t, platform.AnalyticsMetricAggregationCurrentSnapshot, overview.Accounts[0].MetricMetadata[platform.MetricFollowers].Aggregation)
	require.Equal(t, "x", overview.Accounts[0].MetricMetadata[platform.MetricFollowers].Source)

	inboxRequest := httptest.NewRequestWithContext(ctx, http.MethodGet, "/api/v1/analytics/inbox?workspace_id=ws-1&days=30", nil)
	inboxRequest.Header.Set("Authorization", "Bearer web-token")
	inboxResponse := httptest.NewRecorder()
	e.ServeHTTP(inboxResponse, inboxRequest)
	require.Equal(t, http.StatusOK, inboxResponse.Code, inboxResponse.Body.String())
	require.Contains(t, inboxResponse.Body.String(), `"days":[]`)

	body := bytes.NewBufferString(`{"workspace_id":"ws-1"}`)
	refreshRequest := httptest.NewRequestWithContext(ctx, http.MethodPost, "/api/v1/analytics/refresh", body)
	refreshRequest.Header.Set("Authorization", "Bearer web-token")
	refreshRequest.Header.Set("Content-Type", "application/json")
	refreshResponse := httptest.NewRecorder()
	e.ServeHTTP(refreshResponse, refreshRequest)
	require.Equal(t, http.StatusForbidden, refreshResponse.Code, refreshResponse.Body.String())
}

func TestPublicationAnalyticsReadsAndRefreshesOnePost(t *testing.T) {
	t.Parallel()
	db := newAnalyticsHandlerTestDB(t, "ws-1", "ws-2")
	ctx := t.Context()
	for _, row := range []any{
		&models.WorkspaceMember{WorkspaceID: "ws-1", UserID: "user-1", Role: models.WorkspaceRoleEditor},
		&models.SocialAccount{ID: "account-1", WorkspaceID: "ws-1", Slug: "channel", Platform: "test", AccountID: "channel", AccountUsername: "channel", AccessTokenEnc: []byte("encrypted"), IsActive: true},
		&models.Publication{ID: "post-1", WorkspaceID: "ws-1", CreatedByID: "user-1", Status: models.PublicationStatusPublished, ActualRunAt: time.Now().UTC().Add(-time.Hour)},
		&models.Rendition{ID: "rendition-1", PublicationID: "post-1", SocialAccountID: "account-1", Platform: "test", Status: models.RenditionStatusPublished, ExternalID: "1"},
	} {
		_, err := db.NewInsert().Model(row).Exec(ctx)
		require.NoError(t, err)
	}
	service := analyticsservice.NewService(db, analyticsHandlerTokenSource{})
	service.SetProvider("test", analyticsHandlerContentAdapter{})
	service.SetFeatureGate(analyticsHandlerGate{})
	e := echo.New()
	api := humaecho.NewV4WithGroup(e, e.Group("/api/v1"), huma.DefaultConfig("Test", "1.0.0"))
	NewAnalyticsHandler(db, testAuthenticator{}, service).RegisterRoutes(api)
	send := func(method, path, body string) *httptest.ResponseRecorder {
		request := httptest.NewRequestWithContext(ctx, method, "/api/v1/analytics"+path, bytes.NewBufferString(body))
		request.Header.Set("Authorization", "Bearer web-token")
		request.Header.Set("Content-Type", "application/json")
		response := httptest.NewRecorder()
		e.ServeHTTP(response, request)
		return response
	}

	response := send(http.MethodGet, "/publications/post-1?workspace_id=ws-1", "")
	require.Equal(t, http.StatusOK, response.Code, response.Body.String())
	var numbers analyticsservice.PostNumbers
	require.NoError(t, json.Unmarshal(response.Body.Bytes(), &numbers))
	require.Len(t, numbers.Renditions, 1)
	require.Equal(t, "pending", numbers.Renditions[0].MetricAvailability)
	require.False(t, numbers.Refreshing)

	response = send(http.MethodPost, "/refresh", `{"workspace_id":"ws-1","publication_id":"post-1"}`)
	require.Equal(t, http.StatusOK, response.Code, response.Body.String())
	require.Contains(t, response.Body.String(), `"queued":1`)

	require.Equal(t, http.StatusForbidden, send(http.MethodGet, "/publications/post-1?workspace_id=ws-2", "").Code)
}

type analyticsHandlerGate struct{}

func (analyticsHandlerGate) IsEffectiveEnabled(context.Context, string, string) (bool, error) {
	return true, nil
}

type analyticsHandlerContentAdapter struct{ analyticsHandlerAdapter }

func (analyticsHandlerContentAdapter) AnalyticsSupport() platform.AnalyticsSupport {
	return platform.AnalyticsSupport{Account: true, Content: true}
}

// Analytics reports read through retention owners, so endpoint fixtures use the
// production schema rather than a partial table list that can bypass cleanup.
func newAnalyticsHandlerTestDB(t *testing.T, workspaceIDs ...string) *bun.DB {
	t.Helper()
	db := testdb.New(t)
	for _, model := range []any{&models.User{ID: "user-1", Email: "analytics@example.com"}, &models.Organization{ID: "analytics-org", Name: "Analytics"}} {
		_, err := db.NewInsert().Model(model).Exec(t.Context())
		require.NoError(t, err)
	}
	for _, id := range workspaceIDs {
		_, err := db.NewInsert().Model(&models.Workspace{ID: id, OrganizationID: "analytics-org", Name: id}).Exec(t.Context())
		require.NoError(t, err)
	}
	return db
}
