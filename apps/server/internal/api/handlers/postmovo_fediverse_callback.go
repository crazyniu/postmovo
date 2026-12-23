package handlers

import "github.com/openpost/backend/internal/platform"

// PostMovo fork: Mastodon and Pixelfed sign-ins return to the app by
// themselves when OPENPOST_MASTODON_REDIRECT_URI names the callback, instead
// of showing a code to paste.

// acceptState reports whether a stored sign-in belongs to this callback.
// Pixelfed shares Mastodon's callback address, so its sign-ins arrive there.
func (input *OAuthCallbackInput) acceptState(statePlatform string) bool {
	if input.Platform == mastodonProvider && statePlatform == pixelfedProvider {
		input.Platform = pixelfedProvider
	}
	return statePlatform == input.Platform
}

// markRedirectSignIn tells clients which fediverse networks need no code.
func (h *OAuthHandler) markRedirectSignIn(infos []ProviderInfo) {
	if h.mastodonApps == nil || !h.mastodonApps.ReturnsToApp() {
		return
	}
	for index := range infos {
		if isCompatOAuthProvider(infos[index].Platform) {
			infos[index].AuthMode = platform.ConnectionModeOAuth
		}
	}
}
