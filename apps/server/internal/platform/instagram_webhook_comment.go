package platform

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
)

// InstagramWebhookCommentReader hydrates signed comment events for media that
// was published outside OpenPost, using the same canonical Inbox identity.
type InstagramWebhookCommentReader interface {
	ReadWebhookComment(context.Context, string, string, string, string) (Comment, string, error)
}

func (i *InstagramAdapter) ReadWebhookComment(ctx context.Context, token, accountID, commentID, mediaID string) (Comment, string, error) {
	data, err := DoRequest(ctx, http.MethodGet, i.graphURL(commentID)+"?fields=id,text,timestamp,username,from,parent_id,hidden", nil, map[string]string{"Authorization": "Bearer " + token})
	if err != nil {
		return Comment{}, "", err
	}
	var remote instagramGraphComment
	if err := json.Unmarshal(data, &remote); err != nil {
		return Comment{}, "", err
	}
	if remote.ID != commentID || remote.Timestamp == "" {
		return Comment{}, "", errors.New("comment identity or creation time is unavailable from Instagram")
	}
	// Fetch the media independently to retain its permanent link. The signed
	// callback already binds mediaID to the receiving professional account.
	data, err = DoRequest(ctx, http.MethodGet, i.graphURL(mediaID)+"?fields=id,permalink,media_product_type", nil, map[string]string{"Authorization": "Bearer " + token})
	if err != nil {
		return Comment{}, "", err
	}
	var media struct {
		ID        string `json:"id"`
		Permalink string `json:"permalink"`
		Product   string `json:"media_product_type"`
	}
	if err := json.Unmarshal(data, &media); err != nil {
		return Comment{}, "", err
	}
	if media.ID != mediaID || strings.EqualFold(media.Product, "LIVE") {
		return Comment{}, "", errors.New("this Instagram media does not support comment collection")
	}
	comment := instagramCommentFromGraph(remote, accountID, "")
	comment.ConversationID = mediaID
	return comment, media.Permalink, nil
}
