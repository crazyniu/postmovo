package postmovocloud_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/platform"
	"github.com/openpost/backend/internal/services/publications"
)

func TestAChannelConnectsPublishesAndDisconnectsThroughTheCloud(t *testing.T) {
	t.Parallel()
	p := newPair(t, "tumblr")

	var networks []struct{ Platform, Status string }
	p.mine.ask(http.MethodGet, "/accounts/providers?workspace_id="+p.mine.workspace, nil, &networks)
	open := []string{}
	for _, network := range networks {
		if network.Status == "available" {
			open = append(open, network.Platform)
		}
	}
	require.Equal(t, []string{"tumblr"}, open, "only what the PostMovo account can connect")

	mine, cloud := p.connect("tumblr")
	var account models.SocialAccount
	require.NoError(t, p.mine.db.NewSelect().Model(&account).Where("id = ?", mine).Scan(t.Context()))
	require.Equal(t, "maker", account.AccountUsername)
	require.Equal(t, "blog-1", account.AccountID)
	require.JSONEq(t, `{"account_kind":"blog","via":"postmovo"}`, account.CapabilityState)
	var grant models.OAuthGrant
	require.NoError(t, p.mine.db.NewSelect().Model(&grant).Where("id = ?", account.OAuthGrantID).Scan(t.Context()))
	stored, err := p.mine.crypto.Decrypt(grant.AccessTokenEnc)
	require.NoError(t, err)
	require.Equal(t, p.cloud.workspace+":"+cloud, stored, "the network's token stays in the cloud")

	first, second := picture(t, 1), picture(t, 2)
	id := p.mine.publish(map[string]any{
		"content_profile": "image_post", "source_text": "Two pictures",
		"segments": []map[string]any{{"id": "a", "body": "Two pictures", "media": []map[string]any{
			{"media_id": p.mine.upload("one.png", "image/png", first), "alt_text": "One"},
			{"media_id": p.mine.upload("two.png", "image/png", second), "alt_text": "Two"},
		}}},
		"renditions": []map[string]any{{"social_account_id": mine, "profile": "image_post", "settings": map[string]any{"tags": "launch,maker"}}},
	})
	done := p.mine.settled(id)
	require.Equal(t, models.PublicationStatusPublished, done.Status, "%+v", done.Renditions[0])

	posts := p.net.sent()
	require.Len(t, posts, 1)
	require.Equal(t, networkToken, posts[0].token)
	require.Equal(t, "blog-1", posts[0].account)
	require.Equal(t, "Two pictures", posts[0].text)
	require.Equal(t, [][]byte{first, second}, posts[0].files)
	require.Equal(t, []string{"One", "Two"}, posts[0].altTexts)
	require.Equal(t, "launch,maker", posts[0].settings["tags"])
	require.Contains(t, done.Renditions[0].ExternalURL, "https://network.example/remote-")

	// The cloud finds a file it already has by its hash before the upload, or
	// else after it, and then goes on with the earlier copy.
	sendAgain := func() {
		t.Helper()
		id := p.mine.publish(withFile(mine, "image_post", p.mine.upload("one.png", "image/png", first), nil, nil))
		require.Equal(t, models.PublicationStatusPublished, p.mine.settled(id).Status)
		posts = p.net.sent()
		require.Equal(t, [][]byte{first}, posts[len(posts)-1].files)
	}
	sendAgain()
	files, err := p.cloud.db.NewSelect().Model((*models.MediaAttachment)(nil)).Count(t.Context())
	require.NoError(t, err)
	require.Equal(t, int64(2), files)
	p.cloud.interfere(func(_ http.ResponseWriter, r *http.Request, _ http.Handler) bool {
		if strings.HasSuffix(r.URL.Path, "/upload-session") {
			var input map[string]any
			assert.NoError(t, json.NewDecoder(r.Body).Decode(&input))
			delete(input, "client_sha256")
			body, _ := json.Marshal(input)
			r.Body, r.ContentLength = io.NopCloser(bytes.NewReader(body)), int64(len(body))
		}
		return false
	})
	sendAgain()
	p.cloud.interfere(nil)
	require.Len(t, posts, 3)

	var options struct {
		Options map[string][]platform.DestinationOption `json:"options"`
	}
	p.mine.ask(http.MethodGet, "/accounts/"+mine+"/destination-options", nil, &options)
	require.Equal(t, "Maker's blog", options.Options["blog"][0].Label)

	p.mine.ask(http.MethodDelete, "/accounts/"+mine+"/grant", nil, nil)
	require.Equal(t, []string{networkToken}, p.net.revoked)
	active, err := p.cloud.db.NewSelect().Model((*models.SocialAccount)(nil)).Where("is_active").Count(t.Context())
	require.NoError(t, err)
	require.Zero(t, active, "the cloud lets go of a channel only this server used")
}

// onTheInternet gives the cloud's files the public address that networks like
// Instagram fetch them from. The server with the key has none.
func (p *pair) onTheInternet() {
	p.cloud.interfere(func(_ http.ResponseWriter, r *http.Request, _ http.Handler) bool {
		if strings.HasSuffix(r.URL.Path, "/publications") {
			_, err := p.cloud.db.NewUpdate().Model((*models.MediaAttachment)(nil)).Set("public_url_ready = TRUE").Where("1 = 1").Exec(r.Context())
			assert.NoError(p, err)
		}
		return false
	})
}

func withFile(channel, profile, mediaID string, settings, fileSettings map[string]any) map[string]any {
	return map[string]any{
		"content_profile": profile, "source_text": "Hello",
		"segments":   []map[string]any{{"id": "a", "title": "Hello", "body": "Hello", "media": []map[string]any{{"media_id": mediaID, "settings": fileSettings}}}},
		"renditions": []map[string]any{{"social_account_id": channel, "profile": profile, "settings": settings}},
	}
}

func TestNetworksWithRulesOfTheirOwnTakeAPost(t *testing.T) {
	t.Parallel()
	for name, settings := range map[string]map[string]any{
		"googlebusiness": {"location_id": "blog-1"},
		"pinterest":      {"board_id": "blog-1"},
		"tiktok":         {"content_posting_method": "UPLOAD"},
		"youtube":        {"category_id": "22", "privacy": "public"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			p := newPair(t, name)
			mine, _ := p.connect(name)
			p.onTheInternet()
			profile, file := "image_post", p.mine.upload("one.png", "image/png", picture(t, 1))
			if name == "tiktok" || name == "youtube" {
				profile, file = "short_video", p.mine.upload("one.mp4", "video/mp4", film(t))
			}
			done := p.mine.settled(p.mine.publish(withFile(mine, profile, file, settings, nil)))
			require.Equal(t, models.PublicationStatusPublished, done.Status, done.Renditions[0].ErrorMessage)
			require.Len(t, p.net.sent(), 1)
		})
	}
}

// X bills its reads, so the cloud looks up the people tagged in a picture.
func TestXFindsTaggedPeopleInTheCloud(t *testing.T) {
	t.Parallel()
	p := newPair(t, "x")
	cloud := p.cloud.hold("x", networkToken, p.net.scopes, nil)
	mine := p.mine.hold("x", p.cloud.workspace+":"+cloud, p.net.scopes, map[string]string{"via": "postmovo"})
	file := p.mine.upload("one.png", "image/png", picture(t, 1))
	done := p.mine.settled(p.mine.publish(withFile(mine, "image_post", file, nil, map[string]any{"tagged_users": "friend"})))
	require.Equal(t, models.PublicationStatusPublished, done.Status, done.Renditions[0].ErrorMessage)
	posts := p.net.sent()
	require.Len(t, posts, 1)
	require.Equal(t, "42", posts[0].mediaSettings[0]["tagged_users"])
}

func TestInstagramGetsAVideoWithItsCoverAndTextAsAPicture(t *testing.T) {
	t.Parallel()
	p := newPair(t, "instagram")
	mine, _ := p.connect("instagram")
	p.onTheInternet()
	reel, cover := film(t), picture(t, 3)
	done := p.mine.settled(p.mine.publish(map[string]any{
		"content_profile": "short_video", "source_text": "A reel",
		"segments": []map[string]any{{"id": "a", "body": "A reel", "media": []map[string]any{{"media_id": p.mine.upload("reel.mp4", "video/mp4", reel)}}}},
		"renditions": []map[string]any{{"social_account_id": mine, "profile": "short_video", "settings": map[string]any{
			"cover_media_id": p.mine.upload("cover.png", "image/png", cover),
		}}},
	}))
	require.Equal(t, models.PublicationStatusPublished, done.Status, "%+v", done.Renditions[0])

	posts := p.net.sent()
	require.Len(t, posts, 1)
	require.Equal(t, [][]byte{reel}, posts[0].files)
	require.Equal(t, cover, posts[0].cover)

	// This server draws the text on a picture, so the cloud must not do it too.
	done = p.mine.settled(p.mine.publish(map[string]any{
		"content_profile": "short_text", "source_text": "Only text",
		"segments": []map[string]any{{"id": "a", "body": "Only text"}}, "social_account_ids": []string{mine},
	}))
	require.Equal(t, models.PublicationStatusPublished, done.Status, "%+v", done.Renditions[0])
	posts = p.net.sent()
	require.Len(t, posts, 2)
	require.Len(t, posts[1].files, 1)
	require.Equal(t, "image/jpeg", http.DetectContentType(posts[1].files[0]))
	require.Equal(t, "off", posts[1].settings["text_card"])
}

// loseAnswersTo lets the cloud do what it is asked and drops the connection
// before it can say so. An empty path stops that.
func (p *pair) loseAnswersTo(path string) {
	p.cloud.interfere(func(_ http.ResponseWriter, r *http.Request, serve http.Handler) bool {
		if path == "" || r.Method != http.MethodPost || !strings.HasSuffix(r.URL.Path, path) {
			return false
		}
		serve.ServeHTTP(httptest.NewRecorder(), r)
		panic(http.ErrAbortHandler)
	})
}

func (p *pair) cloudPosts() int64 {
	p.Helper()
	count, err := p.cloud.db.NewSelect().Model((*models.Publication)(nil)).Count(p.Context())
	require.NoError(p, err)
	return count
}

func TestAThreadGoesOutOnceHoweverManyAnswersGetLost(t *testing.T) {
	t.Parallel()
	p := newPair(t, "threads")
	mine, _ := p.connect("threads")

	p.loseAnswersTo("/publications")
	id := p.mine.publish(map[string]any{
		"content_profile": "thread", "source_text": "One",
		"segments": []map[string]any{{"id": "a", "body": "One"}, {"id": "b", "body": "Two"}, {"id": "c", "body": "Three"}},
		"renditions": []map[string]any{{"social_account_id": mine, "profile": "thread", "segments": []map[string]any{
			{"publication_segment_id": "a"}, {"publication_segment_id": "b", "settings": map[string]any{"topic_tag": "Launch"}}, {"publication_segment_id": "c"},
		}}},
	})
	require.Eventually(t, func() bool { return p.cloudPosts() == 1 }, 10*time.Second, 20*time.Millisecond)

	p.loseAnswersTo("/publish-now")
	require.Eventually(t, func() bool {
		p.mine.skipWaiting()
		return len(p.net.sent()) == 3
	}, 20*time.Second, 50*time.Millisecond, "the draft goes out although nobody heard that it was taken")

	p.loseAnswersTo("")
	done := p.mine.settled(id)
	require.Equal(t, models.PublicationStatusPublished, done.Status, "%+v", done.Renditions[0])
	require.Equal(t, int64(1), p.cloudPosts())
	posts := p.net.sent()
	require.Len(t, posts, 3)
	require.Equal(t, []string{"One", "Two", "Three"}, []string{posts[0].text, posts[1].text, posts[2].text})
	require.Equal(t, []any{nil, "Launch", nil}, []any{posts[0].settings["topic_tag"], posts[1].settings["topic_tag"], posts[2].settings["topic_tag"]})
	require.Empty(t, posts[0].replyTo)
	require.Contains(t, done.Renditions[0].ExternalURL, posts[1].replyTo, "the thread is known by its first post")
}

func note(channel, body string) map[string]any {
	return map[string]any{
		"content_profile": "short_text", "source_text": body,
		"segments":   []map[string]any{{"id": "a", "body": body}},
		"renditions": []map[string]any{{"social_account_id": channel, "profile": "short_text"}},
	}
}

// cloudPost is the only post in the cloud.
func (p *pair) cloudPost() publications.Publication {
	p.Helper()
	var row models.Publication
	require.NoError(p, p.cloud.db.NewSelect().Model(&row).Scan(p.Context()))
	return p.cloud.post(row.ID)
}

func TestWhyTheNetworkRefusedAPostIsToldHere(t *testing.T) {
	t.Parallel()
	p := newPair(t, "tumblr")
	mine, _ := p.connect("tumblr")
	p.net.refuseWith(&platform.HTTPError{StatusCode: http.StatusBadRequest, Code: "daily_limit"})

	here := p.mine.settled(p.mine.publish(note(mine, "Hello"))).Renditions[0]
	there := p.cloudPost().Renditions[0]
	require.Equal(t, models.RenditionStatusFailed, there.Status)
	require.NotEmpty(t, there.ErrorMessage)
	require.Equal(t, there.ErrorMessage, here.ErrorMessage)
	require.Equal(t, there.ErrorKind, here.ErrorKind)
	require.Equal(t, there.ErrorCode, here.ErrorCode)
	require.Equal(t, there.ErrorAction, here.ErrorAction)
}

func TestAChannelDisconnectedInTheCloudIsConnectedAgain(t *testing.T) {
	t.Parallel()
	p := newPair(t, "tumblr")
	mine, cloud := p.connect("tumblr")
	p.cloud.ask(http.MethodDelete, "/accounts/"+cloud+"/grant", nil, nil)

	failed := p.mine.settled(p.mine.publish(note(mine, "Hello"))).Renditions[0]
	require.Equal(t, models.RenditionStatusFailed, failed.Status)
	require.Equal(t, "reconnect", failed.ErrorAction, failed.ErrorMessage)

	again, _ := p.connect("tumblr")
	require.Equal(t, mine, again, "the channel keeps its posts and numbers")
	require.Equal(t, models.PublicationStatusPublished, p.mine.settled(p.mine.publish(note(mine, "Hello again"))).Status)
}

func TestARejectedKeyIsNamedAndTheChannelCanStillBeRemoved(t *testing.T) {
	t.Parallel()
	p := newPair(t, "tumblr")
	mine, _ := p.connect("tumblr")
	_, err := p.cloud.db.NewUpdate().Model((*models.APIToken)(nil)).Set("revoked_at = now()").Where("1 = 1").Exec(t.Context())
	require.NoError(t, err)

	failed := p.mine.settled(p.mine.publish(note(mine, "Hello"))).Renditions[0]
	require.Equal(t, "postmovo:api_key_rejected", failed.ErrorCode)
	require.Contains(t, failed.ErrorMessage, "POSTMOVO_API_KEY")

	p.mine.ask(http.MethodDelete, "/accounts/"+mine+"/grant", nil, nil)
	active, err := p.mine.db.NewSelect().Model((*models.SocialAccount)(nil)).Where("is_active").Count(t.Context())
	require.NoError(t, err)
	require.Zero(t, active)
}

func TestAPostWaitsForACloudOutOfReach(t *testing.T) {
	t.Parallel()
	p := newPair(t, "tumblr")
	mine, _ := p.connect("tumblr")
	p.cloud.interfere(func(http.ResponseWriter, *http.Request, http.Handler) bool { panic(http.ErrAbortHandler) })

	id := p.mine.publish(note(mine, "Hello"))
	require.Eventually(t, func() bool {
		return strings.Contains(p.mine.post(id).Renditions[0].ErrorMessage, "can't reach PostMovo's cloud")
	}, 10*time.Second, 20*time.Millisecond)
	require.True(t, p.mine.post(id).Renditions[0].ErrorRetryable)

	p.cloud.interfere(nil)
	done := p.mine.settled(id)
	require.Equal(t, models.PublicationStatusPublished, done.Status, "%+v", done.Renditions[0])
	require.Len(t, p.net.sent(), 1)
}

func TestAPostTakenBackInTheCloudIsNotSentAgain(t *testing.T) {
	t.Parallel()
	for name, takeBack := range map[string]func(p *pair, post publications.Publication){
		"deleted": func(p *pair, post publications.Publication) {
			p.cloud.ask(http.MethodDelete, "/publications/"+post.ID+"?confirm=true&expected_revision="+strconv.Itoa(post.Revision), nil, nil)
		},
		"changed": func(p *pair, post publications.Publication) {
			p.cloud.ask(http.MethodPut, "/publications/"+post.ID, map[string]any{
				"expected_revision": post.Revision, "source_text": "Better", "segments": []map[string]any{{"id": post.Segments[0].ID, "body": "Better"}},
			}, nil)
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			p := newPair(t, "tumblr")
			mine, _ := p.connect("tumblr")
			// The request to publish never arrives, so the draft stays one.
			p.cloud.interfere(func(_ http.ResponseWriter, r *http.Request, _ http.Handler) bool {
				if strings.HasSuffix(r.URL.Path, "/publish-now") {
					panic(http.ErrAbortHandler)
				}
				return false
			})
			id := p.mine.publish(note(mine, "Hello"))
			require.Eventually(t, func() bool { return p.cloudPosts() == 1 }, 10*time.Second, 20*time.Millisecond)
			takeBack(p, p.cloudPost())
			p.cloud.interfere(nil)

			failed := p.mine.settled(id)
			require.Equal(t, models.PublicationStatusFailed, failed.Status)
			require.Equal(t, "postmovo:taken_back", failed.Renditions[0].ErrorCode)
			require.Empty(t, p.net.sent())
		})
	}
}

func TestAPostWaitingInTheNetworksAppIsShownAsWaiting(t *testing.T) {
	t.Parallel()
	p := newPair(t, "tumblr")
	mine, _ := p.connect("tumblr")
	// The cloud answers as it does for a TikTok video in the person's inbox.
	p.cloud.interfere(func(w http.ResponseWriter, r *http.Request, serve http.Handler) bool {
		if r.Method != http.MethodGet || !strings.Contains(r.URL.Path, "/publications/") {
			return false
		}
		answer := httptest.NewRecorder()
		serve.ServeHTTP(answer, r)
		var post map[string]any
		if json.Unmarshal(answer.Body.Bytes(), &post) != nil {
			return false
		}
		post["status"] = models.PublicationStatusPublishing
		rendition := post["renditions"].([]any)[0].(map[string]any)
		rendition["status"], rendition["delivery"] = models.RenditionStatusPublishing, map[string]any{"state": "awaiting_user"}
		return json.NewEncoder(w).Encode(post) == nil
	})
	id := p.mine.publish(note(mine, "Hello"))
	require.Eventually(t, func() bool {
		delivery := p.mine.post(id).Renditions[0].Delivery
		return delivery != nil && delivery.State == "awaiting_user"
	}, 10*time.Second, 20*time.Millisecond)

	p.cloud.interfere(nil)
	require.Equal(t, models.PublicationStatusPublished, p.mine.settled(id).Status)
	require.Len(t, p.net.sent(), 1)
}

func TestOnlyTheSignInThisServerOpenedConnectsAChannel(t *testing.T) {
	t.Parallel()
	p := newPair(t, "tumblr")
	none := func(why string, page string) {
		t.Helper()
		count, err := p.mine.db.NewSelect().Model((*models.SocialAccount)(nil)).Count(t.Context())
		require.NoError(t, err)
		require.Zero(t, count, "%s: %s", why, page)
	}

	mine, other := p.signIn("tumblr"), p.signIn("tumblr")
	swapped := *mine
	query := mine.Query()
	query.Set("connect_link_id", other.Query().Get("connect_link_id"))
	swapped.RawQuery = query.Encode()
	page := p.comeBack(&swapped)
	require.Equal(t, "authorization_failed", page.Query().Get("oauth_reason"), page.String())
	none("another sign-in", page.String())

	cancelled := *other
	query = other.Query()
	query.Set("status", "cancelled")
	query.Del("account_ids")
	cancelled.RawQuery = query.Encode()
	page = p.comeBack(&cancelled)
	require.Equal(t, "cancelled", page.Query().Get("oauth_status"), page.String())
	none("cancelled", page.String())
}
