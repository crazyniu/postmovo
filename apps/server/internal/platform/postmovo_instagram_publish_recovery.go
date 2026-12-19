package platform

import (
	"context"
	"encoding/json"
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

// instagramTimestampLayout is the Graph API's media timestamp format.
const instagramTimestampLayout = "2006-01-02T15:04:05-0700"

// publishedDespiteContainerError returns the media ID of the post that a sent
// media_publish created, when the container itself reports a failure. It uses
// the caption identity check of recoverPublishedMediaID and additionally
// requires the post to be younger than a container can live, so an older post
// with the same caption is never mistaken for this one. An empty result keeps
// the container failure.
func (i *InstagramAdapter) publishedDespiteContainerError(ctx context.Context, accessToken, instagramUserID string, req *PublishRequest) string {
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
	if err != nil || time.Since(publishedAt) > instagramContainerLifetime {
		return ""
	}
	return mediaID
}
