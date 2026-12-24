package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humaecho"
	"github.com/labstack/echo/v4"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/auth"
	"github.com/openpost/backend/internal/services/crypto"
	"github.com/openpost/backend/internal/services/identity"
	"github.com/openpost/backend/internal/services/sessions"
	"github.com/openpost/backend/internal/testdb"
	"github.com/stretchr/testify/require"
)

func TestAppSignInReturnsToTheAppAndNeedsItsBinding(t *testing.T) {
	t.Parallel()
	supabase := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"user":{"identities":[{"provider":"google","identity_data":{"sub":"google-1","email":"new@example.com","email_verified":true,"full_name":"New Person"}}]}}`))
	}))
	t.Cleanup(supabase.Close)
	db := testdb.New(t)
	identityService := identity.NewService(db, crypto.NewTokenEncryptor("identity-test-key"), identity.Config{
		PublicURL: "https://app.example",
		Supabase:  identity.SupabaseConfig{URL: supabase.URL, PublishableKey: "sb_publishable_test"},
		FirstParty: []identity.EnvironmentProviderConfig{{
			ID: identity.GoogleProviderID, Source: "first_party", Issuer: "https://accounts.google.com",
			ClientID: "supabase", Name: "Google", JITEnabled: true,
		}},
	})
	require.NoError(t, identityService.SyncEnvironmentProvider(t.Context()))
	authHandler := NewAuthHandler(db, auth.NewService("app-sign-in-test-secret"), testAuthenticator{}, nil, nil, false)
	authHandler.SetIdentityService(identityService)
	authHandler.SetSessionService(sessions.NewService(db))
	e := echo.New()
	api := humaecho.NewV4WithGroup(e, e.Group("/api/v1"), huma.DefaultConfig("Test", "1.0.0"))
	NewOIDCHandler(identityService, authHandler, testAuthenticator{}).RegisterRoutes(api)

	// signIn goes through the browser and returns what the app was opened with.
	signIn := func() (url.Values, string) {
		started := jsonRequest(t, e, http.MethodPost, "/api/v1/auth/oidc/google/app-start", map[string]any{}, "")
		require.Equal(t, http.StatusOK, started.Code, started.Body.String())
		var start struct {
			AuthorizationURL string `json:"authorization_url"`
			Binding          string `json:"binding"`
		}
		require.NoError(t, json.Unmarshal(started.Body.Bytes(), &start))
		authorize, err := url.Parse(start.AuthorizationURL)
		require.NoError(t, err)
		callback, err := url.Parse(authorize.Query().Get("redirect_to"))
		require.NoError(t, err)
		returned := jsonRequest(t, e, http.MethodGet, callback.RequestURI()+"&code=supabase-code", nil, "")
		require.Equal(t, http.StatusSeeOther, returned.Code)
		require.Empty(t, returned.Header().Values("Set-Cookie"), "the browser must not be signed in")
		back, err := url.Parse(returned.Header().Get("Location"))
		require.NoError(t, err)
		require.Equal(t, "postmovo://signed-in", back.Scheme+"://"+back.Host)
		return back.Query(), start.Binding
	}
	complete := func(back url.Values, binding string) *httptest.ResponseRecorder {
		return jsonRequest(t, e, http.MethodPost, "/api/v1/auth/oidc/google/app-complete", map[string]string{
			"code": back.Get("code"), "state": back.Get("state"), "binding": binding,
		}, "")
	}

	back, _ := signIn()
	stolen := complete(back, "another-app-that-caught-the-way-back")
	require.Equal(t, http.StatusBadRequest, stolen.Code, stolen.Body.String())
	users, err := db.NewSelect().Model((*models.User)(nil)).Count(t.Context())
	require.NoError(t, err)
	require.Zero(t, users)

	back, binding := signIn()
	done := complete(back, binding)
	require.Equal(t, http.StatusOK, done.Code, done.Body.String())
	var body struct {
		Token string `json:"token"`
		User  struct {
			Email string `json:"email"`
		} `json:"user"`
	}
	require.NoError(t, json.Unmarshal(done.Body.Bytes(), &body))
	require.NotEmpty(t, body.Token)
	require.Equal(t, "new@example.com", body.User.Email)
	require.Equal(t, http.StatusBadRequest, complete(back, binding).Code, "a sign-in completes once")
}

func TestAppFinishesAChannelWithItsOwnSession(t *testing.T) {
	t.Parallel()
	e, _, db := newOAuthCallbackRedirectTestServer(t, "threads", &directOAuthTestAdapter{})
	started := oauthSelectionRequest(t, e, http.MethodGet, "/api/v1/accounts/threads/auth-url?workspace_id=ws-1&app=true", nil, true)
	require.Equal(t, http.StatusOK, started.Code, started.Body.String())
	var start struct{ URL string }
	require.NoError(t, json.Unmarshal(started.Body.Bytes(), &start))
	authorize, err := url.Parse(start.URL)
	require.NoError(t, err)
	state := authorize.Query().Get("state")

	// The phone's browser has no PostMovo session.
	returned := oauthSelectionRequest(t, e, http.MethodGet, "/api/v1/accounts/threads/callback?code=provider-code&state="+url.QueryEscape(state), nil, false)
	require.Equal(t, http.StatusTemporaryRedirect, returned.Code)
	back, err := url.Parse(returned.Header().Get("Location"))
	require.NoError(t, err)
	require.Equal(t, "postmovo://connected", back.Scheme+"://"+back.Host)
	accounts, err := db.NewSelect().Model((*models.SocialAccount)(nil)).Count(t.Context())
	require.NoError(t, err)
	require.Zero(t, accounts, "nothing is connected before the app finishes")

	finish := func(authenticated bool, query string) (int, appConnectAnswer) {
		rec := oauthSelectionRequest(t, e, http.MethodPost, "/api/v1/accounts/threads/app-callback", map[string]string{"query": query}, authenticated)
		var answer appConnectAnswer
		if rec.Code == http.StatusOK {
			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &answer))
		}
		return rec.Code, answer
	}
	code, _ := finish(false, back.RawQuery)
	require.Equal(t, http.StatusUnauthorized, code)
	code, answer := finish(true, back.RawQuery)
	require.Equal(t, http.StatusOK, code)
	require.Equal(t, "connected", answer.Status)
	require.Len(t, answer.AccountIDs, 1)
	_, answer = finish(true, back.RawQuery)
	require.Equal(t, appConnectAnswer{Status: "failed", Reason: "invalid_state"}, answer)
}

type appConnectAnswer struct {
	Status       string   `json:"status"`
	AccountIDs   []string `json:"account_ids"`
	ConnectionID string   `json:"connection_id"`
	Reason       string   `json:"reason"`
}

func TestAppLetsPeopleChooseBetweenAccounts(t *testing.T) {
	t.Parallel()
	e, _, _ := newOAuthCallbackRedirectTestServer(t, "facebook", &selectionTestAdapter{})
	started := oauthSelectionRequest(t, e, http.MethodGet, "/api/v1/accounts/facebook/auth-url?workspace_id=ws-1&app=true", nil, true)
	var start struct{ URL string }
	require.NoError(t, json.Unmarshal(started.Body.Bytes(), &start))
	authorize, err := url.Parse(start.URL)
	require.NoError(t, err)
	rec := oauthSelectionRequest(t, e, http.MethodPost, "/api/v1/accounts/facebook/app-callback",
		map[string]string{"query": "code=provider-code&state=" + url.QueryEscape(authorize.Query().Get("state"))}, true)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var answer appConnectAnswer
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &answer))
	require.Equal(t, "choose", answer.Status)
	require.NotEmpty(t, answer.ConnectionID)
}
