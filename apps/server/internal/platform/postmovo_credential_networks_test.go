package platform

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/stretchr/testify/require"
)

func useTestHTTPClient(t *testing.T, client *http.Client) {
	t.Helper()
	original := httpClient
	t.Cleanup(func() { httpClient = original })
	httpClient = client
}

func dialTestServer(server *httptest.Server) func(context.Context, string, string) (net.Conn, error) {
	return func(ctx context.Context, network, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, network, server.Listener.Addr().String())
	}
}

func decodeJSONBody(t *testing.T, r *http.Request) map[string]any {
	t.Helper()
	var body map[string]any
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		t.Errorf("request body: %v", err)
	}
	return body
}

func TestNormalizeSiteURL(t *testing.T) {
	t.Parallel()
	for input, want := range map[string]string{
		"example.com":                           "https://example.com",
		"\thttps://Example.com/\n":              "https://example.com",
		"https://example.com/blog/":             "https://example.com/blog",
		"https://example.com/blog/wp-admin/x":   "https://example.com/blog",
		"https://example.com:8443/wp-login.php": "https://example.com:8443",
	} {
		got, err := normalizeSiteURL(input, "/wp-admin", "/wp-login.php")
		require.NoError(t, err, input)
		require.Equal(t, want, got, input)
	}
	for _, input := range []string{"", "localhost", "http://example.com", "ftp://example.com", "https://"} {
		_, err := normalizeSiteURL(input)
		var known *CredentialError
		require.ErrorAs(t, err, &known, input)
	}
}

//nolint:paralleltest // Swaps the package HTTP client.
func TestWordPressConnectsPublishesAndDeletes(t *testing.T) {
	wantAuth := "Basic " + base64.StdEncoding.EncodeToString([]byte("ana:abcd efgh"))
	var post map[string]any
	var createdTag, deleted string
	mux := http.NewServeMux()
	mux.HandleFunc("GET /blog/wp-json/wp/v2/users/me", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != wantAuth {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		_, _ = w.Write([]byte(`{"id":3,"name":"Ana","username":"ana","avatar_urls":{"96":"https://example.com/a.png"},"capabilities":{"publish_posts":true}}`))
	})
	mux.HandleFunc("GET /blog/wp-json/wp/v2/categories", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`[{"id":7,"name":"News &amp; notes"}]`))
	})
	mux.HandleFunc("GET /blog/wp-json/wp/v2/tags", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("search") == "launch" {
			_, _ = w.Write([]byte(`[{"id":20,"name":"Launch day"},{"id":21,"name":"Launch"}]`))
			return
		}
		_, _ = w.Write([]byte(`[]`))
	})
	mux.HandleFunc("POST /blog/wp-json/wp/v2/tags", func(w http.ResponseWriter, r *http.Request) {
		createdTag, _ = decodeJSONBody(t, r)["name"].(string)
		_, _ = w.Write([]byte(`{"id":22,"name":"fresh"}`))
	})
	mux.HandleFunc("POST /blog/wp-json/wp/v2/media", func(w http.ResponseWriter, r *http.Request) {
		data, _ := io.ReadAll(r.Body)
		if string(data) != "picture" || r.Header.Get("Content-Type") != "image/png" || !strings.Contains(r.Header.Get("Content-Disposition"), ".png") {
			t.Errorf("unexpected upload %q %v", data, r.Header)
		}
		_, _ = w.Write([]byte(`{"id":55,"source_url":"https://example.com/p.png"}`))
	})
	mux.HandleFunc("POST /blog/wp-json/wp/v2/posts", func(w http.ResponseWriter, r *http.Request) {
		post = decodeJSONBody(t, r)
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"id":90,"link":"https://example.com/blog/hello"}`))
	})
	mux.HandleFunc("DELETE /blog/wp-json/wp/v2/posts/{id}", func(w http.ResponseWriter, r *http.Request) {
		deleted = r.PathValue("id")
		_, _ = w.Write([]byte(`{"id":90,"status":"trash"}`))
	})
	server := httptest.NewTLSServer(mux)
	defer server.Close()
	client := server.Client()
	transport, ok := client.Transport.(*http.Transport)
	require.True(t, ok)
	transport.DialContext = dialTestServer(server)
	transport.TLSClientConfig.ServerName = "example.com"
	useTestHTTPClient(t, client)

	template := NewWordPressAdapter("")
	connection, err := template.ConnectWithCredentials(t.Context(), map[string]string{"site_url": "example.com/blog/wp-admin/", "username": "ana", "application_password": "abcd efgh"})
	require.NoError(t, err)
	require.Equal(t, "https://example.com/blog", connection.InstanceURL)
	require.Equal(t, "example.com/blog:3", connection.Profile.ID)
	require.Equal(t, "example.com/blog", connection.Profile.Username)

	_, err = template.ConnectWithCredentials(t.Context(), map[string]string{"site_url": "example.com/blog", "username": "ana", "application_password": "wrong"})
	var known *CredentialError
	require.ErrorAs(t, err, &known)
	require.NotContains(t, known.Message, "wrong")

	built, ok := NewInstanceAdapter("wordpress", connection.InstanceURL)
	require.True(t, ok)
	site, ok := built.(*WordPressAdapter)
	require.True(t, ok)
	token := connection.Token.AccessToken
	options, err := site.ListDestinationOptions(t.Context(), token, DestinationOptionsInput{})
	require.NoError(t, err)
	require.Equal(t, []DestinationOption{{Value: "7", Label: "News & notes"}}, options["wordpress_categories"])

	media, err := site.UploadMedia(t.Context(), token, "", "image/png", strings.NewReader("picture"))
	require.NoError(t, err)
	var boundary, checkpoint bool
	request := &PublishRequest{
		Content: "**Hello**\nsecond line\n\n<script>alert(1)</script>", Title: "First post",
		PlatformMediaIDs: []string{media, media}, MediaAltTexts: []string{"", `a "quoted" alt`},
		Media:    []MediaItem{{MimeType: "image/png"}, {MimeType: "image/png"}},
		Settings: map[string]interface{}{"category": "7", "tags": []interface{}{"#launch", "fresh"}, "status": "draft"},
	}
	request.SetWriteFence(func(PublishResult) error { boundary = true; return nil }, func(PublishResult) error { checkpoint = true; return nil })
	result, err := site.Publish(t.Context(), token, "", request)
	require.NoError(t, err)
	require.True(t, boundary && checkpoint)
	require.Equal(t, "90", result.ExternalID)
	require.Equal(t, "https://example.com/blog/hello", result.ExternalURL)
	require.Equal(t, "First post", post["title"])
	require.Equal(t, "draft", post["status"])
	require.InDelta(t, 55, post["featured_media"], 0)
	require.Equal(t, []any{7.0}, post["categories"])
	require.Equal(t, []any{21.0, 22.0}, post["tags"], "an existing tag is reused by its exact name")
	require.Equal(t, "fresh", createdTag)
	content, _ := post["content"].(string)
	require.Contains(t, content, "<strong>Hello</strong><br>\nsecond line")
	require.NotContains(t, content, "<script>")
	require.Equal(t, 1, strings.Count(content, "<img "), "the featured picture is not repeated in the text")
	require.Contains(t, content, `alt="a &#34;quoted&#34; alt"`)

	require.NoError(t, site.DeletePublishedPost(t.Context(), token, "", "90"))
	require.Equal(t, "90", deleted)
	require.Equal(t, "wordpress:https://example.com/blog", AccountProviderKey("wordpress", "https://example.com/blog/", ""))
}

//nolint:paralleltest // Swaps the package HTTP client.
func TestDevToPublishesMarkdown(t *testing.T) {
	var article map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Api-Key") != "key" || r.Header.Get("User-Agent") == "" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		switch r.Method + " " + r.URL.Path {
		case "GET /users/me":
			_, _ = w.Write([]byte(`{"id":12,"username":"ana","name":"Ana","profile_image":"https://dev.to/a.png"}`))
		case "POST /articles":
			article, _ = decodeJSONBody(t, r)["article"].(map[string]any)
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"id":900,"url":"https://dev.to/ana/hello-1a"}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	useTestHTTPClient(t, server.Client())
	dev := NewDevToAdapter()
	dev.apiURL = server.URL

	connection, err := dev.ConnectWithCredentials(t.Context(), map[string]string{"api_key": " key "})
	require.NoError(t, err)
	require.Equal(t, "12", connection.Profile.ID)
	_, err = dev.ConnectWithCredentials(t.Context(), map[string]string{"api_key": "bad"})
	require.ErrorContains(t, err, "refused this API key")

	result, err := dev.Publish(t.Context(), "key", "", &PublishRequest{
		Content: "# Hello world\n\nText", Settings: map[string]interface{}{"tags": "web dev, #Go", "canonical_url": "https://example.com/a", "status": "draft"},
	})
	require.NoError(t, err)
	require.Equal(t, "900", result.ExternalID)
	require.Equal(t, "https://dev.to/ana/hello-1a", result.ExternalURL)
	require.Equal(t, "Hello world", article["title"], "the first line stands in for a missing title")
	require.Equal(t, []any{"webdev", "go"}, article["tags"])
	require.Equal(t, false, article["published"])
	require.Equal(t, "https://example.com/a", article["canonical_url"])

	article = nil
	_, err = dev.Publish(t.Context(), "key", "", &PublishRequest{Title: "T", Content: "Text", Settings: map[string]interface{}{"tags": "a,b,c,d,e"}})
	require.ErrorContains(t, err, "at most 4 tags")
	require.Nil(t, article)
}

//nolint:paralleltest // Swaps the package HTTP client.
func TestHashnodePublishesToTheChosenBlog(t *testing.T) {
	var input map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body := decodeJSONBody(t, r)
		query, _ := body["query"].(string)
		switch {
		case r.Header.Get("Authorization") != "Bearer token":
			_, _ = w.Write([]byte(`{"data":null,"errors":[{"message":"secret detail","extensions":{"code":"UNAUTHENTICATED"}}]}`))
		case strings.Contains(query, "publishPost"):
			variables, _ := body["variables"].(map[string]any)
			input, _ = variables["input"].(map[string]any)
			_, _ = w.Write([]byte(`{"data":{"publishPost":{"post":{"id":"p1","url":"https://ana.hashnode.dev/hello"}}}}`))
		default:
			_, _ = w.Write([]byte(`{"data":{"me":{"id":"u1","username":"ana","name":"Ana","publications":{"edges":[{"node":{"id":"b1","title":"Ana's blog"}}]}}}}`))
		}
	}))
	defer server.Close()
	useTestHTTPClient(t, server.Client())
	hashnode := NewHashnodeAdapter()
	hashnode.apiURL = server.URL

	connection, err := hashnode.ConnectWithCredentials(t.Context(), map[string]string{"access_token": "token"})
	require.NoError(t, err)
	require.Equal(t, "u1", connection.Profile.ID)
	_, err = hashnode.ConnectWithCredentials(t.Context(), map[string]string{"access_token": "bad"})
	require.ErrorContains(t, err, "refused this access token")
	require.NotContains(t, err.Error(), "secret detail")
	options, err := hashnode.ListDestinationOptions(t.Context(), "token", DestinationOptionsInput{})
	require.NoError(t, err)
	require.Equal(t, []DestinationOption{{Value: "b1", Label: "Ana's blog"}}, options["hashnode_publications"])

	result, err := hashnode.Publish(t.Context(), "token", "", &PublishRequest{Title: "Hello", Content: "Text", Settings: map[string]interface{}{"publication": "b1", "tags": []interface{}{"Web Dev"}}})
	require.NoError(t, err)
	require.Equal(t, "p1", result.ExternalID)
	require.Equal(t, "https://ana.hashnode.dev/hello", result.ExternalURL)
	require.Equal(t, "b1", input["publicationId"])
	require.Equal(t, []any{map[string]any{"slug": "web-dev", "name": "Web Dev"}}, input["tags"])
	_, err = hashnode.Publish(t.Context(), "token", "", &PublishRequest{Title: "Hello", Content: "Text"})
	require.ErrorContains(t, err, "choose the Hashnode blog")
}

//nolint:paralleltest // Swaps the package HTTP client.
func TestListmonkCreatesAndStartsACampaign(t *testing.T) {
	var campaign map[string]any
	var started bool
	refuseStart := false
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/lists", func(w http.ResponseWriter, r *http.Request) {
		if user, secret, ok := r.BasicAuth(); !ok || user != "api" || secret != "token" {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		_, _ = w.Write([]byte(`{"data":{"results":[{"id":4,"name":"Readers"}]}}`))
	})
	mux.HandleFunc("GET /api/templates", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"data":[{"id":1,"name":"Default","type":"campaign"},{"id":2,"name":"Receipt","type":"tx"}]}`))
	})
	mux.HandleFunc("POST /api/campaigns", func(w http.ResponseWriter, r *http.Request) {
		campaign = decodeJSONBody(t, r)
		_, _ = w.Write([]byte(`{"data":{"id":31,"name":"Hello"}}`))
	})
	mux.HandleFunc("PUT /api/campaigns/31/status", func(w http.ResponseWriter, r *http.Request) {
		if refuseStart {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		started = decodeJSONBody(t, r)["status"] == "running"
		_, _ = w.Write([]byte(`{"data":{"id":31}}`))
	})
	server := httptest.NewServer(mux)
	defer server.Close()
	useTestHTTPClient(t, server.Client())
	monk := NewListmonkAdapter(server.URL)
	token := base64.StdEncoding.EncodeToString([]byte("api:token"))

	options, err := monk.ListDestinationOptions(t.Context(), token, DestinationOptionsInput{})
	require.NoError(t, err)
	require.Equal(t, []DestinationOption{{Value: "4", Label: "Readers"}}, options["listmonk_lists"])
	require.Equal(t, []DestinationOption{{Value: "1", Label: "Default"}}, options["listmonk_templates"], "transactional templates cannot carry a campaign")

	request := &PublishRequest{Title: "Hello", Content: "Text", Settings: map[string]interface{}{"list": "4", "template": "1"}}
	result, err := monk.Publish(t.Context(), token, "", request)
	require.NoError(t, err)
	require.True(t, started)
	require.Equal(t, "31", result.ExternalID)
	require.Equal(t, []any{4.0}, campaign["lists"])
	require.Equal(t, "Hello", campaign["subject"])

	refuseStart = true
	result, err = monk.Publish(t.Context(), token, "", request)
	require.Error(t, err)
	require.Equal(t, "31", result.ProviderReference, "the saved campaign stays traceable")
	require.Equal(t, PublishRetryNever, result.RetrySafety)
	_, err = monk.Publish(t.Context(), token, "", &PublishRequest{Title: "Hello", Content: "Text"})
	require.ErrorContains(t, err, "choose the listmonk list")
}

func TestNIP19MatchesThePublishedExamples(t *testing.T) {
	t.Parallel()
	// Examples from https://github.com/nostr-protocol/nips/blob/master/19.md.
	require.Equal(t, "npub180cvv07tjdrrgpa0j7j7tmnyl2yr6yr7l8j4s3evf6u64th6gkwsyjh6w6", encodeNIP19("npub", "3bf0c63fcb93463407af97a5e5ee64fa883d107ef9e558472c4eb9aaaefa459d"))
	data, err := decodeNIP19("nsec1vl029mgpspedva04g90vltkh6fvh240zqtv9k0t9af8935ke9laqsnlfe5", "nsec")
	require.NoError(t, err)
	require.Equal(t, "67dea2ed018072d675f5415ecfaed7d2597555e202d85b3d65ea4e58d2d92ffa", hex.EncodeToString(data))
	_, err = decodeNIP19("nsec1vl029mgpspedva04g90vltkh6fvh240zqtv9k0t9af8935ke9laqsnlfe4", "nsec")
	require.Error(t, err)

	secret, err := nostrSecretHex(" NSEC1VL029MGPSPEDVA04G90VLTKH6FVH240ZQTV9K0T9AF8935KE9LAQSNLFE5 ")
	require.NoError(t, err)
	require.Equal(t, hex.EncodeToString(data), secret)
	_, err = nostrSecretHex("npub180cvv07tjdrrgpa0j7j7tmnyl2yr6yr7l8j4s3evf6u64th6gkwsyjh6w6")
	require.ErrorContains(t, err, "public key")
	for _, invalid := range []string{"", "abc", strings.Repeat("0", 64), strings.Repeat("f", 64)} {
		_, err = nostrSecretHex(invalid)
		require.Error(t, err, invalid)
	}
}

// The private key published as an example in the NIP-19 specification.
var nostrTestSecret, _ = nostrSecretHex("nsec1vl029mgpspedva04g90vltkh6fvh240zqtv9k0t9af8935ke9laqsnlfe5")

func nostrRelay(t *testing.T, received chan<- nostrEvent, accept bool, stored []nostrEvent) string {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer func() { _ = conn.CloseNow() }()
		_, data, err := conn.Read(r.Context())
		if err != nil {
			return
		}
		var message []json.RawMessage
		if err := json.Unmarshal(data, &message); err != nil {
			t.Errorf("relay message: %v", err)
			return
		}
		send := func(values ...any) {
			encoded, _ := json.Marshal(values)
			_ = conn.Write(r.Context(), websocket.MessageText, encoded)
		}
		if rawText(message[0]) == "REQ" {
			for _, event := range stored {
				send("EVENT", "profile", event)
			}
			send("EOSE", "profile")
		} else {
			var event nostrEvent
			_ = json.Unmarshal(message[1], &event)
			received <- event
			send("OK", event.ID, accept, "blocked: not on the list")
		}
		_, _, _ = conn.Read(r.Context())
	}))
	t.Cleanup(server.Close)
	return "ws" + strings.TrimPrefix(server.URL, "http")
}

//nolint:paralleltest // Swaps the package HTTP client.
func TestNostrSignsAndNeedsOnlyOneRelay(t *testing.T) {
	received := make(chan nostrEvent, 8)
	nostr := &NostrAdapter{relays: []string{nostrRelay(t, received, false, nil), nostrRelay(t, received, true, nil), "ws://127.0.0.1:1"}}
	useTestHTTPClient(t, &http.Client{})

	content := "Hi \"all\" <b>&\u2028next\\ \t#Launch, #launch"
	result, err := nostr.Publish(t.Context(), nostrTestSecret, "", &PublishRequest{
		Content: content, PlatformMediaIDs: []string{"https://media.example/a.png"}, Media: []MediaItem{{MimeType: "image/png"}}, MediaAltTexts: []string{"A cat"},
	})
	require.NoError(t, err)
	first, second := <-received, <-received
	require.Equal(t, first, second)
	require.True(t, first.valid(), "the ID and signature match what the relay received")
	require.Equal(t, nostrKindNote, first.Kind)
	require.Equal(t, content+"\n\nhttps://media.example/a.png", first.Content)
	require.Equal(t, [][]string{{"imeta", "url https://media.example/a.png", "m image/png", "alt A cat"}, {"t", "launch"}}, first.Tags)
	require.Equal(t, first.ID, result.ExternalID)
	require.True(t, strings.HasPrefix(result.ExternalURL, "https://njump.me/note1"))

	require.NoError(t, nostr.DeletePublishedPost(t.Context(), nostrTestSecret, "", first.ID))
	removal := <-received
	require.Equal(t, nostrKindDelete, removal.Kind)
	require.Equal(t, []string{"e", first.ID}, removal.Tags[0])

	refusing := &NostrAdapter{relays: []string{nostrRelay(t, received, false, nil)}}
	result, err = refusing.Publish(t.Context(), nostrTestSecret, "", &PublishRequest{Content: "Hello"})
	require.ErrorContains(t, err, "blocked")
	require.Equal(t, PublishSubmissionRejected, result.SubmissionState)

	silent := &NostrAdapter{relays: []string{"ws://127.0.0.1:1"}}
	result, err = silent.Publish(t.Context(), nostrTestSecret, "", &PublishRequest{Content: "Hello"})
	require.Error(t, err)
	require.NotEqual(t, PublishSubmissionRejected, result.SubmissionState, "without an answer the outcome stays open")
}

//nolint:paralleltest // Swaps the package HTTP client.
func TestNostrReadsTheNewestSignedProfile(t *testing.T) {
	profile := func(name string, at int64) nostrEvent {
		event, err := signNostrEvent(nostrTestSecret, nostrKindProfile, nil, `{"name":"`+name+`","picture":"https://example.com/a.png"}`, time.Unix(at, 0))
		require.NoError(t, err)
		return *event
	}
	forged := profile("mallory", 300)
	forged.Content = strings.Replace(forged.Content, "mallory", "eve", 1)
	useTestHTTPClient(t, &http.Client{})
	nostr := &NostrAdapter{relays: []string{nostrRelay(t, nil, true, []nostrEvent{profile("old", 100)}), nostrRelay(t, nil, true, []nostrEvent{profile("ana", 200), forged})}}
	connection, err := nostr.ConnectWithCredentials(t.Context(), map[string]string{"private_key": nostrTestSecret})
	require.NoError(t, err)
	require.Equal(t, "7e7e9c42a91bfef19fa929e5fda1b72e0ebc1a4c1141673e2794234d86addf4e", connection.Profile.ID)
	require.Equal(t, "ana", connection.Profile.Username)
	require.Equal(t, "https://example.com/a.png", connection.Profile.AvatarURL)

	unknown := &NostrAdapter{relays: []string{nostrRelay(t, nil, true, nil)}}
	bare, err := unknown.GetProfile(t.Context(), nostrTestSecret)
	require.NoError(t, err)
	require.Equal(t, "npub10elfcs4…jptg", bare.Username, "the short form of the published npub")
}

//nolint:paralleltest // Swaps the package HTTP client.
func TestNostrUploadProvesOwnership(t *testing.T) {
	digest := sha256.Sum256([]byte("picture"))
	hash := hex.EncodeToString(digest[:])
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := base64.StdEncoding.DecodeString(strings.TrimPrefix(r.Header.Get("Authorization"), "Nostr "))
		var event nostrEvent
		if json.Unmarshal(raw, &event) != nil || !event.valid() || event.Kind != nostrKindBlossomAuth || r.Method+r.URL.Path != "PUT/upload" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		require.Equal(t, []string{"x", hash}, event.Tags[1])
		_, _ = w.Write([]byte(`{"url":"https://media.example/` + hash + `.png","sha256":"` + hash + `"}`))
	}))
	defer server.Close()
	useTestHTTPClient(t, server.Client())
	nostr := &NostrAdapter{mediaHost: server.URL}
	address, err := nostr.UploadMedia(t.Context(), nostrTestSecret, "", "image/png", strings.NewReader("picture"))
	require.NoError(t, err)
	require.Equal(t, "https://media.example/"+hash+".png", address)
}
