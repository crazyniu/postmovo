package mcpoauth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/openpost/backend/internal/services/apitokens"
	"github.com/stretchr/testify/require"
)

// The consent screen names the client by its published name and refuses the
// clients authorization would refuse.
func TestPreviewNamesTheClientAndWhereItReturns(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	db := newMCPOAuthTestDB(t)
	client := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"client_name":"Claude Code","redirect_uris":["http://localhost/callback","http://127.0.0.1/callback"],` +
			`"grant_types":["authorization_code"],"response_types":["code"],"token_endpoint_auth_method":"none"}`))
	}))
	t.Cleanup(client.Close)
	service := NewService(db, apitokens.NewService(db), "client-key")
	service.SetHTTPClient(client.Client())

	preview, err := service.PreviewClient(ctx, client.URL+"/client.json", "http://127.0.0.1:53682/callback", "mcp:full")
	require.NoError(t, err)
	require.Equal(t, ClientPreview{Name: "Claude Code", RedirectHost: "127.0.0.1", Local: true}, preview)

	_, err = service.PreviewClient(ctx, client.URL+"/client.json", "https://evil.example/callback", "mcp:full")
	require.ErrorIs(t, err, ErrInvalidClient)
}
