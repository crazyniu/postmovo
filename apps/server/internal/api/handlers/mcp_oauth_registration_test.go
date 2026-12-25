package handlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/apitokens"
	"github.com/openpost/backend/internal/services/externalapps"
	"github.com/stretchr/testify/require"
)

func newDCRTestServer(t *testing.T) *mcpOAuthTestServer {
	t.Helper()
	srv := newMCPOAuthTestServer(t)
	apps := externalapps.NewService(srv.db, srv.apiTokens, "https://app.openpost.test")
	apps.SetDynamicRegistrationEnabled(true)
	handler := NewMCPOAuthHandler(srv.oauth, mcpOAuthTestAuthenticator{tokens: srv.apiTokens}, "https://app.openpost.test")
	handler.SetExternalApplicationService(apps)
	srv.echo = echo.New()
	handler.RegisterEchoRoutes(srv.echo)
	return srv
}

// Grant types are not stored per client, so the response states the grants the
// server honors instead of echoing a narrower request.
func TestDynamicRegistrationReportsHonoredMetadata(t *testing.T) {
	t.Parallel()
	srv := newDCRTestServer(t)
	resp := srv.request(t, http.MethodPost, "/oauth/register", map[string]any{
		"client_name":                "ChatGPT",
		"redirect_uris":              []string{"https://chatgpt.com/connector_platform_oauth_redirect"},
		"token_endpoint_auth_method": "none",
		"scope":                      "workspace:read accounts:read publications:read",
		"grant_types":                []string{"authorization_code"},
		"response_types":             []string{"code"},
		"logo_uri":                   "https://chatgpt.com/logo.png",
		"software_id":                "chatgpt",
	}, "")
	require.Equal(t, http.StatusCreated, resp.Code, resp.Body.String())
	var body struct {
		GrantTypes    []string `json:"grant_types"`
		ResponseTypes []string `json:"response_types"`
	}
	require.NoError(t, json.Unmarshal(resp.Body.Bytes(), &body))
	require.ElementsMatch(t, []string{"authorization_code", "refresh_token"}, body.GrantTypes)
	require.Equal(t, []string{"code"}, body.ResponseTypes)
}

func TestDynamicRegistrationRejectsUnsupportedMetadata(t *testing.T) {
	t.Parallel()
	srv := newDCRTestServer(t)
	for _, tc := range []struct {
		name, want string
		extra      map[string]any
	}{
		{"grant type", "client_credentials", map[string]any{"grant_types": []string{"authorization_code", "client_credentials"}}},
		{"response type", "token", map[string]any{"response_types": []string{"token"}}},
		{"unknown scope", "everything:write", map[string]any{"scope": "workspace:read everything:write"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := map[string]any{"client_name": "X", "redirect_uris": []string{"https://example.com/cb"}, "scope": "workspace:read"}
			for k, v := range tc.extra {
				body[k] = v
			}
			resp := srv.request(t, http.MethodPost, "/oauth/register", body, "")
			require.Equal(t, http.StatusBadRequest, resp.Code, resp.Body.String())
			var out map[string]string
			require.NoError(t, json.Unmarshal(resp.Body.Bytes(), &out))
			require.Equal(t, "invalid_client_metadata", out["error"])
			require.Contains(t, out["error_description"], tc.want)
		})
	}
}

func TestDynamicRegistrationAcceptsEveryAdvertisedValue(t *testing.T) {
	t.Parallel()
	srv, _ := newMCPDCRServer(t)
	metadataResp := srv.request(t, http.MethodGet, "/.well-known/oauth-authorization-server", nil, "")
	var metadata struct {
		Scopes      []string `json:"scopes_supported"`
		Grants      []string `json:"grant_types_supported"`
		Responses   []string `json:"response_types_supported"`
		AuthMethods []string `json:"token_endpoint_auth_methods_supported"`
		Challenges  []string `json:"code_challenge_methods_supported"`
	}
	require.Equal(t, http.StatusOK, metadataResp.Code)
	require.NoError(t, json.Unmarshal(metadataResp.Body.Bytes(), &metadata))
	require.ElementsMatch(t, externalapps.SupportedScopes(), metadata.Scopes)
	var resource struct {
		Scopes []string `json:"scopes_supported"`
	}
	resourceResp := srv.request(t, http.MethodGet, "/.well-known/oauth-protected-resource", nil, "")
	require.Equal(t, http.StatusOK, resourceResp.Code)
	require.NoError(t, json.Unmarshal(resourceResp.Body.Bytes(), &resource))
	require.ElementsMatch(t, []string{"mcp:read", "mcp:full"}, resource.Scopes)
	require.Subset(t, metadata.Scopes, resource.Scopes)
	require.Equal(t, []string{"S256"}, metadata.Challenges)

	probe := 0
	register := func(t *testing.T, body map[string]any) {
		t.Helper()
		body["client_name"] = "Probe"
		body["redirect_uris"] = []string{"https://example.com/cb"}
		var payload bytes.Buffer
		require.NoError(t, json.NewEncoder(&payload).Encode(body))
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/oauth/register", &payload)
		req.Header.Set("Content-Type", "application/json")
		// Each independent client gets its own registration limit bucket.
		probe++
		req.RemoteAddr = fmt.Sprintf("[2001:db8::%x]:1234", probe)
		resp := httptest.NewRecorder()
		srv.echo.ServeHTTP(resp, req)
		require.Equal(t, http.StatusCreated, resp.Code, resp.Body.String())
	}
	var granular, mcpScopes []string
	for _, scope := range metadata.Scopes {
		if strings.HasPrefix(scope, "mcp:") {
			mcpScopes = append(mcpScopes, scope)
		} else {
			granular = append(granular, scope)
		}
	}
	require.NotEmpty(t, mcpScopes)
	t.Run("all granular scopes together", func(t *testing.T) { register(t, map[string]any{"scope": strings.Join(granular, " ")}) })
	t.Run("all mcp scopes together", func(t *testing.T) { register(t, map[string]any{"scope": strings.Join(mcpScopes, " ")}) })
	for _, scope := range metadata.Scopes {
		t.Run("scope "+scope, func(t *testing.T) { register(t, map[string]any{"scope": scope}) })
	}
	for _, method := range metadata.AuthMethods {
		t.Run("auth method "+method, func(t *testing.T) {
			register(t, map[string]any{"token_endpoint_auth_method": method, "scope": "workspace:read"})
		})
	}
	t.Run("all grants and responses", func(t *testing.T) {
		register(t, map[string]any{"grant_types": metadata.Grants, "response_types": metadata.Responses})
	})
}

func TestDynamicRegistrationRejectsWithSpecificErrors(t *testing.T) {
	t.Parallel()
	srv := newDCRTestServer(t)
	for _, tc := range []struct {
		name string
		body string
		want string
	}{
		{"auth method", `{"client_name":"X","redirect_uris":["https://e.com/cb"],"token_endpoint_auth_method":"private_key_jwt"}`, "private_key_jwt"},
		{"refresh only", `{"client_name":"X","redirect_uris":["https://e.com/cb"],"grant_types":["refresh_token"]}`, "authorization_code"},
		{"implicit grant", `{"client_name":"X","redirect_uris":["https://e.com/cb"],"grant_types":["implicit"]}`, "implicit"},
		{"wrong type", `{"client_name":"X","redirect_uris":"https://e.com/cb"}`, "redirect_uris"},
		{"not json", `nope`, "JSON"},
		{"http redirect", `{"client_name":"X","redirect_uris":["http://e.com/cb"]}`, "redirect_uris"},
		{"no redirect", `{"client_name":"X"}`, "redirect_uris"},
		{"script redirect", `{"client_name":"X","redirect_uris":["javascript://localhost/%0aalert(1)"]}`, "redirect_uris"},
		{"long name", `{"client_name":"` + strings.Repeat("x", 121) + `","redirect_uris":["https://e.com/cb"]}`, "client_name"},
		{"application without a name", `{"redirect_uris":["https://e.com/cb"],"scope":"workspace:read"}`, "client_name"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/oauth/register", strings.NewReader(tc.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			srv.echo.ServeHTTP(rec, req)
			require.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
			var out map[string]string
			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &out))
			require.Equal(t, "invalid_client_metadata", out["error"])
			require.Contains(t, out["error_description"], tc.want)
		})
	}
}

// newMCPDCRServer serves OAuth discovery, dynamic registration, token exchange
// and /mcp from one router, like production.
func newMCPDCRServer(t *testing.T) (*mcpOAuthTestServer, *externalapps.Service) {
	t.Helper()
	srv := newMCPOAuthTestServer(t)
	apps := externalapps.NewService(srv.db, srv.apiTokens, "https://app.openpost.test")
	apps.SetDynamicRegistrationEnabled(true)
	authenticator := mcpOAuthTestAuthenticator{tokens: srv.apiTokens}
	oauth := NewMCPOAuthHandler(srv.oauth, authenticator, "https://app.openpost.test")
	oauth.SetExternalApplicationService(apps)
	mcp := NewMCPHandler(srv.db, authenticator)
	mcp.SetPublicURL("https://app.openpost.test")
	srv.echo = echo.New()
	oauth.RegisterEchoRoutes(srv.echo)
	mcp.RegisterRoutes(srv.echo)
	return srv, apps
}

// listMCPTools calls tools/list at /mcp with token and requires success.
func (s *mcpOAuthTestServer) listMCPTools(t *testing.T, token string) map[string]any {
	t.Helper()
	resp := s.request(t, http.MethodPost, "/mcp", map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/list", "params": map[string]any{
		"protocolVersion": "2025-06-18", "capabilities": map[string]any{}, "clientInfo": map[string]any{"name": "t", "version": "1"},
	}}, token)
	require.Equal(t, http.StatusOK, resp.Code, resp.Body.String())
	var out map[string]any
	require.NoError(t, json.Unmarshal(resp.Body.Bytes(), &out))
	require.NotContains(t, out, "error", resp.Body.String())
	return out
}

func mcpToolNames(t *testing.T, listed map[string]any) []string {
	t.Helper()
	tools := listed["result"].(map[string]any)["tools"].([]any)
	names := make([]string, 0, len(tools))
	for _, tool := range tools {
		names = append(names, tool.(map[string]any)["name"].(string))
	}
	return names
}

// connectTool registers an AI tool, lets the signed-in person allow it and
// exchanges the code, the way the tool and the consent page do.
func (s *mcpOAuthTestServer) connectTool(t *testing.T, body map[string]any, returnTo, scope string) string {
	t.Helper()
	token, _, _ := s.connectRenewableTool(t, body, returnTo, scope)
	return token
}

func (s *mcpOAuthTestServer) connectRenewableTool(t *testing.T, body map[string]any, returnTo, scope string) (access, refresh, clientID string) {
	t.Helper()
	resp := s.request(t, http.MethodPost, "/oauth/register", body, "")
	require.Equal(t, http.StatusCreated, resp.Code, resp.Body.String())
	var registered struct {
		ClientID     string   `json:"client_id"`
		AuthMethod   string   `json:"token_endpoint_auth_method"`
		RedirectURIs []string `json:"redirect_uris"`
		Scope        string   `json:"scope"`
	}
	require.NoError(t, json.Unmarshal(resp.Body.Bytes(), &registered))
	require.NotContains(t, resp.Body.String(), "client_secret")
	require.Equal(t, "none", registered.AuthMethod)
	require.Equal(t, body["redirect_uris"], registered.RedirectURIs)
	require.Equal(t, "mcp:read mcp:full", registered.Scope)

	verifier := strings.Repeat("c", 43)
	allowed := s.request(t, http.MethodPost, "/api/v1/mcp/oauth/authorize", map[string]any{
		"approved": true, "workspace_id": "ws-1", "response_type": "code", "client_id": registered.ClientID, "redirect_uri": returnTo,
		"scope": scope, "state": "s", "code_challenge": mcpOAuthPKCEChallenge(verifier), "code_challenge_method": "S256",
		"resource": "https://app.openpost.test/mcp",
	}, "web-token")
	require.Equal(t, http.StatusOK, allowed.Code, allowed.Body.String())
	var authorization struct {
		RedirectURL string `json:"redirect_url"`
	}
	require.NoError(t, json.Unmarshal(allowed.Body.Bytes(), &authorization))
	require.True(t, strings.HasPrefix(authorization.RedirectURL, returnTo+"?"), authorization.RedirectURL)
	redirect, err := url.Parse(authorization.RedirectURL)
	require.NoError(t, err)

	tokenResp := s.form(t, "/oauth/token", url.Values{
		"grant_type": {"authorization_code"}, "code": {redirect.Query().Get("code")}, "redirect_uri": {returnTo},
		"client_id": {registered.ClientID}, "code_verifier": {verifier}, "resource": {"https://app.openpost.test/mcp"},
	})
	require.Equal(t, http.StatusOK, tokenResp.Code, tokenResp.Body.String())
	require.Equal(t, "no-store", tokenResp.Header().Get("Cache-Control"))
	var token struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
	}
	require.NoError(t, json.Unmarshal(tokenResp.Body.Bytes(), &token))
	return token.AccessToken, token.RefreshToken, registered.ClientID
}

// A tool that is in use never has to be connected again, and the person sees
// one entry for it that ends everything.
func TestToolsRenewTheirSignIn(t *testing.T) {
	t.Parallel()
	srv := newMCPOAuthTestServer(t)
	const returnTo = "http://localhost:41234/oauth/callback"
	connect := func(t *testing.T) (access, refresh, clientID string) {
		return srv.connectRenewableTool(t, map[string]any{"client_name": "Tool", "redirect_uris": []string{returnTo}}, returnTo, "mcp:full")
	}
	renew := func(t *testing.T, refresh, clientID, resource string) (int, map[string]any) {
		form := url.Values{"grant_type": {"refresh_token"}, "refresh_token": {refresh}, "client_id": {clientID}}
		if resource != "" {
			form.Set("resource", resource)
		}
		resp := srv.form(t, "/oauth/token", form)
		var body map[string]any
		require.NoError(t, json.Unmarshal(resp.Body.Bytes(), &body))
		return resp.Code, body
	}
	works := func(t *testing.T, token string) bool {
		resp := srv.request(t, http.MethodPost, "/mcp", map[string]any{"jsonrpc": "2.0", "id": 1, "method": "ping"}, token)
		return resp.Code == http.StatusOK
	}

	t.Run("after the access token ran out", func(t *testing.T) {
		access, refresh, clientID := connect(t)
		require.True(t, works(t, access))
		_, err := srv.db.ExecContext(t.Context(), "UPDATE api_tokens SET expires_at = now() - interval '1 day' WHERE token_prefix = ?", tokenPrefix(t, access))
		require.NoError(t, err)
		code, body := renew(t, refresh, clientID, "https://app.openpost.test/mcp/")
		require.Equal(t, http.StatusOK, code, body)
		next, _ := body["access_token"].(string)
		require.True(t, works(t, next))
		require.False(t, works(t, access), "the token it replaces stops working")
		require.InDelta(t, apitokens.DefaultExpiration.Seconds(), body["expires_in"], 5)
		require.NotEqual(t, refresh, body["refresh_token"])

		code, body = renew(t, refresh, clientID, "")
		require.Equal(t, http.StatusBadRequest, code, "a refresh token works once")
		require.Equal(t, "invalid_grant", body["error"])
		var rows int
		require.NoError(t, srv.db.NewRaw("SELECT count(*) FROM api_tokens WHERE client_id = ?", clientID).Scan(t.Context(), &rows))
		require.Equal(t, 1, rows, "the sign-in stays one entry")
	})
	t.Run("not for others", func(t *testing.T) {
		_, refresh, clientID := connect(t)
		code, _ := renew(t, refresh, "another-client", "")
		require.Equal(t, http.StatusBadRequest, code)
		code, _ = renew(t, refresh, clientID, "https://elsewhere.example/mcp")
		require.Equal(t, http.StatusBadRequest, code)
		code, _ = renew(t, refresh, clientID, "")
		require.Equal(t, http.StatusOK, code, "a refused try costs nothing")
	})
	t.Run("not after it was ended", func(t *testing.T) {
		access, refresh, clientID := connect(t)
		_, err := srv.db.ExecContext(t.Context(), "UPDATE api_tokens SET revoked_at = now() WHERE token_prefix = ?", tokenPrefix(t, access))
		require.NoError(t, err)
		code, _ := renew(t, refresh, clientID, "")
		require.Equal(t, http.StatusBadRequest, code)
	})
	t.Run("not after a long rest", func(t *testing.T) {
		access, refresh, clientID := connect(t)
		_, err := srv.db.ExecContext(t.Context(), "UPDATE api_tokens SET refresh_expires_at = now() WHERE token_prefix = ?", tokenPrefix(t, access))
		require.NoError(t, err)
		code, _ := renew(t, refresh, clientID, "")
		require.Equal(t, http.StatusBadRequest, code)
	})
	t.Run("a tool that signs out with its refresh token ends both", func(t *testing.T) {
		access, refresh, clientID := connect(t)
		require.Equal(t, http.StatusOK, srv.form(t, "/oauth/revoke", url.Values{"token": {refresh}}).Code)
		require.False(t, works(t, access))
		code, _ := renew(t, refresh, clientID, "")
		require.Equal(t, http.StatusBadRequest, code)
	})
}

// The registrations are what these tools really send.
func TestToolsThatRegisterThemselvesReachMCP(t *testing.T) {
	t.Parallel()
	srv := newMCPOAuthTestServer(t)
	cursor := []string{"cursor://anysphere.cursor-mcp/oauth/callback", "https://www.cursor.com/agents/mcp/oauth/callback", "http://localhost:8787/callback"}
	grants := []string{"authorization_code", "refresh_token"}
	for _, tc := range []struct {
		name, returnTo, scope string
		redirects             []string
		extra                 map[string]any
	}{
		{"Gemini CLI MCP Client", "http://localhost:41234/oauth/callback", "mcp:read mcp:full", []string{"http://localhost:41234/oauth/callback"}, map[string]any{"grant_types": grants, "token_endpoint_auth_method": "none", "scope": ""}},
		{"Cursor", cursor[0], "mcp:full", cursor, map[string]any{"grant_types": grants, "token_endpoint_auth_method": "none"}},
		{"Cursor on the web", cursor[1], "mcp:full", cursor, nil},
		{"Another port", "http://127.0.0.1:50123/callback", "mcp:full", []string{"http://127.0.0.1:3334/callback"}, nil},
		{"Asks for a secret", "https://automation.example/callback", "mcp:full", []string{"https://automation.example/callback"}, map[string]any{"token_endpoint_auth_method": "client_secret_basic"}},
		{"Asks for everything", "https://e.example/cb", "mcp:full", []string{"https://e.example/cb"}, map[string]any{"scope": strings.Join(externalapps.SupportedScopes(), " ")}},
		{"Asks for a profile", "https://e.example/cb", "mcp:full", []string{"https://e.example/cb"}, map[string]any{"scope": "openid email profile"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := map[string]any{"client_name": tc.name, "redirect_uris": tc.redirects}
			for key, value := range tc.extra {
				body[key] = value
			}
			token := srv.connectTool(t, body, tc.returnTo, tc.scope)
			require.Contains(t, mcpToolNames(t, srv.listMCPTools(t, token)), "create_post")
			var stored models.APIToken
			require.NoError(t, srv.db.NewSelect().Model(&stored).Where("token_prefix = ?", tokenPrefix(t, token)).Scan(t.Context()))
			require.Equal(t, tc.name, stored.Name)
		})
	}
	t.Run("read only", func(t *testing.T) {
		token := srv.connectTool(t, map[string]any{"client_name": "Reader", "redirect_uris": []string{"https://e.example/cb"}}, "https://e.example/cb", "mcp:read")
		tools := mcpToolNames(t, srv.listMCPTools(t, token))
		require.NotContains(t, tools, "create_post")
		require.Contains(t, tools, "list_posts")
	})
	stored, err := srv.db.NewSelect().Model((*models.ExternalApplication)(nil)).Count(t.Context())
	require.NoError(t, err)
	require.Zero(t, stored)
}

func TestApplicationsRegisterThemselvesOnlyWhereTheOperatorAllowsIt(t *testing.T) {
	t.Parallel()
	srv := newMCPOAuthTestServer(t)
	resp := srv.request(t, http.MethodPost, "/oauth/register", map[string]any{
		"client_name": "Automation", "redirect_uris": []string{"https://automation.example/cb"}, "scope": "workspace:read",
	}, "")
	require.Equal(t, http.StatusForbidden, resp.Code, resp.Body.String())
}

// connectApplication connects an application a person created, with access to
// the MCP server. Its tokens can be refreshed.
func connectApplication(t *testing.T, srv *mcpOAuthTestServer, apps *externalapps.Service, scope string) (clientID string, tokens map[string]any) {
	t.Helper()
	const redirect = "https://client.example/callback"
	registered, err := apps.RegisterApplication(t.Context(), externalapps.RegisterApplicationInput{
		Name: "Client", ClientType: externalapps.ClientTypePublic, RedirectURIs: []string{redirect},
		AllowedScopes: []string{externalapps.ScopeMCPRead, externalapps.ScopeMCPFull}, CreatedByUserID: "user-1",
	})
	require.NoError(t, err)
	verifier := strings.Repeat("c", 43)
	authorized, err := apps.Authorize(t.Context(), externalapps.AuthorizeInput{
		UserID: "user-1", SessionID: "session-1", ClientID: registered.Application.ClientID, RedirectURI: redirect,
		Scopes: []string{scope}, CodeChallenge: mcpOAuthPKCEChallenge(verifier),
		WorkspaceGrants: []externalapps.WorkspaceGrantInput{{WorkspaceID: "ws-1", AllCurrentAccounts: true}},
	})
	require.NoError(t, err)
	tokenResp := srv.form(t, "/oauth/token", url.Values{
		"grant_type": {"authorization_code"}, "code": {authorized.Code}, "redirect_uri": {redirect},
		"client_id": {registered.Application.ClientID}, "code_verifier": {verifier}, "resource": {"https://app.openpost.test/mcp"},
	})
	require.Equal(t, http.StatusOK, tokenResp.Code, tokenResp.Body.String())
	require.NoError(t, json.Unmarshal(tokenResp.Body.Bytes(), &tokens))
	return registered.Application.ClientID, tokens
}

func refreshTokens(t *testing.T, srv *mcpOAuthTestServer, clientID string, tokens map[string]any) map[string]any {
	t.Helper()
	resp := srv.form(t, "/oauth/token", url.Values{
		"grant_type": {"refresh_token"}, "refresh_token": {tokens["refresh_token"].(string)},
		"client_id": {clientID}, "resource": {"https://app.openpost.test/mcp"},
	})
	require.Equal(t, http.StatusOK, resp.Code, resp.Body.String())
	var out map[string]any
	require.NoError(t, json.Unmarshal(resp.Body.Bytes(), &out))
	return out
}

func TestApplicationTokenKeepsItsAccessToMCPAfterARefresh(t *testing.T) {
	t.Parallel()
	srv, apps := newMCPDCRServer(t)
	clientID, tokens := connectApplication(t, srv, apps, "mcp:full")
	require.Equal(t, "https://app.openpost.test/mcp", tokens["resource"])
	refreshed := refreshTokens(t, srv, clientID, tokens)
	require.NotEqual(t, tokens["access_token"], refreshed["access_token"])
	for _, token := range []string{tokens["access_token"].(string), refreshed["access_token"].(string)} {
		require.Contains(t, mcpToolNames(t, srv.listMCPTools(t, token)), "create_post")
	}
}

func TestReadOnlyApplicationStaysReadOnlyAtMCP(t *testing.T) {
	t.Parallel()
	srv, apps := newMCPDCRServer(t)
	clientID, tokens := connectApplication(t, srv, apps, "mcp:read")
	for _, token := range []string{tokens["access_token"].(string), refreshTokens(t, srv, clientID, tokens)["access_token"].(string)} {
		tools := mcpToolNames(t, srv.listMCPTools(t, token))
		require.NotContains(t, tools, "create_post")
		require.Contains(t, tools, "list_posts")
	}
}

func TestRevokedInstallationMCPTokenIsRejected(t *testing.T) {
	t.Parallel()
	srv, apps := newMCPDCRServer(t)
	_, tokens := connectApplication(t, srv, apps, "mcp:full")
	access := tokens["access_token"].(string)
	srv.listMCPTools(t, access)
	_, err := srv.db.NewUpdate().Model((*models.ExternalAppInstallation)(nil)).Set("revoked_at = ?", time.Now().UTC()).Where("revoked_at IS NULL").Exec(t.Context())
	require.NoError(t, err)
	resp := srv.request(t, http.MethodPost, "/mcp", map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/list"}, access)
	require.Equal(t, http.StatusUnauthorized, resp.Code, resp.Body.String())
}

func TestApplicationCannotExceedItsRegisteredScopes(t *testing.T) {
	t.Parallel()
	srv, apps := newMCPDCRServer(t)
	resp := srv.request(t, http.MethodPost, "/oauth/register", map[string]any{
		"client_name": "Granular", "redirect_uris": []string{"https://example.com/cb"}, "scope": "workspace:read",
	}, "")
	require.Equal(t, http.StatusCreated, resp.Code, resp.Body.String())
	var granular struct {
		ClientID string `json:"client_id"`
	}
	require.NoError(t, json.Unmarshal(resp.Body.Bytes(), &granular))
	_, err := apps.Authorize(t.Context(), externalapps.AuthorizeInput{
		UserID: "user-1", SessionID: "session-1", ClientID: granular.ClientID, RedirectURI: "https://example.com/cb",
		Scopes: []string{"mcp:full"}, CodeChallenge: mcpOAuthPKCEChallenge(strings.Repeat("c", 43)),
		WorkspaceGrants: []externalapps.WorkspaceGrantInput{{WorkspaceID: "ws-1", AllCurrentAccounts: true}},
	})
	require.ErrorIs(t, err, externalapps.ErrInvalidScope)
}
