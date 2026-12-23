package config

import "strings"

// Environment variables that keep a configured network closed to customers
// while the network still reviews PostMovo's app. Both are comma-separated.
const (
	// PostmovoNetworksInReviewEnv lists the networks still in review, as
	// platform ids: "instagram,threads".
	PostmovoNetworksInReviewEnv = "POSTMOVO_NETWORKS_IN_REVIEW"
	// PostmovoReviewWorkspacesEnv lists the workspace ids that may connect them
	// anyway: the reviewers' and PostMovo's own test workspaces.
	PostmovoReviewWorkspacesEnv = "POSTMOVO_REVIEW_WORKSPACES"
)

// PostmovoNetworkReview holds both lists.
type PostmovoNetworkReview struct {
	Networks   []string
	Workspaces []string
}

func loadPostmovoNetworkReview() PostmovoNetworkReview {
	return PostmovoNetworkReview{
		Networks:   lowerList(getEnvDefault(PostmovoNetworksInReviewEnv, "")),
		Workspaces: lowerList(getEnvDefault(PostmovoReviewWorkspacesEnv, "")),
	}
}

func lowerList(raw string) []string {
	var items []string
	for item := range strings.SplitSeq(raw, ",") {
		if item = strings.ToLower(strings.TrimSpace(item)); item != "" {
			items = append(items, item)
		}
	}
	return items
}
