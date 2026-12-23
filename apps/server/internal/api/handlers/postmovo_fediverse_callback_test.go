package handlers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/platform"
	"github.com/openpost/backend/internal/services/crypto"
	"github.com/openpost/backend/internal/services/mastodonapps"
	"github.com/openpost/backend/internal/testdb"
)

func TestPixelfedSignInsArriveAtMastodonsCallback(t *testing.T) {
	t.Parallel()
	input := &OAuthCallbackInput{Platform: "mastodon"}
	require.True(t, input.acceptState("pixelfed"))
	require.Equal(t, "pixelfed", input.Platform, "the account connects as the network it signed in to")

	require.True(t, (&OAuthCallbackInput{Platform: "mastodon"}).acceptState("mastodon"))
	require.False(t, (&OAuthCallbackInput{Platform: "pixelfed"}).acceptState("mastodon"))
	require.False(t, (&OAuthCallbackInput{Platform: "threads"}).acceptState("pixelfed"))
}

func TestFediverseSignInNeedsACodeOnlyWithoutACallback(t *testing.T) {
	t.Parallel()
	modes := func(redirectURI string) []string {
		handler := &OAuthHandler{mastodonApps: mastodonapps.NewService(nil, nil, mastodonapps.Options{RedirectURI: redirectURI})}
		infos := []ProviderInfo{dynamicCompatInfo("mastodon"), dynamicCompatInfo("pixelfed"), {Platform: "bluesky", AuthMode: "app_password"}}
		handler.markRedirectSignIn(infos)
		return []string{infos[0].AuthMode, infos[1].AuthMode, infos[2].AuthMode}
	}
	require.Equal(t, []string{"oauth_oob", "oauth_oob", "app_password"}, modes(""))
	require.Equal(t, []string{"oauth", "oauth", "app_password"}, modes("https://app.example.com/api/v1/accounts/mastodon/callback"))
}

func TestFediverseSignInUsesTodaysReturnAddress(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	registered := []string{}
	instance := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Error(err)
		}
		registered = append(registered, r.Form.Get("redirect_uris"))
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"client_id":"client","client_secret":"secret"}`))
	}))
	defer instance.Close()

	const code, callback = "urn:ietf:wg:oauth:2.0:oob", "https://app.example.com/api/v1/accounts/mastodon/callback"
	db, encryptor := testdb.New(t), crypto.NewTokenEncryptor("0123456789abcdef0123456789abcdef")
	service := func(redirectURI string) *mastodonapps.Service {
		return mastodonapps.NewService(db, encryptor, mastodonapps.Options{
			RedirectURI: redirectURI,
			HTTPClient:  instance.Client(),
			Validator:   func(context.Context, *url.URL) error { return nil },
		})
	}
	before, _, err := service(code).AdapterForInstance(ctx, mastodonProvider, instance.URL)
	require.NoError(t, err)

	// A restart loads the app as it was registered, then the setting names a callback.
	handler := &OAuthHandler{
		providers:    map[string]platform.Adapter{"mastodon:" + instance.URL: before},
		mastodonApps: service(callback),
	}
	for range 2 {
		adapter, instanceURL, err := handler.authURLProvider(ctx, &GetAuthURLInput{Platform: mastodonProvider, ServerName: instance.URL})
		require.NoError(t, err)
		require.Equal(t, instance.URL, instanceURL)
		signIn, _ := adapter.GenerateAuthURL("state")
		address, err := url.Parse(signIn)
		require.NoError(t, err)
		require.Equal(t, callback, address.Query().Get("redirect_uri"))
	}
	require.Equal(t, []string{code, callback}, registered, "the instance is asked once per return address")
}
