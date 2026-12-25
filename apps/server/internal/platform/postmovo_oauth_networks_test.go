package platform

import (
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func networkServer(t *testing.T, routes map[string]http.HandlerFunc) string {
	t.Helper()
	mux := http.NewServeMux()
	for pattern, handler := range routes {
		mux.HandleFunc(pattern, handler)
	}
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	useTestHTTPClient(t, server.Client())
	return server.URL
}

func answer(body string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(body)) }
}

//nolint:paralleltest // Swaps the package HTTP client.
func TestOAuthNetworksExchangeAndRefreshTokens(t *testing.T) {
	var form url.Values
	base := networkServer(t, map[string]http.HandlerFunc{
		"POST /token": func(w http.ResponseWriter, r *http.Request) {
			_ = r.ParseForm()
			form = r.PostForm
			// Kick documents expires_in as text and Twitch the scope as a list.
			_, _ = w.Write([]byte(`{"access_token":"a1","refresh_token":"r1","expires_in":"3600","scope":["chat:write","user:read"]}`))
		},
	})
	kick := NewKickAdapter("client", "app-secret", "https://app.example/callback")
	kick.tokenURL = base + "/token"

	plain, _ := kick.GenerateAuthURL("state")
	require.Empty(t, plain, "Kick refuses a sign-in without PKCE")
	signIn, err := url.Parse(kick.PKCEAuthorizationURL("state", "dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk"))
	require.NoError(t, err)
	require.Equal(t, "id.kick.com", signIn.Host)
	// The verifier and challenge of RFC 7636, appendix B.
	require.Equal(t, "E9Melhoa2OwvFrEMTJguCHaoeK1t8URWbuGJSstw-cM", signIn.Query().Get("code_challenge"))
	require.Equal(t, "S256", signIn.Query().Get("code_challenge_method"))
	require.Contains(t, signIn.Query().Get("scope"), "chat:write")

	_, err = kick.ExchangeCode(t.Context(), "code", nil)
	require.ErrorContains(t, err, "PKCE")
	token, err := kick.ExchangeCode(t.Context(), "code", map[string]string{"code_verifier": "verifier"})
	require.NoError(t, err)
	require.Equal(t, "verifier", form.Get("code_verifier"))
	require.Equal(t, "https://app.example/callback", form.Get("redirect_uri"))
	require.Equal(t, 3600, token.ExpiresIn)
	require.Equal(t, "chat:write user:read", token.Extra["scope"])

	refreshed, err := kick.RefreshToken(t.Context(), RefreshTokenInput{RefreshToken: "r0"})
	require.NoError(t, err)
	require.Equal(t, "refresh_token", form.Get("grant_type"))
	require.Equal(t, "r0", form.Get("refresh_token"))
	require.Equal(t, "r1", refreshed.RefreshToken)
}

//nolint:paralleltest // Swaps the package HTTP client.
func TestTwitchSendsMessagesAndAnnouncements(t *testing.T) {
	var sent, announced map[string]any
	var announcedFor, deleted url.Values
	drop := false
	base := networkServer(t, map[string]http.HandlerFunc{
		"GET /users": func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Client-Id") != "client" || r.Header.Get("Authorization") != "Bearer token" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			_, _ = w.Write([]byte(`{"data":[{"id":"44","login":"ana","display_name":"Ana","profile_image_url":"https://example.com/a.png"}]}`))
		},
		"POST /chat/messages": func(w http.ResponseWriter, r *http.Request) {
			sent = decodeJSONBody(t, r)
			if drop {
				_, _ = w.Write([]byte(`{"data":[{"message_id":"","is_sent":false,"drop_reason":{"code":"automod_held"}}]}`))
				return
			}
			_, _ = w.Write([]byte(`{"data":[{"message_id":"m-1","is_sent":true}]}`))
		},
		"POST /chat/announcements": func(w http.ResponseWriter, r *http.Request) {
			announced, announcedFor = decodeJSONBody(t, r), r.URL.Query()
			w.WriteHeader(http.StatusNoContent)
		},
		"DELETE /moderation/chat": func(w http.ResponseWriter, r *http.Request) {
			deleted = r.URL.Query()
			w.WriteHeader(http.StatusNoContent)
		},
	})
	twitch := NewTwitchAdapter("client", "app-secret", "https://app.example/callback")
	twitch.apiURL = base

	profile, err := twitch.GetProfile(t.Context(), "token")
	require.NoError(t, err)
	require.Equal(t, "44", profile.ID)
	require.Equal(t, "Ana", profile.DisplayName)

	result, err := twitch.Publish(t.Context(), "token", "44", &PublishRequest{Content: "Live now!\n\nCome by"})
	require.NoError(t, err)
	require.Equal(t, "m-1", result.ExternalID)
	require.Equal(t, map[string]any{"broadcaster_id": "44", "sender_id": "44", "message": "Live now! Come by"}, sent)
	require.NoError(t, twitch.DeletePublishedPost(t.Context(), "token", "44", result.ExternalID))
	require.Equal(t, "m-1", deleted.Get("message_id"))

	result, err = twitch.Publish(t.Context(), "token", "44", &PublishRequest{
		Content: "Live now", OperationID: "op-7",
		Settings: map[string]any{"message_type": "announcement", "announcement_color": "purple"},
	})
	require.NoError(t, err)
	require.Equal(t, map[string]any{"message": "Live now", "color": "purple"}, announced)
	require.Equal(t, "44", announcedFor.Get("moderator_id"))
	require.ErrorIs(t, twitch.DeletePublishedPost(t.Context(), "token", "44", result.ExternalID), ErrPostDeleteUnsupported)

	drop = true
	_, err = twitch.Publish(t.Context(), "token", "44", &PublishRequest{Content: "Hello"})
	require.ErrorContains(t, err, "automod_held")
	_, err = twitch.Publish(t.Context(), "token", "44", &PublishRequest{Content: strings.Repeat("a", 501)})
	require.ErrorContains(t, err, "500")
	_, err = twitch.Publish(t.Context(), "token", "44", &PublishRequest{Content: "Hello", Media: []MediaItem{{}}})
	require.ErrorContains(t, err, "text only")
}

//nolint:paralleltest // Swaps the package HTTP client.
func TestKickPostsToTheConnectedChannel(t *testing.T) {
	var sent map[string]any
	deleted := ""
	base := networkServer(t, map[string]http.HandlerFunc{
		"GET /users": answer(`{"data":[{"user_id":123,"name":"Ana","profile_picture":"https://example.com/a.webp"}]}`),
		"POST /chat": func(w http.ResponseWriter, r *http.Request) {
			sent = decodeJSONBody(t, r)
			_, _ = w.Write([]byte(`{"data":{"is_sent":true,"message_id":"828f83bb"}}`))
		},
		"DELETE /chat/{id}": func(w http.ResponseWriter, r *http.Request) {
			deleted = r.PathValue("id")
			w.WriteHeader(http.StatusNotFound)
		},
	})
	kick := NewKickAdapter("client", "app-secret", "https://app.example/callback")
	kick.apiURL = base
	profile, err := kick.GetProfile(t.Context(), "token")
	require.NoError(t, err)
	require.Equal(t, "123", profile.ID)
	result, err := kick.Publish(t.Context(), "token", profile.ID, &PublishRequest{Content: "Live now"})
	require.NoError(t, err)
	require.Equal(t, "828f83bb", result.ExternalID)
	require.Equal(t, map[string]any{"type": "user", "broadcaster_user_id": float64(123), "content": "Live now"}, sent)
	require.NoError(t, kick.DeletePublishedPost(t.Context(), "token", "", result.ExternalID), "a message Kick no longer has is deleted")
	require.Equal(t, "828f83bb", deleted)
}

//nolint:paralleltest // Swaps the package HTTP client.
func TestTumblrPostsBlocksAndFiles(t *testing.T) {
	var post map[string]any
	files := map[string]string{}
	deleted := ""
	create := func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
			post = decodeJSONBody(t, r)
		} else {
			form, err := r.MultipartReader()
			if err != nil {
				t.Errorf("form: %v", err)
				return
			}
			for part, err := form.NextPart(); err == nil; part, err = form.NextPart() {
				data, _ := io.ReadAll(part)
				if part.FormName() == "json" {
					post = map[string]any{}
					_ = json.Unmarshal(data, &post)
					continue
				}
				files[part.FormName()] = part.Header.Get("Content-Type") + " " + string(data)
			}
		}
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"meta":{"status":201},"response":{"id":"1234567891234567"}}`))
	}
	base := networkServer(t, map[string]http.HandlerFunc{
		"GET /user/info":              answer(`{"response":{"user":{"name":"ana","blogs":[{"name":"side","title":"Side"},{"name":"ana","title":"Ana's blog","primary":true,"avatar":[{"url":"https://example.com/a.png"}]}]}}}`),
		"POST /blog/ana/posts":        create,
		"POST /blog/side/posts":       create,
		"POST /blog/side/post/delete": func(_ http.ResponseWriter, r *http.Request) { deleted = r.FormValue("id") },
	})
	tumblr := NewTumblrAdapter("client", "app-secret", "https://app.example/callback")
	tumblr.apiURL = base

	profile, err := tumblr.GetProfile(t.Context(), "token")
	require.NoError(t, err)
	require.Equal(t, "ana", profile.ID, "the primary blog names the connection")
	require.Equal(t, "https://example.com/a.png", profile.AvatarURL)
	options, err := tumblr.ListDestinationOptions(t.Context(), "token", DestinationOptionsInput{})
	require.NoError(t, err)
	require.Equal(t, []DestinationOption{{Value: "side", Label: "Side"}, {Value: "ana", Label: "Ana's blog"}}, options["tumblr_blogs"])

	result, err := tumblr.Publish(t.Context(), "token", "ana", &PublishRequest{
		Content: "🌳 see https://example.com/x.\n\nSecond", Settings: map[string]any{"title": "News", "tags": "launch, indie dev"},
	})
	require.NoError(t, err)
	require.Equal(t, "ana:1234567891234567", result.ExternalID)
	require.Equal(t, "https://www.tumblr.com/ana/1234567891234567", result.ExternalURL)
	require.Equal(t, "launch,indie dev", post["tags"])
	require.Equal(t, []any{
		map[string]any{"type": "text", "subtype": "heading1", "text": "News"},
		// Tumblr counts code points: the tree is one, then " see ".
		map[string]any{"type": "text", "text": "🌳 see https://example.com/x.", "formatting": []any{
			map[string]any{"type": "link", "url": "https://example.com/x", "start": float64(6), "end": float64(27)},
		}},
		map[string]any{"type": "text", "text": "Second"},
	}, post["content"])

	result, err = tumblr.PublishWithMedia(t.Context(), "token", "ana", &PublishRequest{
		Content: "Look", MediaAltTexts: []string{"A cat"}, Settings: map[string]any{"blog": "side"},
	}, []UploadMediaRequest{{MimeType: "image/png", Filename: "cat.png", Width: 4, Height: 3, Reader: strings.NewReader("pixels")}})
	require.NoError(t, err)
	require.Equal(t, "side:1234567891234567", result.ExternalID)
	require.Equal(t, map[string]string{"file-0": "image/png pixels"}, files)
	content, _ := post["content"].([]any)
	require.Len(t, content, 2)
	require.Equal(t, map[string]any{"type": "image", "alt_text": "A cat", "media": []any{
		map[string]any{"type": "image/png", "identifier": "file-0", "width": float64(4), "height": float64(3)},
	}}, content[0])

	require.NoError(t, tumblr.DeletePublishedPost(t.Context(), "token", "ana", result.ExternalID))
	require.Equal(t, "1234567891234567", deleted)
	require.Error(t, tumblr.DeletePublishedPost(t.Context(), "token", "ana", "../x:1"))
}

func testPicture(t *testing.T, width, height int) []byte {
	t.Helper()
	picture := image.NewRGBA(image.Rect(0, 0, width, height))
	picture.Set(width/2, height/2, color.White)
	var out bytes.Buffer
	require.NoError(t, png.Encode(&out, picture))
	return out.Bytes()
}

//nolint:paralleltest // Swaps the package HTTP client.
func TestDribbbleUploadsAShotInItsSize(t *testing.T) {
	var size image.Point
	var tags []string
	title := ""
	base := networkServer(t, map[string]http.HandlerFunc{
		"GET /user": answer(`{"id":1,"name":"Ana","login":"ana","avatar_url":"https://example.com/a.png","can_upload_shot":false}`),
		"POST /shots": func(w http.ResponseWriter, r *http.Request) {
			file, _, err := r.FormFile("image")
			if err != nil {
				t.Errorf("image: %v", err)
				return
			}
			config, _, _ := image.DecodeConfig(file)
			size, title, tags = image.Pt(config.Width, config.Height), r.FormValue("title"), r.MultipartForm.Value["tags[]"]
			w.Header().Set("Location", "https://api.dribbble.com/v2/shots/471756-Sasquatch")
			w.WriteHeader(http.StatusAccepted)
		},
	})
	dribbble := NewDribbbleAdapter("client", "app-secret", "https://app.example/callback")
	dribbble.apiURL = base
	_, err := dribbble.GetProfile(t.Context(), "token")
	require.ErrorContains(t, err, "can't upload")

	publish := func(width, height int) (PublishResult, error) {
		return dribbble.PublishWithMedia(t.Context(), "token", "1", &PublishRequest{
			Content: "Notes", Settings: map[string]any{"title": "Sasquatch", "tags": []any{"sketch", "wip"}},
		}, []UploadMediaRequest{{MimeType: "image/png", Reader: bytes.NewReader(testPicture(t, width, height))}})
	}
	result, err := publish(1600, 1200)
	require.NoError(t, err)
	require.Equal(t, "471756", result.ExternalID)
	require.Equal(t, "https://dribbble.com/shots/471756", result.ExternalURL)
	require.Equal(t, image.Pt(800, 600), size)
	require.Equal(t, "Sasquatch", title)
	require.Equal(t, []string{"sketch", "wip"}, tags)
	_, err = publish(400, 300)
	require.NoError(t, err)
	require.Equal(t, image.Pt(400, 300), size)
	_, err = publish(1602, 1200)
	require.NoError(t, err, "a pixel off is cropped")
	require.Equal(t, image.Pt(800, 600), size)
	_, err = publish(1000, 1000)
	require.ErrorContains(t, err, "4:3")

	titled := func(req *PublishRequest) error {
		_, err := dribbble.PublishWithMedia(t.Context(), "token", "1", req,
			[]UploadMediaRequest{{MimeType: "image/png", Reader: bytes.NewReader(testPicture(t, 400, 300))}})
		return err
	}
	long := strings.Repeat("a", 65)
	require.ErrorContains(t, titled(&PublishRequest{Settings: map[string]any{"title": long}}), "64 characters")
	require.NoError(t, titled(&PublishRequest{Title: long, Content: long}))
	require.Equal(t, strings.Repeat("a", 63)+"…", title, "a title taken from the text is shortened")
}

func TestNetworkTitlesPreferTheOneWrittenForTheNetwork(t *testing.T) {
	t.Parallel()
	written := map[string]any{"title": "Weekly planner"}
	req := &PublishRequest{Title: "Our planner is out", Content: "Our planner is out today.\nGrab it.", Settings: written}
	require.Equal(t, "Weekly planner", articleTitle(req))
	require.Equal(t, "Weekly planner", optionalTitle(req))

	req.Settings = nil
	require.Equal(t, "Our planner is out", articleTitle(req))
	require.Empty(t, optionalTitle(req), "a title taken from the text would show the same line twice")
	req.Title = "Launch day"
	require.Equal(t, "Launch day", optionalTitle(req))
}

//nolint:paralleltest // Swaps the package HTTP client.
func TestWhopConnectsAndPostsToAForum(t *testing.T) {
	var post map[string]any
	uploaded := ""
	forumsAllowed := false
	var file map[string]any
	fileReads := 0
	base := networkServer(t, map[string]http.HandlerFunc{
		"GET /accounts/me": answer(`{"id":"biz_1","title":"Ana's shop","route":"ana","logo_url":"https://example.com/a.png"}`),
		"GET /forums": func(w http.ResponseWriter, r *http.Request) {
			if !forumsAllowed || r.URL.Query().Get("account_id") != "biz_1" {
				w.WriteHeader(http.StatusForbidden)
				return
			}
			_, _ = w.Write([]byte(`{"data":[{"id":"feed_1","experience":{"id":"exp_1","name":"News"}}]}`))
		},
		"POST /files": func(w http.ResponseWriter, r *http.Request) {
			file = decodeJSONBody(t, r)
			_, _ = w.Write([]byte(`{"id":"file_1","url":null,"upload_status":"pending","upload_url":"https://uploads.example/put","upload_headers":{"X-Upload":"1"}}`))
		},
		"GET /files/file_1": func(w http.ResponseWriter, _ *http.Request) {
			if fileReads++; fileReads == 1 {
				_, _ = w.Write([]byte(`{"id":"file_1","url":null,"upload_status":"processing"}`))
				return
			}
			_, _ = w.Write([]byte(`{"id":"file_1","url":"https://assets.example/a.png","upload_status":"ready"}`))
		},
		"POST /forum_posts": func(w http.ResponseWriter, r *http.Request) {
			post = decodeJSONBody(t, r)
			_, _ = w.Write([]byte(`{"id":"post_1"}`))
		},
	})
	whop := &WhopAdapter{apiURL: base}
	_, err := whop.ConnectWithCredentials(t.Context(), map[string]string{"api_key": "key"})
	var known *CredentialError
	require.ErrorAs(t, err, &known)
	require.Contains(t, known.Message, "forum:post:create")
	forumsAllowed = true
	connection, err := whop.ConnectWithCredentials(t.Context(), map[string]string{"api_key": " key "})
	require.NoError(t, err)
	require.Equal(t, "biz_1", connection.Profile.ID)
	require.Equal(t, "key", connection.Token.AccessToken)

	// Uploads leave the API's host for the address it returns.
	inner := httpClient.Transport
	httpClient.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.URL.Host != "uploads.example" {
			return inner.RoundTrip(r)
		}
		data, _ := io.ReadAll(r.Body)
		uploaded = r.Method + " " + r.Header.Get("X-Upload") + " " + r.Header.Get("Authorization") + string(data)
		return &http.Response{StatusCode: http.StatusOK, Body: http.NoBody, Header: http.Header{}, Request: r}, nil
	})
	picture, err := whop.UploadMedia(t.Context(), "key", "", "image/png", strings.NewReader("pixels"))
	require.NoError(t, err)
	require.Equal(t, "PUT 1 pixels", uploaded, "the API key stays with the API")
	require.Equal(t, "public", file["visibility"], "readers of the forum load the picture")
	result, err := whop.Publish(t.Context(), "key", "biz_1", &PublishRequest{
		Content: "Hello", PlatformMediaIDs: []string{picture}, MediaAltTexts: []string{"A [red] door"},
		Settings: map[string]any{"forum": "exp_1", "title": "News"},
	})
	require.NoError(t, err)
	require.Equal(t, "post_1", result.ExternalID)
	// Whop refuses attachments with an account's key, so the picture is in the text.
	require.Equal(t, map[string]any{"experience_id": "exp_1", "content": "Hello\n\n![A \\[red\\] door](https://assets.example/a.png)", "title": "News"}, post)
	_, err = whop.Publish(t.Context(), "key", "biz_1", &PublishRequest{Content: "Hello"})
	require.ErrorContains(t, err, "choose the Whop forum")
}
