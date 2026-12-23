package handlers

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/services/mastodonapps"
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
