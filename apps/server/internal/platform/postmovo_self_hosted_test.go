package platform

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// The composer sends the post's settings along with every request for options.
var composerContext = map[string]string{"value": `{"title":"Hello","nsfw":false}`}

//nolint:paralleltest // Swaps the package HTTP client.
func TestCommunityPickerOffersCommunitiesBeforeAnythingIsTyped(t *testing.T) {
	followed := `[{"community":{"id":2,"name":"makers","title":"Makers","actor_id":"https://home.example/c/makers","posting_restricted_to_mods":false}}]`
	var asked []url.Values
	list := func(w http.ResponseWriter, r *http.Request) {
		asked = append(asked, r.URL.Query())
		communities := `[]`
		if r.URL.Query().Get("type_") == "Subscribed" {
			communities = followed
		}
		_, _ = w.Write([]byte(`{"communities":` + communities + `}`))
	}
	base := networkServer(t, map[string]http.HandlerFunc{
		"GET /api/v3/community/list":    list,
		"GET /api/alpha/community/list": list,
	})
	for name, adapter := range map[string]PublishingOptionsProvider{"lemmy": NewLemmyAdapter(base), "piefed": NewPieFedAdapter(base)} {
		followed, asked = `[{"community":{"id":2,"name":"makers","title":"Makers","actor_id":"https://home.example/c/makers"}}]`, nil
		page, err := adapter.SearchPublishingOptions(t.Context(), "jwt", PublishingOptionsInput{Source: name + "_communities", Context: composerContext, Limit: 25})
		require.NoError(t, err, name)
		require.Equal(t, []DestinationOption{{Value: "https://home.example/c/makers", Label: "!makers@home.example — Makers"}}, page.Options, name)
		require.Len(t, asked, 1, name)

		followed, asked = `[]`, nil
		page, err = adapter.SearchPublishingOptions(t.Context(), "jwt", PublishingOptionsInput{Source: name + "_communities", Context: composerContext})
		require.NoError(t, err, name)
		require.Empty(t, page.Options, name)
		require.Len(t, asked, 2, name)
		require.Equal(t, "Local", asked[1].Get("type_"), "without followed communities the server's own are offered")
	}
}

//nolint:paralleltest // Swaps the package HTTP client.
func TestCommunityPickerTakesAPastedAddress(t *testing.T) {
	community := func(name string, restricted string) string {
		return `{"community":{"community":{"id":7,"name":"` + name + `","title":"Selfhosted","actor_id":"https://remote.example/c/` + name + `","posting_restricted_to_mods":` + restricted + `}}}`
	}
	searches := 0
	base := networkServer(t, map[string]http.HandlerFunc{
		"GET /api/v3/resolve_object": func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Query().Get("q") {
			case "!selfhosted@remote.example":
				_, _ = w.Write([]byte(community("selfhosted", "false")))
			case "!news@remote.example":
				_, _ = w.Write([]byte(community("news", "true")))
			default:
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write([]byte(`{"error":"couldnt_find_object"}`))
			}
		},
		"GET /api/v3/site": answer(`{"my_user":{"moderates":[]}}`),
		"GET /api/v3/search": func(w http.ResponseWriter, _ *http.Request) {
			searches++
			_, _ = w.Write([]byte(`{"communities":[]}`))
		},
	})
	adapter := NewLemmyAdapter(base)
	for _, address := range []string{"!selfhosted@remote.example", "https://remote.example/c/selfhosted"} {
		page, err := adapter.SearchPublishingOptions(t.Context(), "jwt", PublishingOptionsInput{Source: "lemmy_communities", Search: address})
		require.NoError(t, err, address)
		require.Len(t, page.Options, 1, address)
		require.Equal(t, "https://remote.example/c/selfhosted", page.Options[0].Value, address)
	}
	require.Zero(t, searches)
	page, err := adapter.SearchPublishingOptions(t.Context(), "jwt", PublishingOptionsInput{Source: "lemmy_communities", Search: "!news@remote.example"})
	require.NoError(t, err)
	require.Empty(t, page.Options, "a community that only takes posts from moderators is not offered")
	page, err = adapter.SearchPublishingOptions(t.Context(), "jwt", PublishingOptionsInput{Source: "lemmy_communities", Search: "!nobody@remote.example"})
	require.NoError(t, err)
	require.Empty(t, page.Options)
	require.Equal(t, 1, searches)
}

//nolint:paralleltest // Swaps the package HTTP client.
func TestCommunityLanguagesComeWithNames(t *testing.T) {
	languages := `[{"id":0,"code":"und","name":"Undetermined"},{"id":37,"code":"en","name":"English"},{"id":182,"code":"zh","name":"中文"}]`
	base := networkServer(t, map[string]http.HandlerFunc{
		"GET /api/v3/site":    answer(`{"version":"0.19.11","all_languages":` + languages + `}`),
		"GET /api/alpha/site": answer(`{"version":"1.2.0","site":{"all_languages":` + languages + `}}`),
	})
	for name, adapter := range map[string]PublishingOptionsProvider{"lemmy": NewLemmyAdapter(base), "piefed": NewPieFedAdapter(base)} {
		page, err := adapter.SearchPublishingOptions(t.Context(), "jwt", PublishingOptionsInput{Source: name + "_languages", Context: composerContext})
		require.NoError(t, err, name)
		require.Equal(t, []DestinationOption{{Value: "37", Label: "English"}, {Value: "182", Label: "中文"}}, page.Options, name)
		page, err = adapter.SearchPublishingOptions(t.Context(), "jwt", PublishingOptionsInput{Source: name + "_languages", Search: "engl"})
		require.NoError(t, err, name)
		require.Equal(t, []DestinationOption{{Value: "37", Label: "English"}}, page.Options, name)
		page, err = adapter.SearchPublishingOptions(t.Context(), "jwt", PublishingOptionsInput{Source: name + "_languages", Locale: "zh-TW", Limit: 1})
		require.NoError(t, err, name)
		require.Equal(t, []DestinationOption{{Value: "182", Label: "中文"}, {Value: "37", Label: "English"}}, page.Options, name)
		require.Empty(t, page.NextCursor, name)
	}
}

//nolint:paralleltest // Swaps the package HTTP client.
func TestPeerTubeCategoriesIgnoreThePostsSettings(t *testing.T) {
	base := networkServer(t, map[string]http.HandlerFunc{
		"GET /api/v1/videos/categories": answer(`{"15":"Science & Technology","1":"Music"}`),
	})
	page, err := NewPeerTubeAdapter(base).SearchPublishingOptions(t.Context(), "token", PublishingOptionsInput{Source: "peertube_categories", Context: composerContext})
	require.NoError(t, err)
	require.Equal(t, []DestinationOption{{Value: "1", Label: "Music"}, {Value: "15", Label: "Science & Technology"}}, page.Options)
}

// wordpressSite answers like a WordPress install at www.example.com: REST
// calls at /wp-json with "pretty" permalinks, only at index.php with "plain".
func wordpressSite(t *testing.T, plain bool, posts *int) http.Handler {
	t.Helper()
	link := `<https://www.example.com/wp-json/>; rel="https://api.w.org/", <https://www.example.com/wp-json/wp/v2/pages/2>; rel="alternate"; title="JSON"; type="application/json"`
	if plain {
		link = `<https://www.example.com/index.php?rest_route=/>; rel="https://api.w.org/"`
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != "www.example.com" {
			if r.Header.Get("Authorization") != "" {
				t.Errorf("the password went to %s", r.Host)
			}
			http.Redirect(w, r, "https://www.example.com"+r.URL.RequestURI(), http.StatusMovedPermanently)
			return
		}
		route, pretty := strings.CutPrefix(r.URL.Path, "/wp-json")
		if plain {
			pretty, route = false, r.URL.Query().Get("rest_route")
		}
		if route == "" || pretty == plain {
			w.Header().Set("Link", link)
			_, _ = w.Write([]byte("<!doctype html><title>My site</title>"))
			return
		}
		switch r.Method + " " + route {
		case "GET /wp/v2/types/post":
			_, _ = w.Write([]byte(`{"slug":"post"}`))
		case "GET /wp/v2/users/me":
			if r.URL.Query().Get("context") != "edit" {
				t.Errorf("unexpected query %q", r.URL.RawQuery)
			}
			_, _ = w.Write([]byte(`{"id":3,"name":"Ana","capabilities":{"publish_posts":true}}`))
		case "POST /wp/v2/posts":
			*posts++
			_, _ = w.Write([]byte(`{"id":90,"link":"https://www.example.com/?p=90"}`))
		default:
			t.Errorf("unexpected call %s %s", r.Method, route)
		}
	})
}

//nolint:paralleltest // Swaps the package HTTP client.
func TestWordPressFindsTheSiteAndItsAPI(t *testing.T) {
	for name, plain := range map[string]bool{"pretty permalinks": false, "plain permalinks": true} {
		t.Run(name, func(t *testing.T) {
			posts := 0
			server := httptest.NewTLSServer(wordpressSite(t, plain, &posts))
			defer server.Close()
			client := server.Client()
			transport, ok := client.Transport.(*http.Transport)
			require.True(t, ok)
			transport.DialContext = dialTestServer(server)
			transport.TLSClientConfig.ServerName = "example.com"
			client.CheckRedirect = newDefaultHTTPClient().CheckRedirect
			useTestHTTPClient(t, client)

			connection, err := NewWordPressAdapter("").ConnectWithCredentials(t.Context(), map[string]string{"site_url": "example.com/hello-world/", "username": "ana", "application_password": "abcd efgh"})
			require.NoError(t, err)
			require.Equal(t, "https://www.example.com", connection.InstanceURL, "people leave out www and paste a page's address")

			result, err := NewWordPressAdapter(connection.InstanceURL).Publish(t.Context(), connection.Token.AccessToken, "", &PublishRequest{Title: "Hello", Content: "Text"})
			require.NoError(t, err)
			require.Equal(t, "https://www.example.com/?p=90", result.ExternalURL)
			require.Equal(t, 1, posts, "a post must reach the site only once")
		})
	}
}

//nolint:paralleltest // Swaps the package HTTP client.
func TestWordPressDoesNotSendThePasswordToAnotherSite(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" {
			t.Errorf("the password went to %s", r.Host)
		}
		if r.Host == "old.example.com" {
			http.Redirect(w, r, "https://new.example.com/", http.StatusFound)
			return
		}
		_, _ = w.Write([]byte("<!doctype html>"))
	}))
	defer server.Close()
	client := server.Client()
	transport, ok := client.Transport.(*http.Transport)
	require.True(t, ok)
	transport.DialContext = dialTestServer(server)
	transport.TLSClientConfig.ServerName = "example.com"
	useTestHTTPClient(t, client)

	_, err := NewWordPressAdapter("").ConnectWithCredentials(t.Context(), map[string]string{"site_url": "old.example.com", "username": "ana", "application_password": "abcd efgh"})
	var known *CredentialError
	require.ErrorAs(t, err, &known)
	require.Equal(t, "This address leads to new.example.com. Enter that address if it is your site.", known.Message)
}
