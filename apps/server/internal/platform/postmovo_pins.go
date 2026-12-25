package platform

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

// PublishedPost names one published post on its network.
type PublishedPost struct {
	AccountID   string
	ExternalID  string
	ExternalURL string
}

// PublishedPostPinner pins a published post to the top of its profile, site or
// channel, or takes the pin away. Both can be repeated without harm.
type PublishedPostPinner interface {
	PinPublishedPost(ctx context.Context, accessToken string, post PublishedPost, pinned bool) error
}

const pinnedPostGone = "This post is no longer on the network."

// PinPublishedPost features one of the account's own posts on its profile.
func (m *MastodonAdapter) PinPublishedPost(ctx context.Context, accessToken string, post PublishedPost, pinned bool) error {
	if strings.TrimSpace(post.ExternalID) == "" {
		return errors.New("mastodon pin: invalid post ID")
	}
	address := m.compat.instanceURL + "/api/v1/statuses/" + url.PathEscape(post.ExternalID)
	action := "/unpin"
	if pinned {
		action = "/pin"
	}
	_, err := DoRequest(ctx, http.MethodPost, address+action, nil, bearerHeaders(accessToken))
	var answer *HTTPError
	if pinned && errors.As(err, &answer) && answer.StatusCode == http.StatusUnprocessableEntity && mastodonPostPinned(ctx, accessToken, address) {
		return nil
	}
	err = refusedWhen(err, "Reconnect this Mastodon channel to allow PostMovo to pin posts.", notAllowed...)
	err = refusedWhen(err, "Mastodon pins only a few of your own posts. Unpin another one first.", http.StatusUnprocessableEntity)
	return refusedWhen(err, pinnedPostGone, http.StatusNotFound)
}

// mastodonPostPinned reads whether a post is pinned already. Mastodon refuses a
// second pin of the same post like one pin too many.
func mastodonPostPinned(ctx context.Context, accessToken, address string) bool {
	body, err := DoRequest(ctx, http.MethodGet, address, nil, bearerHeaders(accessToken))
	var post struct {
		Pinned bool `json:"pinned"`
	}
	return err == nil && json.Unmarshal(body, &post) == nil && post.Pinned
}

// PinPublishedPost puts a post at the top of the front page of the blog.
func (w *WordPressAdapter) PinPublishedPost(ctx context.Context, token string, post PublishedPost, pinned bool) error {
	if strings.TrimSpace(post.ExternalID) == "" {
		return errors.New("wordpress pin: invalid post ID")
	}
	path := "/posts/" + url.PathEscape(post.ExternalID)
	if pinned {
		// A post in the trash of the site takes a pin, but nobody sees it.
		var present struct {
			Status string `json:"status"`
		}
		if err := w.call(ctx, token, http.MethodGet, path+"?_fields=status", nil, &present); err == nil && present.Status == "trash" {
			return &RefusedError{Message: pinnedPostGone}
		}
	}
	err := w.call(ctx, token, http.MethodPost, path, map[string]bool{"sticky": pinned}, nil)
	err = refusedWhen(err, "This WordPress user may not pin posts. Connect an editor or administrator.", notAllowed...)
	return refusedWhen(err, pinnedPostGone, http.StatusNotFound, http.StatusGone)
}

// PinPublishedPost pins a message in its channel.
func (d *DiscordBotAdapter) PinPublishedPost(ctx context.Context, credential string, post PublishedPost, pinned bool) error {
	guildID, err := DiscordServerOf(credential)
	if err != nil {
		return err
	}
	place, found := strings.CutPrefix(post.ExternalURL, "https://discord.com/channels/")
	parts := strings.Split(place, "/")
	if !found || len(parts) != 3 || parts[0] != guildID || parts[2] != post.ExternalID ||
		!discordSnowflake.MatchString(parts[1]) || !discordSnowflake.MatchString(parts[2]) {
		return errors.New("discord pin: invalid message")
	}
	method := http.MethodDelete
	if pinned {
		method = http.MethodPut
	}
	err = d.discordSend(ctx, method, "/channels/"+parts[1]+"/messages/pins/"+parts[2], nil, nil)
	err = refusedWhen(err, "Give the PostMovo bot the permission Pin Messages in this Discord channel, then try again.", http.StatusForbidden)
	err = refusedWhen(err, "Discord didn't change the pin. The channel may have reached its limit of pinned messages.", http.StatusBadRequest)
	return refusedWhen(err, pinnedPostGone, http.StatusNotFound)
}

const blueskyProfile = "app.bsky.actor.profile"

type blueskyPin struct {
	URI string `json:"uri"`
	CID string `json:"cid"`
}

// PinPublishedPost names the pinned post in the account's profile record. A
// profile has one pin, so a new one takes the place of the old.
func (b *BlueskyAdapter) PinPublishedPost(ctx context.Context, accessToken string, post PublishedPost, pinned bool) error {
	target := blueskyPin{URI: blueskyPublishedURI(post.ExternalID)}
	if post.AccountID == "" || !strings.HasPrefix(target.URI, "at://"+post.AccountID+"/app.bsky.feed.post/") {
		return errors.New("bluesky pin: invalid post ID")
	}
	read := func(collection, key string) (cid string, value map[string]json.RawMessage, err error) {
		query := url.Values{"repo": {post.AccountID}, "collection": {collection}, "rkey": {key}}
		body, err := b.doRequest(ctx, http.MethodGet, b.pdsURL+"/xrpc/com.atproto.repo.getRecord?"+query.Encode(), nil, bearerHeaders(accessToken))
		if err != nil {
			return "", nil, err
		}
		var record struct {
			CID   string                     `json:"cid"`
			Value map[string]json.RawMessage `json:"value"`
		}
		err = json.Unmarshal(body, &record)
		return record.CID, record.Value, err
	}
	// The whole record is written back, so everything else in it stays as it is.
	version, profile, err := read(blueskyProfile, "self")
	if blueskyRecordMissing(err) {
		version, profile, err = "", map[string]json.RawMessage{}, nil
	}
	if err != nil {
		return fmt.Errorf("bluesky pin: reading the profile: %w", err)
	}
	var present blueskyPin
	_ = json.Unmarshal(profile["pinnedPost"], &present)
	if (present.URI == target.URI) == pinned {
		return nil
	}
	if pinned {
		target.CID, _, err = read("app.bsky.feed.post", extractBlueskyRecordKey(target.URI))
		if blueskyRecordMissing(err) {
			return &RefusedError{Message: pinnedPostGone}
		}
		if err != nil {
			return fmt.Errorf("bluesky pin: reading the post: %w", err)
		}
		if profile["pinnedPost"], err = json.Marshal(target); err != nil {
			return err
		}
	} else {
		delete(profile, "pinnedPost")
	}
	profile[bskyRecordTypeField] = json.RawMessage(`"` + blueskyProfile + `"`)
	change := map[string]any{"repo": post.AccountID, "collection": blueskyProfile, "rkey": "self", "record": profile, "swapRecord": nil}
	if version != "" {
		change["swapRecord"] = version
	}
	_, err = b.doJSON(ctx, http.MethodPost, b.pdsURL+"/xrpc/com.atproto.repo.putRecord", change, bearerHeaders(accessToken))
	var answer *HTTPError
	if errors.As(err, &answer) && answer.Code == "InvalidSwap" {
		return &RefusedError{Message: "The Bluesky profile changed at the same moment. Try again."}
	}
	if err != nil {
		return fmt.Errorf("bluesky pin: %w", err)
	}
	return nil
}

func blueskyRecordMissing(err error) bool {
	var answer *HTTPError
	return errors.As(err, &answer) && answer.Code == "RecordNotFound"
}
