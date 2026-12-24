package platform

// PostMovo fork: delete a published post on its network, as Buffer does for
// networks whose APIs allow it; postDeleteScopes lists them. The others
// report why they cannot.

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/openpost/backend/internal/settingx"
)

// PublishedPostDeleter deletes one published post. A post the network no
// longer has counts as deleted.
type PublishedPostDeleter interface {
	DeletePublishedPost(ctx context.Context, accessToken, accountID, externalID string) error
}

// ErrPostDeletePermission means the connection lacks the permission to
// delete posts. Reconnecting the account grants it.
var ErrPostDeletePermission = errors.New("the connection lacks permission to delete posts")

// ErrPostDeleteUnsupported means the network does not let this connection
// delete posts.
var ErrPostDeleteUnsupported = errors.New("the network does not let this connection delete posts")

// PostDeleteSupport says whether PostMovo can delete an account's posts on
// its network, without calling the network.
type PostDeleteSupport struct {
	Supported bool
	// Reason explains an unsupported network; empty when Supported.
	Reason string
	// ReconnectRequired is set when the stored grant lacks the permission
	// deleting needs.
	ReconnectRequired bool
}

// Scopes that let a connection delete posts. A grant that lists its scopes
// needs one of them; grants that list none are tried as they are.
var postDeleteScopes = map[string][]string{
	providerFacebook:  {"pages_manage_posts"},
	providerInstagram: {"instagram_manage_contents"},
	providerYouTube:   {"https://www.googleapis.com/auth/youtube", "https://www.googleapis.com/auth/youtube.force-ssl"},
	// Connected with a typed credential, which has no scopes.
	providerWordPress: nil,
	providerNostr:     nil,
	// PostMovo's own bot deletes what it posted.
	providerTelegram: nil,
	providerTumblr:   {"write"},
	providerTwitch:   {twitchScopeDelete},
	providerKick:     {"moderation:chat_message:manage"},
	providerDribbble: {"upload"},
	providerSlack:    {slackScopeWrite},
	providerBluesky:  nil,
	providerMastodon: {"write", "write:statuses"},
	providerPixelfed: {"write", "write:statuses"},
}

// PostDeleteSupportFor resolves delete support from stored account state.
func PostDeleteSupportFor(provider, capabilityStateJSON, publishingConnectionID, grantedScopes string) PostDeleteSupport {
	provider = strings.ToLower(strings.TrimSpace(provider))
	name := providerDisplayName(provider)
	if publishingConnectionID != "" {
		return PostDeleteSupport{Reason: "PostMovo can't delete posts on this connection. Delete it in the " + name + " app."}
	}
	required, ok := postDeleteScopes[provider]
	if !ok {
		if provider == providerTikTok {
			return PostDeleteSupport{Reason: "TikTok doesn't let apps delete posts. Delete it in the TikTok app."}
		}
		return PostDeleteSupport{Reason: "PostMovo can't delete " + name + " posts yet. Delete it in the " + name + " app."}
	}
	if provider == providerInstagram {
		state := settingx.ReadPersistedStrings(capabilityStateJSON, provider+" account capability state")
		if state["connection_type"] == ConnectionModeInstagramLogin {
			return PostDeleteSupport{Reason: "Instagram only lets apps delete posts for accounts connected through Facebook. Delete it in the Instagram app."}
		}
	}
	granted := strings.Fields(strings.ReplaceAll(grantedScopes, ",", " "))
	if len(granted) == 0 {
		return PostDeleteSupport{Supported: true}
	}
	for _, scope := range required {
		for _, have := range granted {
			if have == scope {
				return PostDeleteSupport{Supported: true}
			}
		}
	}
	return PostDeleteSupport{Supported: true, ReconnectRequired: true}
}

func providerDisplayName(provider string) string {
	switch provider {
	case providerFacebook:
		return "Facebook"
	case providerInstagram:
		return "Instagram"
	case providerYouTube:
		return "YouTube"
	case providerTikTok:
		return "TikTok"
	case providerWordPress:
		return "WordPress"
	case providerDevTo:
		return "DEV"
	}
	if provider == "" {
		return "network's"
	}
	return strings.ToUpper(provider[:1]) + provider[1:]
}

// DeletePublishedPost deletes a Page post, photo, Reel or video. Feed posts
// store the post ID and Reels and videos the video ID; Graph deletes both at
// the object's own endpoint.
func (f *FacebookAdapter) DeletePublishedPost(ctx context.Context, accessToken, accountID, externalID string) error {
	return deleteMetaObject(ctx, f.graphURL, accessToken, accountID+"/feed", externalID, "facebook")
}

// DeletePublishedPost deletes Instagram media, a carousel as a whole. Meta
// offers it only to Facebook Login connections.
func (i *InstagramAdapter) DeletePublishedPost(ctx context.Context, accessToken, accountID, externalID string) error {
	if i.instagramLogin {
		return fmt.Errorf("instagram delete post: %w", ErrPostDeleteUnsupported)
	}
	return deleteMetaObject(ctx, i.graphURL, accessToken, accountID+"/media", externalID, "instagram")
}

// postsEdge is the account's post list, read to confirm the token still
// reads posts.
func deleteMetaObject(ctx context.Context, graphURL func(string) string, accessToken, postsEdge, externalID, label string) error {
	id := strings.TrimSpace(externalID)
	if id == "" || strings.ContainsAny(id, "/?#") {
		return fmt.Errorf("%s delete post: invalid post ID", label)
	}
	endpoint := graphURL(id) + "?access_token=" + url.QueryEscape(accessToken)
	_, err := doMetaRequest(ctx, http.MethodDelete, endpoint, nil, nil)
	if err == nil {
		return nil
	}
	err = normalizeMetaPublishError(err)
	var providerErr *HTTPError
	if !errors.As(err, &providerErr) {
		return fmt.Errorf("%s delete post: %w", label, err)
	}
	switch {
	case providerErr.StatusCode == http.StatusNotFound || providerErr.StatusCode == http.StatusGone:
		return nil
	case providerErr.Code == metaUnavailableTargetCode:
		// Graph answers 100/33 both for a post that is gone and for one
		// this token cannot delete. Read it back to tell them apart.
		_, readErr := doMetaRequest(ctx, http.MethodGet, graphURL(id)+"?fields=id&access_token="+url.QueryEscape(accessToken), nil, nil)
		if readErr == nil {
			return fmt.Errorf("%s delete post: %w", label, ErrPostDeletePermission)
		}
		if metaPostGone(ctx, graphURL, accessToken, postsEdge, readErr) {
			return nil
		}
		return fmt.Errorf("%s delete post: %w", label, normalizeMetaPublishError(readErr))
	case providerErr.StatusCode == http.StatusForbidden || providerErr.Code == "meta:3":
		return fmt.Errorf("%s delete post: %w: %w", label, ErrPostDeletePermission, err)
	}
	return fmt.Errorf("%s delete post: %w", label, err)
}

// DeletePublishedPost deletes a YouTube video.
func (y *YouTubeAdapter) DeletePublishedPost(ctx context.Context, accessToken, _ string, externalID string) error {
	id := strings.TrimSpace(externalID)
	if id == "" {
		return errors.New("youtube delete post: invalid video ID")
	}
	query := url.Values{"id": {id}}
	response, err := doYouTubeRequest(ctx, http.MethodDelete, youtubeAPIBaseURL+"/videos?"+query.Encode(), nil, map[string]string{
		headerAuthorization: bearerPrefix + accessToken,
	})
	if err != nil {
		return fmt.Errorf("youtube delete post: %w", err)
	}
	switch response.statusCode {
	case http.StatusNotFound, http.StatusGone:
		return nil
	case http.StatusForbidden, http.StatusUnauthorized:
		if reason := youtubeErrorReason(response.body); reason == "insufficientPermissions" || reason == "forbidden" {
			return fmt.Errorf("youtube delete post: %w: %w", ErrPostDeletePermission, youtubeAPIError(response))
		}
	}
	if err := youtubeAPIError(response); err != nil {
		return fmt.Errorf("youtube delete post: %w", err)
	}
	return nil
}

// DeletePublishedPost deletes a Bluesky post.
func (b *BlueskyAdapter) DeletePublishedPost(ctx context.Context, accessToken, accountID, externalID string) error {
	uri := blueskyPublishedURI(externalID)
	if accountID == "" || !strings.HasPrefix(uri, "at://"+accountID+"/app.bsky.feed.post/") {
		return errors.New("bluesky delete post: invalid post ID")
	}
	if err := b.deleteRecord(ctx, accessToken, accountID, "app.bsky.feed.post", extractBlueskyRecordKey(uri)); err != nil {
		return fmt.Errorf("bluesky delete post: %w", err)
	}
	return nil
}

// DeletePublishedPost deletes a Mastodon post.
func (m *MastodonAdapter) DeletePublishedPost(ctx context.Context, accessToken, _, externalID string) error {
	return compatDeletePost(ctx, m.compat.instanceURL, accessToken, externalID, providerMastodon)
}

// DeletePublishedPost deletes a Pixelfed post.
func (p *PixelfedAdapter) DeletePublishedPost(ctx context.Context, accessToken, _, externalID string) error {
	return compatDeletePost(ctx, p.compat.instanceURL, accessToken, externalID, providerPixelfed)
}

func compatDeletePost(ctx context.Context, instanceURL, accessToken, externalID, provider string) error {
	if strings.TrimSpace(externalID) == "" {
		return fmt.Errorf("%s delete post: invalid post ID", provider)
	}
	_, err := DoRequest(ctx, http.MethodDelete, instanceURL+"/api/v1/statuses/"+url.PathEscape(externalID), nil, bearerHeaders(accessToken))
	return deletedOrGone(provider, err)
}

// metaPostGone reports whether a post Graph will not show is gone. Graph
// words a deleted post as #10 or 100/33, the same codes it uses for a
// missing permission, so the account's post list is read with the same
// token: when it reads, the token can read posts and this one is gone.
func metaPostGone(ctx context.Context, graphURL func(string) string, accessToken, postsEdge string, err error) bool {
	var providerErr *HTTPError
	if !errors.As(err, &providerErr) {
		return false
	}
	missing := providerErr.StatusCode == http.StatusNotFound || providerErr.StatusCode == http.StatusGone ||
		providerErr.Code == metaUnavailableTargetCode || (providerErr.Code == "100" && providerErr.Subcode == "33") ||
		providerErr.Code == "10" || providerErr.Code == "meta:permission:10"
	account, edge, ok := strings.Cut(strings.TrimSpace(postsEdge), "/")
	if !missing || !ok || account == "" || strings.ContainsAny(account, "?#") {
		return false
	}
	_, probeErr := doMetaRequest(ctx, http.MethodGet, graphURL(account+"/"+edge)+"?fields=id&limit=1&access_token="+url.QueryEscape(accessToken), nil, nil)
	return probeErr == nil
}

// metaContentReadError turns a content analytics read of a post that is
// gone into not found, so Insights leaves it out and Sent can say it is no
// longer on the network.
func metaContentReadError(ctx context.Context, graphURL func(string) string, accessToken, postsEdge string, err error) error {
	if err == nil {
		return nil
	}
	if metaPostGone(ctx, graphURL, accessToken, postsEdge, err) {
		return NewAnalyticsError(AnalyticsStatusNotFound, "content_not_found")
	}
	return err
}
