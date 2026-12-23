package handlers

import (
	"net/http"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humaecho"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/auth"
	"github.com/openpost/backend/internal/services/disabledaccounts"
	"github.com/openpost/backend/internal/services/sessions"
	"github.com/openpost/backend/internal/testdb"
)

func TestDisabledAccountCannotSignInUntilItIsEnabled(t *testing.T) {
	t.Parallel()
	db := testdb.New(t)
	authService := auth.NewService("disabled-account-secret")
	hash, err := authService.HashPassword("password-1234")
	require.NoError(t, err)
	_, err = db.NewInsert().Model(&models.User{
		ID: "user-1", Email: "off@example.com", PasswordHash: hash, DisabledAt: time.Now().UTC(),
	}).Exec(t.Context())
	require.NoError(t, err)
	handler := NewAuthHandler(db, authService, nil, nil, nil, false)
	handler.SetSessionService(sessions.NewService(db))
	e := echo.New()
	handler.Login(humaecho.NewV4WithGroup(e, e.Group("/api/v1"), huma.DefaultConfig("Test", "1.0.0")))

	credentials := map[string]any{"email": "off@example.com", "password": "password-1234"}
	refused := jsonRequest(t, e, http.MethodPost, "/api/v1/auth/login", credentials, "")
	require.Equal(t, http.StatusConflict, refused.Code, refused.Body.String())
	require.Contains(t, refused.Body.String(), disabledaccounts.SignInMessage)

	// Someone who does not know the password learns nothing about the account.
	guess := jsonRequest(t, e, http.MethodPost, "/api/v1/auth/login", map[string]any{"email": "off@example.com", "password": "wrong"}, "")
	require.Equal(t, http.StatusUnauthorized, guess.Code)

	_, err = db.NewUpdate().Model((*models.User)(nil)).Set("disabled_at = NULL").Where("id = 'user-1'").Exec(t.Context())
	require.NoError(t, err)
	accepted := jsonRequest(t, e, http.MethodPost, "/api/v1/auth/login", credentials, "")
	require.Equal(t, http.StatusOK, accepted.Code, accepted.Body.String())
	require.Equal(t, disabledaccounts.SignInMessage, oidcPublicError(errAccountDisabled))
}
