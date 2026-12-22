package platform

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"time"
)

// PostMovo fork: Meta can fail a container after media_publish has already
// put the post live. Seen on 2026-12-19: media_publish answered code 4,
// subcode 2207051, the post went live, and the container then read
// "Error: Media upload has failed". Without this check PostMovo reported a
// live post as failed and offered to publish it again.

// instagramContainerLifetime bounds how old a recovered post may be. Meta
// expires unpublished containers after 24 hours, so a media_publish sent for
// this container cannot have produced an older post.
const instagramContainerLifetime = 24 * time.Hour

// instagramBlockedSubcode is Meta's "we restrict certain activity" answer. It
// comes back from media_publish both for refused posts and for posts that went
// live, so it proves neither.
const instagramBlockedSubcode = "2207051"

const instagramBlockedPublishChecks = 4

// instagramBlockedPublishWait is a variable so tests do not sleep.
var instagramBlockedPublishWait = 5 * time.Second

// instagramTimestampLayout is the Graph API's media timestamp format.
const instagramTimestampLayout = "2006-01-02T15:04:05-0700"

// publishedDespiteContainerError returns the media ID of the post that a sent
// media_publish created, when the container itself reports a failure. It uses
// the caption identity check of recoverPublishedMediaID and additionally
// requires the post to be younger than a container can live, so an older post
// with the same caption is never mistaken for this one. An empty result keeps
// the container failure.
func (i *InstagramAdapter) publishedDespiteContainerError(ctx context.Context, accessToken, instagramUserID string, req *PublishRequest) string {
	return i.livePostSince(ctx, accessToken, instagramUserID, req, time.Now().Add(-instagramContainerLifetime))
}

// publishedDespiteBlock looks for the post right after media_publish answered
// "blocked". Seen again on 2026-12-22: the post was live within a minute, but
// the rate-limit cooldown kept PostMovo on "Publishing" for 15 minutes. The
// check only reads and accepts nothing older than this publish. Without a match
// the normal cooldown applies.
func (i *InstagramAdapter) publishedDespiteBlock(ctx context.Context, accessToken, instagramUserID string, req *PublishRequest, startedAt time.Time, publishErr error) string {
	var providerErr *HTTPError
	if !errors.As(publishErr, &providerErr) || providerErr.Subcode != instagramBlockedSubcode {
		return ""
	}
	for range instagramBlockedPublishChecks {
		select {
		case <-ctx.Done():
			return ""
		case <-time.After(instagramBlockedPublishWait):
		}
		// Meta's timestamps have whole seconds and its clock may differ a little.
		if mediaID := i.livePostSince(ctx, accessToken, instagramUserID, req, startedAt.Add(-10*time.Second)); mediaID != "" {
			return mediaID
		}
	}
	return ""
}

// livePostSince returns the one recent post that matches the request and was
// published after oldest.
func (i *InstagramAdapter) livePostSince(ctx context.Context, accessToken, instagramUserID string, req *PublishRequest, oldest time.Time) string {
	mediaID := i.recoverPublishedMediaID(ctx, accessToken, instagramUserID, req)
	if mediaID == "" {
		return ""
	}
	query := url.Values{
		"fields":              {"timestamp"},
		oauthParamAccessToken: {accessToken},
	}
	respBody, err := doMetaRequest(ctx, http.MethodGet, i.graphURL(mediaID)+"?"+query.Encode(), nil, nil)
	if err != nil {
		return ""
	}
	var media struct {
		Timestamp string `json:"timestamp"`
	}
	if err := json.Unmarshal(respBody, &media); err != nil {
		return ""
	}
	publishedAt, err := time.Parse(instagramTimestampLayout, media.Timestamp)
	if err != nil || publishedAt.Before(oldest) {
		return ""
	}
	return mediaID
}
