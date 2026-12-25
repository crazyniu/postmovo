package platform

import (
	"context"
	"fmt"
	"strings"
)

// CommentRestorer shows a comment again that was hidden before.
type CommentRestorer interface {
	UnhideComment(ctx context.Context, accessToken, accountID, commentID string) error
}

// CanUnhideComments reports whether a network shows a hidden comment again.
// YouTube is not among them: a rejected comment can't be published again
// (https://developers.google.com/youtube/v3/docs/comments/setModerationStatus,
// read 2026-12-25).
func CanUnhideComments(provider string) bool {
	switch strings.ToLower(strings.TrimSpace(provider)) {
	case providerFacebook, providerInstagram, "threads", "x":
		return true
	default:
		return false
	}
}

// PostCommenter writes a comment on a published post itself.
type PostCommenter interface {
	CommentOnPost(ctx context.Context, accessToken, accountID, externalID, message string) (string, error)
}

// CanCommentOnPost reports whether CommentOnPost works on a network. On most
// networks without comments of their own an answer to the post is the comment.
func CanCommentOnPost(provider string) bool {
	switch strings.ToLower(strings.TrimSpace(provider)) {
	case "x", "threads", "bluesky", "mastodon", "pixelfed":
		return true
	default:
		return SupportsFirstComment(provider)
	}
}

// CommentOnPost writes a comment on a published post through its adapter.
func CommentOnPost(ctx context.Context, network CommentAdapter, accessToken, accountID, externalID, message string) (string, error) {
	message, externalID = strings.TrimSpace(message), strings.TrimSpace(externalID)
	if message == "" || externalID == "" {
		return "", fmt.Errorf("a comment needs a published post and a text")
	}
	if commenter, ok := network.(PostCommenter); ok {
		return commenter.CommentOnPost(ctx, accessToken, accountID, externalID, message)
	}
	if poster, ok := network.(FirstCommentPoster); ok {
		return poster.PostFirstComment(ctx, accessToken, accountID, externalID, message)
	}
	return network.ReplyToComment(ctx, accessToken, accountID, externalID, message)
}
