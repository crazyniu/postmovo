package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humaecho"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/api/middleware"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/auth"
	"github.com/openpost/backend/internal/services/emailverification"
	"github.com/openpost/backend/internal/services/sessions"
	"github.com/openpost/backend/internal/testdb"
)

func TestTheServerWritesInTheLanguageOfTheVisit(t *testing.T) {
	t.Parallel()

	db := testdb.New(t)
	authService := auth.NewService("language-handler-secret")
	sender := &recordingVerificationSender{}
	handler := NewAuthHandler(db, authService, nil, nil, nil, false)
	handler.SetSessionService(sessions.NewService(db))
	handler.SetEmailVerification(emailverification.NewService(db, emailverification.Config{Secret: "language-handler-secret"}), sender, true)
	e := echo.New()
	api := humaecho.NewV4WithGroup(e, e.Group("/api/v1"), huma.DefaultConfig("Test", "1.0.0"))
	api.UseMiddleware(middleware.ReaderLanguageMiddleware)
	handler.Register(api)
	handler.Me(api)
	NewAppBootstrapHandler(db, middleware.NewJWTAuthenticator(authService), AccountPolicy{}, nil).RegisterRoutes(api)
	request := func(method, path, body string, headers ...string) {
		call := httptest.NewRequestWithContext(t.Context(), method, path, strings.NewReader(body))
		call.Header.Set("Content-Type", "application/json")
		for index := 0; index+1 < len(headers); index += 2 {
			call.Header.Set(headers[index], headers[index+1])
		}
		response := httptest.NewRecorder()
		e.ServeHTTP(response, call)
		require.Equal(t, http.StatusOK, response.Code, response.Body.String())
	}

	request(http.MethodPost, "/api/v1/auth/register",
		`{"email":"new-user@example.com","username":"new-user","password":"password-1234"}`,
		"Cookie", "PARAGLIDE_LOCALE=ja", "Accept-Language", "de")
	require.Len(t, sender.verificationMessages, 1)
	require.Equal(t, "ja", sender.verificationMessages[0].Language, "the language chosen in the app wins")

	var user models.User
	reload := func() {
		require.NoError(t, db.NewSelect().Model(&user).Where("email = 'new-user@example.com'").Scan(t.Context()))
	}
	reload()
	browser, err := authService.GenerateTokenWithSession(user.ID, user.Email, "session-1", time.Now().Add(time.Hour))
	require.NoError(t, err)
	program, err := authService.GenerateToken(user.ID, user.Email)
	require.NoError(t, err)
	for _, visit := range []struct{ opens, asks, language string }{
		{opens: "/api/v1/app/bootstrap", asks: "de-AT,de;q=0.9", language: "de"},
		{opens: "/api/v1/auth/me", asks: "pl", language: "pl"},
	} {
		request(http.MethodGet, visit.opens, "", "Authorization", "Bearer "+browser, "Accept-Language", visit.asks)
		reload()
		require.Equal(t, visit.language, user.Language, visit.opens)
		// A program asks in no language, or without a visit of its own.
		request(http.MethodGet, visit.opens, "", "Authorization", "Bearer "+browser)
		request(http.MethodGet, visit.opens, "", "Authorization", "Bearer "+program, "Accept-Language", "fr")
		reload()
		require.Equal(t, visit.language, user.Language, visit.opens)
	}
}
