package relay

import (
	"context"
	"strings"

	"github.com/openpost/backend/internal/inboxactivity"
	"github.com/openpost/backend/internal/platform"
)

// Post names a published post.
type Post struct {
	ExternalID string `json:"external_id"`
}

// Comment names a comment, with the answer to it when there is one.
type Comment struct {
	CommentID string `json:"comment_id"`
	Message   string `json:"message,omitempty"`
}

// PostComment is a new comment on a published post.
type PostComment struct {
	ExternalID string `json:"external_id"`
	Message    string `json:"message"`
}

// Mention is what a person typed after the @.
type Mention struct {
	Query string `json:"query"`
}

// Nothing is the answer of a call that has none.
type Nothing struct{}

var (
	DestinationOptions = reads("destination-options", func(ctx context.Context, network platform.DestinationOptionsProvider, channel Channel, input platform.DestinationOptionsInput) (map[string][]platform.DestinationOption, error) {
		return network.ListDestinationOptions(ctx, channel.AccessToken, input)
	})
	PublishingOptions = reads("publishing-options", func(ctx context.Context, network platform.PublishingOptionsProvider, channel Channel, input platform.PublishingOptionsInput) (platform.PublishingOptionsPage, error) {
		return network.SearchPublishingOptions(ctx, channel.AccessToken, input)
	})
	CreatePublishingOption = writes("publishing-option-create", func(ctx context.Context, network platform.PublishingOptionCreator, channel Channel, input platform.NewPublishingOption) (platform.DestinationOption, error) {
		return network.CreatePublishingOption(ctx, channel.AccessToken, input)
	})
	Capabilities = reads("capabilities", func(ctx context.Context, network platform.AccountCapabilityProvider, channel Channel, input platform.AccountCapabilityInput) (platform.AccountCapabilityResult, error) {
		input.WorkspaceID = channel.WorkspaceID
		return network.ResolveAccountPublishingCapabilities(ctx, channel.AccessToken, input)
	})
	Mentions = reads("mentions", func(ctx context.Context, network platform.MentionLookupAdapter, channel Channel, input Mention) ([]platform.MentionCandidate, error) {
		return network.LookupMentions(ctx, channel.AccessToken, input.Query)
	})
	ContentURL = reads("content-url", func(ctx context.Context, network platform.ContentURLResolver, channel Channel, input Post) (string, error) {
		return network.ResolveContentURL(ctx, channel.AccessToken, channel.ExternalID, input.ExternalID)
	})

	PublicID = reads("public-id", func(ctx context.Context, network platform.PublicIDResolver, channel Channel, input Post) (string, error) {
		return network.ResolvePublicID(ctx, channel.AccessToken, input.ExternalID)
	})

	AccountAnalytics = reads("account-analytics", func(ctx context.Context, network platform.AnalyticsAdapter, channel Channel, input platform.AccountAnalyticsRequest) (platform.AnalyticsValues, error) {
		return network.FetchAccountAnalytics(ctx, channel.AccessToken, channel.accountAnalytics(input))
	})
	ContentAnalytics = reads("content-analytics", func(ctx context.Context, network platform.AnalyticsAdapter, channel Channel, input platform.ContentAnalyticsRequest) (platform.AnalyticsValues, error) {
		return network.FetchContentAnalytics(ctx, channel.AccessToken, channel.contentAnalytics(input))
	})
	AccountMeasurements = reads("account-measurements", func(ctx context.Context, network platform.SemanticAnalyticsAdapter, channel Channel, input platform.AccountAnalyticsRequest) (platform.AnalyticsMeasurements, error) {
		return network.FetchAccountAnalyticsMeasurements(ctx, channel.AccessToken, channel.accountAnalytics(input))
	})
	ContentMeasurements = reads("content-measurements", func(ctx context.Context, network platform.SemanticAnalyticsAdapter, channel Channel, input platform.ContentAnalyticsRequest) (platform.AnalyticsMeasurements, error) {
		return network.FetchContentAnalyticsMeasurements(ctx, channel.AccessToken, channel.contentAnalytics(input))
	})

	Audience = reads("audience", func(ctx context.Context, network platform.AudienceProvider, channel Channel, input platform.AccountAnalyticsRequest) (platform.Audience, error) {
		return network.FetchAudience(ctx, channel.AccessToken, channel.accountAnalytics(input))
	})

	Comments = reads("comments", func(ctx context.Context, network platform.CommentAdapter, channel Channel, input Post) ([]platform.Comment, error) {
		return network.ListComments(ctx, channel.AccessToken, channel.ExternalID, input.ExternalID)
	})
	ReplyToComment = writes("comment-reply", func(ctx context.Context, network platform.CommentAdapter, channel Channel, input Comment) (string, error) {
		return network.ReplyToComment(ctx, channel.AccessToken, channel.ExternalID, input.CommentID, input.Message)
	})
	HideComment = writes("comment-hide", func(ctx context.Context, network platform.CommentAdapter, channel Channel, input Comment) (Nothing, error) {
		return Nothing{}, network.HideComment(ctx, channel.AccessToken, channel.ExternalID, input.CommentID)
	})
	UnhideComment = writes("comment-unhide", func(ctx context.Context, network platform.CommentRestorer, channel Channel, input Comment) (Nothing, error) {
		return Nothing{}, network.UnhideComment(ctx, channel.AccessToken, channel.ExternalID, input.CommentID)
	})
	CommentOnPost = writes("post-comment", func(ctx context.Context, network platform.CommentAdapter, channel Channel, input PostComment) (string, error) {
		return platform.CommentOnPost(ctx, network, channel.AccessToken, channel.ExternalID, input.ExternalID, input.Message)
	})
	DeleteComment = writes("comment-delete", func(ctx context.Context, network platform.CommentAdapter, channel Channel, input Comment) (Nothing, error) {
		return Nothing{}, network.DeleteComment(ctx, channel.AccessToken, channel.ExternalID, input.CommentID)
	})

	Activity = reads("activity", func(ctx context.Context, network platform.AccountActivityAdapter, channel Channel, input platform.AccountActivityRequest) (platform.AccountActivityPage, error) {
		return network.ListAccountActivity(ctx, channel.AccessToken, channel.ExternalID, input)
	})
	Review = reads("review", func(ctx context.Context, network platform.ReviewAdapter, channel Channel, input Comment) (platform.AccountActivityItem, error) {
		return network.GetReview(ctx, channel.AccessToken, channel.ExternalID, input.CommentID)
	})
	ReplyToReview = writes("review-reply", func(ctx context.Context, network platform.ReviewAdapter, channel Channel, input Comment) (inboxactivity.ReviewReply, error) {
		return network.SetReviewReply(ctx, channel.AccessToken, channel.ExternalID, input.CommentID, input.Message)
	})
	DeleteReviewReply = writes("review-reply-delete", func(ctx context.Context, network platform.ReviewAdapter, channel Channel, input Comment) (Nothing, error) {
		return Nothing{}, network.DeleteReviewReply(ctx, channel.AccessToken, channel.ExternalID, input.CommentID)
	})

	DeletePost = writes("post-delete", func(ctx context.Context, network platform.PublishedPostDeleter, channel Channel, input Post) (Nothing, error) {
		return Nothing{}, network.DeletePublishedPost(ctx, channel.AccessToken, channel.ExternalID, input.ExternalID)
	})
)

// What an account may read depends on its sign-in, which only the server
// holding it knows.
func (c Channel) accountAnalytics(input platform.AccountAnalyticsRequest) platform.AccountAnalyticsRequest {
	input.AccountID, input.CapabilityState = c.ExternalID, c.CapabilityState
	input.GrantedScopes = strings.Fields(c.GrantedScopes)
	return input
}

func (c Channel) contentAnalytics(input platform.ContentAnalyticsRequest) platform.ContentAnalyticsRequest {
	input.AccountID = c.ExternalID
	input.GrantedScopes = strings.Fields(c.GrantedScopes)
	return input
}
