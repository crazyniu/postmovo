package platform

import (
	"errors"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

// refuseWrite stops a request right before the write that must happen once.
var errWriteBoundary = errors.New("write boundary reached")

func refuseWrite(req *PublishRequest) *PublishRequest {
	req.SetWriteFence(func(PublishResult) error { return errWriteBoundary }, nil)
	return req
}

//nolint:paralleltest // Swaps the package HTTP client.
func TestCommunityPostsKeepWhatWasWrittenForThem(t *testing.T) {
	var lemmyPost, piefedPost map[string]any
	community := `{"community":{"community":{"id":42,"name":"selfhosted","title":"Selfhosted","actor_id":"https://remote.example/c/selfhosted"}}}`
	base := networkServer(t, map[string]http.HandlerFunc{
		"GET /api/v3/resolve_object":    answer(community),
		"GET /api/alpha/resolve_object": answer(community),
		"POST /api/v3/post": func(w http.ResponseWriter, r *http.Request) {
			lemmyPost = decodeJSONBody(t, r)
			_, _ = w.Write([]byte(`{"post_view":{"post":{"id":100,"ap_id":"https://remote.example/post/100"}}}`))
		},
		"POST /api/alpha/post": func(w http.ResponseWriter, r *http.Request) {
			piefedPost = decodeJSONBody(t, r)
			_, _ = w.Write([]byte(`{"post_view":{"post":{"id":100,"ap_id":"https://remote.example/post/100"}}}`))
		},
	})
	request := func() *PublishRequest {
		return &PublishRequest{
			Title: "Post title", Content: "Post text",
			PlatformMediaIDs: []string{"https://pictures.example/a.png"}, MediaAltTexts: []string{"A rack of servers"},
			Settings: map[string]any{"community": "!selfhosted@remote.example", "title": "Community title", "body": "Community text", "url": "https://example.com/guide"},
		}
	}
	for name, network := range map[string]struct {
		adapter Adapter
		title   string
		post    *map[string]any
	}{
		"lemmy":  {NewLemmyAdapter(base), "name", &lemmyPost},
		"piefed": {NewPieFedAdapter(base), "title", &piefedPost},
	} {
		_, err := network.adapter.Publish(t.Context(), "jwt", "5", request())
		require.NoError(t, err, name)
		post := *network.post
		require.Equal(t, "Community title", post[network.title], name)
		require.Equal(t, "https://pictures.example/a.png", post["url"], name)
		require.Equal(t, "Community text\n\nhttps://example.com/guide", post["body"], name)

		plain := request()
		plain.PlatformMediaIDs, plain.MediaAltTexts = nil, nil
		delete(plain.Settings, "title")
		delete(plain.Settings, "body")
		_, err = network.adapter.Publish(t.Context(), "jwt", "5", plain)
		require.NoError(t, err, name)
		post = *network.post
		require.Equal(t, "Post title", post[network.title], name)
		require.Equal(t, "Post text", post["body"], name)
		require.Equal(t, "https://example.com/guide", post["url"], name)
		require.NotContains(t, post, "alt_text", name)
	}
	_, err := NewLemmyAdapter(base).Publish(t.Context(), "jwt", "5", request())
	require.NoError(t, err)
	require.Equal(t, "A rack of servers", lemmyPost["alt_text"])
}

// A failed lookup must not look like a post that may already be out.
//
//nolint:paralleltest // Swaps the package HTTP client.
func TestLookupsRunBeforeTheWriteThatHappensOnce(t *testing.T) {
	base := networkServer(t, map[string]http.HandlerFunc{
		"GET /api/v3/resolve_object":    func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusBadGateway) },
		"GET /api/alpha/resolve_object": func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusBadGateway) },
		"GET /wp-json/wp/v2/tags":       func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusBadGateway) },
	})
	settings := map[string]any{"community": "!selfhosted@remote.example", "title": "Title", "tags": "launch"}
	for name, adapter := range map[string]Adapter{
		"lemmy": NewLemmyAdapter(base), "piefed": NewPieFedAdapter(base), "wordpress": &WordPressAdapter{siteURL: base},
	} {
		_, err := adapter.Publish(t.Context(), "token", "5", refuseWrite(&PublishRequest{Title: "Title", Content: "Text", Settings: settings}))
		var httpErr *HTTPError
		require.ErrorAs(t, err, &httpErr, name)
		require.NotErrorIs(t, err, errWriteBoundary, name)
	}
}

//nolint:paralleltest // Swaps the package HTTP client.
func TestWordPressDescribesTheFeaturedImage(t *testing.T) {
	var described map[string]any
	status := http.StatusOK
	posts := 0
	base := networkServer(t, map[string]http.HandlerFunc{
		"POST /wp-json/wp/v2/media/55": func(w http.ResponseWriter, r *http.Request) {
			described = decodeJSONBody(t, r)
			w.WriteHeader(status)
			_, _ = w.Write([]byte(`{}`))
		},
		"POST /wp-json/wp/v2/posts": func(w http.ResponseWriter, _ *http.Request) {
			posts++
			_, _ = w.Write([]byte(`{"id":90}`))
		},
	})
	wordpress := &WordPressAdapter{siteURL: base}
	request := &PublishRequest{Title: "Hello", Content: "Text", PlatformMediaIDs: []string{"55|https://example.com/p.png"}, MediaAltTexts: []string{" A red door "}}
	_, err := wordpress.Publish(t.Context(), "token", "", request)
	require.NoError(t, err)
	require.Equal(t, map[string]any{"alt_text": "A red door"}, described)
	status = http.StatusForbidden
	_, err = wordpress.Publish(t.Context(), "token", "", request)
	require.NoError(t, err, "a site that refuses the description still gets its post")
	require.Equal(t, 2, posts)
	status = http.StatusBadGateway
	_, err = wordpress.Publish(t.Context(), "token", "", refuseWrite(request))
	require.Error(t, err)
	require.NotErrorIs(t, err, errWriteBoundary)
}

//nolint:paralleltest // Swaps the package HTTP client.
func TestAClearRefusalIsNotAnUnknownOutcome(t *testing.T) {
	kickAnswer, hashnodeCode := `{"data":{"is_sent":false}}`, "BAD_USER_INPUT"
	base := networkServer(t, map[string]http.HandlerFunc{
		"POST /chat/messages": answer(`{"data":[{"message_id":"","is_sent":false,"drop_reason":{"code":"msg_duplicate"}}]}`),
		"POST /chat":          func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(kickAnswer)) },
		"POST /graphql": func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte(`{"data":null,"errors":[{"message":"secret detail","extensions":{"code":"` + hashnodeCode + `"}}]}`))
		},
	})
	twitch := NewTwitchAdapter("client", "secret", "https://app.example/callback")
	twitch.apiURL = base
	kick := NewKickAdapter("client", "secret", "https://app.example/callback")
	kick.apiURL = base
	hashnode := NewHashnodeAdapter()
	hashnode.apiURL = base + "/graphql"
	status := func(adapter Adapter, account string) int {
		_, err := adapter.Publish(t.Context(), "token", account, &PublishRequest{Title: "Title", Content: "Text", Settings: map[string]any{"publication": "b1"}})
		require.Error(t, err)
		require.NotContains(t, err.Error(), "secret detail")
		var httpErr *HTTPError
		if errors.As(err, &httpErr) {
			return httpErr.StatusCode
		}
		return 0
	}
	require.Equal(t, http.StatusUnprocessableEntity, status(twitch, "44"))
	require.Equal(t, http.StatusUnprocessableEntity, status(kick, "44"))
	require.Equal(t, http.StatusUnprocessableEntity, status(hashnode, ""))
	hashnodeCode = "UNAUTHENTICATED"
	require.Equal(t, http.StatusUnauthorized, status(hashnode, ""), "a revoked token asks for a new connection")

	// These answers don't say whether the post went out.
	hashnodeCode, kickAnswer = "INTERNAL_SERVER_ERROR", `<html>`
	require.Zero(t, status(hashnode, ""))
	require.Zero(t, status(kick, "44"))
	kickAnswer = `{"data":{}}`
	require.Zero(t, status(kick, "44"))
}

func TestTrimAddressKeepsItsOwnBrackets(t *testing.T) {
	t.Parallel()
	for given, want := range map[string]string{
		"https://en.wikipedia.org/wiki/Mercury_(planet)":   "https://en.wikipedia.org/wiki/Mercury_(planet)",
		"https://en.wikipedia.org/wiki/Mercury_(planet)).": "https://en.wikipedia.org/wiki/Mercury_(planet)",
		"https://example.com/a).":                          "https://example.com/a",
		"https://example.com/a?!":                          "https://example.com/a",
		"https://example.com":                              "https://example.com",
	} {
		require.Equal(t, want, trimAddress(given))
	}
}

func TestInstanceSignInAdviceNamesTheCause(t *testing.T) {
	t.Parallel()
	require.Contains(t, InstanceSignInAdvice(&HTTPError{StatusCode: http.StatusBadRequest}), "username or password")
	require.Contains(t, InstanceSignInAdvice(&HTTPError{StatusCode: http.StatusUnauthorized}), "username or password")
	require.Contains(t, InstanceSignInAdvice(&TransportError{Kind: TransportFailureTimeout}), "Could not reach")
}
