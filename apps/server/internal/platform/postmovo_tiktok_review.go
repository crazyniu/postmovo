package platform

import (
	"slices"
	"strings"
)

// PostMovo fork: until TikTok has audited the app, a Direct Post is limited to
// private accounts, private posts and five people a day. Customers therefore
// send videos to their TikTok inbox, and only the review workspaces see
// Direct Post.

const (
	tiktokDirectPostInReviewReason = "TikTok is still reviewing direct posts from PostMovo. Choose Send to TikTok inbox and finish the post in the TikTok app."
	tiktokInteractionOffReason     = "Turned off in this account's TikTok settings."
)

type tiktokDirectPostReview struct {
	active     bool
	workspaces []string
}

func (r tiktokDirectPostReview) open(workspaceID string) bool {
	return !r.active || slices.Contains(r.workspaces, strings.ToLower(workspaceID))
}
