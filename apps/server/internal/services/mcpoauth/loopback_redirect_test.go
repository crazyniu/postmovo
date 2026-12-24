package mcpoauth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/openpost/backend/internal/services/apitokens"
	"github.com/openpost/backend/internal/services/workspaceaccess"
	"github.com/stretchr/testify/require"
)

// Claude Code publishes this metadata and listens on a port the system picks.
func TestMetadataClientsUseAnyLoopbackPort(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	db := newMCPOAuthTestDB(t)
	seedMCPOAuthUser(ctx, t, db)
	seedMCPOAuthWorkspace(ctx, t, db, "ws-1", "user-1")
	client := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"client_name":"Claude Code","redirect_uris":["http://localhost/callback","http://127.0.0.1/callback"],` +
			`"grant_types":["authorization_code","refresh_token"],"response_types":["code"],"token_endpoint_auth_method":"none"}`))
	}))
	t.Cleanup(client.Close)
	service := NewService(db, apitokens.NewService(db), "client-key")
	service.SetHTTPClient(client.Client())
	verifier := strings.Repeat("c", 43)
	authorize := func(redirectURI string) (*AuthorizationResult, error) {
		return service.CreateAuthorizationCode(ctx, AuthorizationRequest{
			Actor: workspaceaccess.ActorFacts{UserID: "user-1"}, UserID: "user-1", WorkspaceID: "ws-1",
			ResponseType: "code", ClientID: client.URL + "/client.json", RedirectURI: redirectURI, Scope: "mcp:full",
			CodeChallenge: pkceChallenge(verifier), CodeChallengeMethod: CodeChallengeMethodS256,
			Resource: "https://app.openpost.test/mcp", AcceptedResources: []string{"https://app.openpost.test/mcp"},
		})
	}

	created, err := authorize("http://127.0.0.1:53682/callback")
	require.NoError(t, err)
	require.True(t, strings.HasPrefix(created.RedirectURL, "http://127.0.0.1:53682/callback?"))
	exchanged, err := service.ExchangeCode(ctx, TokenRequest{
		GrantType: "authorization_code", Code: created.Code, RedirectURI: "http://127.0.0.1:53682/callback",
		ClientID: client.URL + "/client.json", CodeVerifier: verifier, Resource: "https://app.openpost.test/mcp",
	})
	require.NoError(t, err)
	require.NotEmpty(t, exchanged.AccessToken)

	_, err = authorize("http://localhost:8123/callback")
	require.NoError(t, err)

	for _, redirectURI := range []string{
		"http://127.0.0.1:53682/other",
		"http://127.0.0.1:53682/callback?next=x",
		"https://127.0.0.1:53682/callback",
		"https://evil.example:53682/callback",
	} {
		_, err := authorize(redirectURI)
		require.ErrorIs(t, err, ErrInvalidClient, redirectURI)
	}
}
