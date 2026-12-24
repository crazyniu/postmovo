package middleware

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humaecho"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/apitokens"
	"github.com/openpost/backend/internal/testdb"
)

type usageLimit struct{}

func (usageLimit) Error() string { return "limit reached" }
func (usageLimit) RateLimited() (string, time.Duration) {
	return "Your plan allows 150 API requests per 15 minutes.", 5 * time.Minute
}

// usageRecorder answers each request with the next queued error.
type usageRecorder struct {
	answers []error
	users   []string
}

func (r *usageRecorder) RecordAPIRequest(_ context.Context, userID string) error {
	r.users = append(r.users, userID)
	answer := r.answers[0]
	r.answers = r.answers[1:]
	return answer
}

func TestAPIKeyRequestsCountAgainstThePlan(t *testing.T) {
	ctx := context.Background()
	db := testdb.New(t)
	_, err := db.NewInsert().Model(&models.User{ID: "user-1", Email: "user@example.com", PasswordHash: "hash"}).Exec(ctx)
	require.NoError(t, err)
	tokenService := apitokens.NewService(db)
	generated, err := tokenService.GenerateTokenWithOptions(ctx, "user-1", "Script", apitokens.ScopeCLI, apitokens.GenerateOptions{})
	require.NoError(t, err)
	// Counted, a count that failed to save, then the plan's limit.
	recorder := &usageRecorder{answers: []error{nil, errors.New("database is down"), usageLimit{}}}
	composite := (&CompositeService{jwt: rejectingAuthenticator{}, apiTokens: tokenService}).WithAPIUsage(recorder)

	e := echo.New()
	api := humaecho.NewV4WithGroup(e, e.Group("/api/v1"), huma.DefaultConfig("Test", "1.0.0"))
	huma.Register(api, huma.Operation{
		OperationID: "ping", Method: http.MethodGet, Path: "/ping",
		Middlewares: huma.Middlewares{AuthMiddleware(api, composite)},
	}, func(context.Context, *struct{}) (*struct{}, error) { return &struct{}{}, nil })
	call := func() *httptest.ResponseRecorder {
		req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/api/v1/ping", nil)
		req.Header.Set("Authorization", "Bearer "+generated.Token)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)
		return rec
	}

	require.Less(t, call().Code, 300)
	require.Less(t, call().Code, 300, "a count that failed to save must not turn a valid key away")
	limited := call()
	require.Equal(t, http.StatusTooManyRequests, limited.Code, limited.Body.String())
	require.Equal(t, "300", limited.Header().Get("Retry-After"))
	require.Contains(t, limited.Body.String(), "150 API requests per 15 minutes")
	require.Equal(t, []string{"user-1", "user-1", "user-1"}, recorder.users)
}

func TestCallsOfASelfHostedServerDoNotUseUpThePlan(t *testing.T) {
	ctx := meteringContext(t.Context(), OperationCallRelayChannel)
	recorder := &usageRecorder{answers: []error{usageLimit{}}}
	service := (&CompositeService{}).WithAPIUsage(recorder)
	require.NoError(t, service.recordAPIUsage(ctx, "user-1"))
	require.Empty(t, recorder.users)
	require.Error(t, service.recordAPIUsage(meteringContext(t.Context(), "create-publication"), "user-1"))
}
