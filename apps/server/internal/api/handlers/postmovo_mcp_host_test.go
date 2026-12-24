package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humaecho"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/require"
)

const (
	testMCPAppURL  = "https://app.openpost.test"
	testMCPHostURL = "https://mcp.openpost.test"
)

// newMCPHostServer serves the endpoint like production: on the app's /mcp and
// on a host of its own, with the web app behind every other path.
func newMCPHostServer(t *testing.T) *mcpOAuthTestServer {
	t.Helper()
	srv := newMCPOAuthTestServer(t)
	authenticator := mcpOAuthTestAuthenticator{tokens: srv.apiTokens}
	e := echo.New()
	e.Pre(MCPHost(testMCPHostURL))
	oauth := NewMCPOAuthHandler(srv.oauth, authenticator, testMCPAppURL)
	oauth.SetMCPURL(testMCPHostURL)
	oauth.RegisterEchoRoutes(e)
	oauth.RegisterAPIRoutes(humaecho.NewV4WithGroup(e, e.Group("/api/v1"), huma.DefaultConfig("Test", "1.0.0")))
	mcp := NewMCPHandler(srv.db, authenticator)
	mcp.SetPublicURL(testMCPAppURL)
	mcp.SetMCPURL(testMCPHostURL)
	mcp.RegisterRoutes(e)
	NewPublicDiscoveryHandler(testMCPAppURL, testMCPHostURL, "", "1.2.3").RegisterRoutes(e)
	e.GET("/*", func(c echo.Context) error { return c.HTML(http.StatusOK, "the web app") })
	srv.echo = e
	return srv
}

func (s *mcpOAuthTestServer) at(t *testing.T, method, address, accept, token string) *httptest.ResponseRecorder {
	t.Helper()
	body := `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"t","version":"1"}}}`
	if method != http.MethodPost {
		body = ""
	}
	req := httptest.NewRequestWithContext(t.Context(), method, address, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", accept)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	s.echo.ServeHTTP(rec, req)
	return rec
}

// connect signs a client in the way the official SDKs do: it asks the endpoint,
// follows the metadata named in the challenge and requests a token for it.
func (s *mcpOAuthTestServer) connect(t *testing.T, address, clientID, redirectURI string) (token, resource string) {
	t.Helper()
	refused := s.at(t, http.MethodPost, address, "application/json", "")
	require.Equal(t, http.StatusUnauthorized, refused.Code)
	_, metadataURL, found := strings.Cut(refused.Header().Get("WWW-Authenticate"), `resource_metadata="`)
	require.True(t, found)
	metadataURL, _, _ = strings.Cut(metadataURL, `"`)

	described := s.at(t, http.MethodGet, metadataURL, "application/json", "")
	require.Equal(t, http.StatusOK, described.Code, metadataURL)
	var metadata struct {
		Resource string   `json:"resource"`
		Servers  []string `json:"authorization_servers"`
	}
	require.NoError(t, json.Unmarshal(described.Body.Bytes(), &metadata))
	require.Equal(t, address, metadata.Resource, "clients refuse metadata that names another address")
	require.Equal(t, []string{testMCPAppURL}, metadata.Servers)

	// URL libraries write a bare host with a slash at its end.
	requested, err := url.Parse(address)
	require.NoError(t, err)
	if requested.Path == "" {
		requested.Path = "/"
	}
	verifier := strings.Repeat("e", 43)
	approved := s.request(t, http.MethodPost, "/api/v1/mcp/oauth/authorize", map[string]any{
		"approved": true, "workspace_id": "ws-1", "response_type": "code", "client_id": clientID,
		"redirect_uri": redirectURI, "code_challenge": mcpOAuthPKCEChallenge(verifier),
		"code_challenge_method": "S256", "resource": requested.String(),
	}, "web-token")
	require.Equal(t, http.StatusOK, approved.Code, approved.Body.String())
	var authorization struct {
		RedirectURL string `json:"redirect_url"`
	}
	require.NoError(t, json.Unmarshal(approved.Body.Bytes(), &authorization))
	returned, err := url.Parse(authorization.RedirectURL)
	require.NoError(t, err)
	require.Equal(t, testMCPAppURL, returned.Query().Get("iss"), "the app signs people in, whichever address they use")

	exchanged := s.form(t, "/oauth/token", url.Values{
		"grant_type": {"authorization_code"}, "code": {returned.Query().Get("code")}, "redirect_uri": {redirectURI},
		"client_id": {clientID}, "code_verifier": {verifier}, "resource": {requested.String()},
	})
	require.Equal(t, http.StatusOK, exchanged.Code, exchanged.Body.String())
	var issued struct {
		AccessToken string `json:"access_token"`
		Resource    string `json:"resource"`
	}
	require.NoError(t, json.Unmarshal(exchanged.Body.Bytes(), &issued))
	return issued.AccessToken, issued.Resource
}

func TestMCPHostIsTheAppsEndpointUnderAnotherName(t *testing.T) {
	t.Parallel()
	srv := newMCPHostServer(t)
	redirectURI := "https://chatgpt.com/connector/oauth/callback/openpost"
	client := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = fmt.Fprintf(w, `{"client_name":"ChatGPT","redirect_uris":["%s"],"token_endpoint_auth_method":"none"}`, redirectURI)
	}))
	t.Cleanup(client.Close)
	srv.oauth.SetHTTPClient(client.Client())

	addresses := []string{testMCPHostURL, testMCPHostURL + "/mcp", testMCPHostURL + "/code", testMCPAppURL + "/mcp"}
	for _, address := range addresses {
		token, resource := srv.connect(t, address, client.URL, redirectURI)
		require.Equal(t, address, resource)
		// Someone who changes the address keeps the sign-in they have.
		for _, other := range addresses {
			answered := srv.at(t, http.MethodPost, other, "application/json", token)
			require.Equal(t, http.StatusOK, answered.Code, "%s with a token for %s", other, address)
			require.Contains(t, answered.Body.String(), `"serverInfo"`)
		}
	}
}

func TestMCPHostRefusesOtherResources(t *testing.T) {
	t.Parallel()
	srv := newMCPHostServer(t)
	for _, resource := range []string{"https://mcp.example.com", testMCPHostURL + "/api/v1", testMCPAppURL} {
		refused := srv.request(t, http.MethodPost, "/api/v1/mcp/oauth/authorize", map[string]any{
			"approved": true, "response_type": "code", "client_id": "chatgpt",
			"redirect_uri":   "https://chatgpt.com/connector/oauth/callback/openpost",
			"code_challenge": mcpOAuthPKCEChallenge(strings.Repeat("e", 43)), "code_challenge_method": "S256",
			"resource": resource,
		}, "web-token")
		require.Equal(t, http.StatusBadRequest, refused.Code, resource)
	}
}

func TestMCPHostShowsNothingElseOfTheApp(t *testing.T) {
	t.Parallel()
	srv := newMCPHostServer(t)
	const browser = "text/html,application/xhtml+xml"

	for _, path := range []string{"/", "/mcp", "/login"} {
		visited := srv.at(t, http.MethodGet, testMCPHostURL+path, browser, "")
		require.Equal(t, http.StatusFound, visited.Code, path)
		require.Equal(t, "https://postmovo.com/docs/mcp/", visited.Header().Get("Location"))
	}
	require.Equal(t, http.StatusMethodNotAllowed, srv.at(t, http.MethodGet, testMCPHostURL+"/", "text/event-stream", "").Code)
	for _, path := range []string{"/api/v1/mcp/oauth/authorize", "/oauth/token", "/oauth/authorize"} {
		require.Equal(t, http.StatusNotFound, srv.at(t, http.MethodPost, testMCPHostURL+path, "application/json", "").Code, path)
	}
	require.Equal(t, http.StatusNotFound, srv.at(t, http.MethodGet, testMCPHostURL+"/login", "application/json", "").Code)
	require.Equal(t, http.StatusOK, srv.at(t, http.MethodGet, testMCPHostURL+"/.well-known/oauth-authorization-server", "application/json", "").Code)
	require.Equal(t, "the web app", srv.at(t, http.MethodGet, testMCPAppURL+"/login", browser, "").Body.String())

	for _, document := range []string{"/.well-known/mcp/server-card.json", "/.well-known/api-catalog"} {
		published := srv.at(t, http.MethodGet, testMCPAppURL+document, "application/json", "")
		require.Equal(t, http.StatusOK, published.Code)
		require.Contains(t, published.Body.String(), `"`+testMCPHostURL+`"`, document)
		require.NotContains(t, published.Body.String(), testMCPAppURL+`/mcp"`, document)
	}
}
