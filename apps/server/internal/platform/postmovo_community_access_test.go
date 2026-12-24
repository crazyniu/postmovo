package platform

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

// communityHome answers like the server a channel lives on: it finds a
// community only by a name with a host, and looks up other servers only for
// someone who is signed in.
func communityHome(t *testing.T, signedIn bool, moderates string) (base string, posts *int) {
	t.Helper()
	posts = new(int)
	routes := map[string]http.HandlerFunc{}
	for _, api := range []string{"/api/v3", "/api/alpha"} {
		restricted := map[string]string{"/api/v3": "posting_restricted_to_mods", "/api/alpha": "restricted_to_mods"}[api]
		routes["GET "+api+"/resolve_object"] = func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Query().Get("q") {
			case "!makers@" + r.Host:
				_, _ = w.Write([]byte(`{"community":{"community":{"id":2,"name":"makers","actor_id":"https://home.example/c/makers"}}}`))
			case "!news@" + r.Host:
				_, _ = w.Write([]byte(`{"community":{"community":{"id":3,"name":"news","actor_id":"https://home.example/c/news","` + restricted + `":true}}}`))
			default:
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write([]byte(`{"error":"couldnt_find_object"}`))
			}
		}
		routes["GET "+api+"/site"] = func(w http.ResponseWriter, _ *http.Request) {
			if !signedIn {
				_, _ = w.Write([]byte(`{"my_user":null}`))
				return
			}
			_, _ = w.Write([]byte(`{"my_user":{"moderates":[` + moderates + `]}}`))
		}
		routes["GET "+api+"/community/list"] = answer(`{"communities":[{"community":{"id":3,"name":"news","title":"News","actor_id":"https://home.example/c/news","` + restricted + `":true}}]}`)
		routes["POST "+api+"/post"] = func(w http.ResponseWriter, _ *http.Request) {
			*posts++
			_, _ = w.Write([]byte(`{"post_view":{"post":{"id":100}}}`))
		}
	}
	return networkServer(t, routes), posts
}

//nolint:paralleltest // Swaps the package HTTP client.
func TestCommunityIsFoundByTheNamePeopleUse(t *testing.T) {
	for _, test := range []struct {
		name, community, moderates string
		signedOut                  bool
		status                     int
		code                       string
	}{
		{name: "a name alone is a community of the channel's own server", community: "makers"},
		{name: "a handle without its server", community: "!makers"},
		{name: "a community nobody knows", community: "nobody", status: http.StatusUnprocessableEntity, code: communityUnknownCode},
		{name: "a text that names no community", community: "my best community", status: http.StatusUnprocessableEntity, code: communityUnknownCode},
		{name: "a signed-out channel does not blame the community", community: "!selfhosted@remote.example", signedOut: true, status: http.StatusUnauthorized, code: "signed_out"},
		{name: "a community for moderators", community: "news", status: http.StatusUnprocessableEntity, code: communityModeratorsOnlyCode},
		{name: "its own moderator", community: "news", moderates: `{"community":{"id":3}}`},
		{name: "a moderator of another one", community: "news", moderates: `{"community":{"id":2}}`, status: http.StatusUnprocessableEntity, code: communityModeratorsOnlyCode},
	} {
		base, posts := communityHome(t, !test.signedOut, test.moderates)
		settings := map[string]any{"community": test.community, "title": "Title"}
		for _, adapter := range []Adapter{NewLemmyAdapter(base), NewPieFedAdapter(base)} {
			*posts = 0
			checked := adapter.(PublishingTargetValidator).ValidatePublishingTarget(t.Context(), "jwt", "5", settings)
			_, err := adapter.Publish(t.Context(), "jwt", "5", &PublishRequest{Title: "Title", Content: "Text", Settings: settings})
			if test.code == "" {
				require.NoError(t, checked, test.name)
				require.NoError(t, err, test.name)
				require.Equal(t, 1, *posts, test.name)
				continue
			}
			require.Zero(t, *posts, test.name)
			for _, failure := range []error{checked, err} {
				var refused *HTTPError
				require.ErrorAs(t, failure, &refused, test.name)
				require.Equal(t, test.status, refused.StatusCode, test.name)
				require.Equal(t, test.code, refused.Code, test.name)
			}
		}
	}
}

//nolint:paralleltest // Swaps the package HTTP client.
func TestModeratorsAreOfferedTheirOwnCommunity(t *testing.T) {
	for moderates, want := range map[string][]DestinationOption{
		"":                       nil,
		`{"community":{"id":3}}`: {{Value: "https://home.example/c/news", Label: "!news@home.example — News"}},
	} {
		base, _ := communityHome(t, true, moderates)
		for source, adapter := range map[string]PublishingOptionsProvider{"lemmy_communities": NewLemmyAdapter(base), "piefed_communities": NewPieFedAdapter(base)} {
			page, err := adapter.SearchPublishingOptions(t.Context(), "jwt", PublishingOptionsInput{Source: source})
			require.NoError(t, err)
			require.Equal(t, want, page.Options, source)
		}
	}
}
