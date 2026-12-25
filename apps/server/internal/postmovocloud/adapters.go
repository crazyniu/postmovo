package postmovocloud

import (
	"context"
	"errors"
	"io"
	"strconv"

	"github.com/openpost/backend/internal/capabilities"
	"github.com/openpost/backend/internal/inboxactivity"
	"github.com/openpost/backend/internal/platform"
	"github.com/openpost/backend/internal/platform/relay"
)

var errSignsInThere = errors.New("this channel signs in on PostMovo's cloud")

// channels is what every network has: sign-in, profile and publishing. An
// adapter adds the features its network has besides, because the app looks for
// a feature by the methods an adapter has.
type channels struct {
	cloud   *Cloud
	network string
}

// Of returns the account an adapter's channels sign in with. A network's own
// adapter has none.
func Of(adapter any) *Cloud {
	if connected, ok := adapter.(interface{ account() *Cloud }); ok {
		return connected.account()
	}
	return nil
}

func (c channels) account() *Cloud { return c.cloud }

func (c channels) GenerateAuthURL(string) (string, map[string]string) { return "", nil }

func (c channels) ExchangeCode(context.Context, string, map[string]string) (*platform.TokenResult, error) {
	return nil, errSignsInThere
}

func (c channels) RefreshCapability() platform.RefreshCapability {
	return platform.RefreshCapability{CredentialSource: platform.RefreshCredentialNone}
}

func (c channels) RefreshToken(context.Context, platform.RefreshTokenInput) (*platform.TokenResult, error) {
	return nil, errSignsInThere
}

func (c channels) UploadMedia(context.Context, string, string, string, io.Reader) (string, error) {
	return "", errSignsInThere
}

func (c channels) GetProfile(ctx context.Context, token string) (*platform.UserProfile, error) {
	channel, err := parseChannel(token)
	if err != nil {
		return nil, err
	}
	info, err := c.cloud.describe(ctx, channel.accountID)
	if err != nil {
		return nil, err
	}
	return &platform.UserProfile{
		ID: info.ExternalID, Username: info.Username, AvatarURL: info.AvatarURL, CapabilityState: throughCloud(info.CapabilityState),
	}, nil
}

func (c channels) RefreshAccountMetadata(ctx context.Context, token string, _ platform.AccountMetadataRequest) (*platform.UserProfile, error) {
	return c.GetProfile(ctx, token)
}

func (c channels) AuthorizationGrantDescriptor() platform.AuthorizationGrantDescriptor {
	return platform.AuthorizationGrantDescriptor{
		ProjectID: "postmovo-cloud", ExecutionMode: platform.ConnectionModePostMovo, Evidence: map[string]string{"source": "postmovo_cloud"},
	}
}

func (c channels) RevokeAuthorization(ctx context.Context, token string) error {
	channel, err := parseChannel(token)
	if err != nil {
		return nil //nolint:nilerr // A channel the cloud never had needs no goodbye.
	}
	return c.cloud.release(ctx, channel.accountID)
}

// through makes a relay call for the channel a token names.
func through[In, Out any](ctx context.Context, cloud *Cloud, token string, call relay.Call[In, Out], input In) (Out, error) {
	channel, err := parseChannel(token)
	if err != nil {
		var none Out
		return none, err
	}
	return call.Do(ctx, cloud, channel.accountID, input)
}

// The features below ask the cloud. What a network can do at all needs no
// call, so that comes from the network's own adapter in this program.

type engagement struct {
	cloud  *Cloud
	native interface {
		EngagementSupport() platform.EngagementSupport
	}
}

func (e engagement) EngagementSupport() platform.EngagementSupport {
	return e.native.EngagementSupport()
}

func (e engagement) ListComments(ctx context.Context, token, _, externalID string) ([]platform.Comment, error) {
	return through(ctx, e.cloud, token, relay.Comments, relay.Post{ExternalID: externalID})
}

func (e engagement) ReplyToComment(ctx context.Context, token, _, commentID, message string) (string, error) {
	return through(ctx, e.cloud, token, relay.ReplyToComment, relay.Comment{CommentID: commentID, Message: message})
}

func (e engagement) HideComment(ctx context.Context, token, _, commentID string) error {
	_, err := through(ctx, e.cloud, token, relay.HideComment, relay.Comment{CommentID: commentID})
	return err
}

func (e engagement) UnhideComment(ctx context.Context, token, _, commentID string) error {
	_, err := through(ctx, e.cloud, token, relay.UnhideComment, relay.Comment{CommentID: commentID})
	return err
}

func (e engagement) CommentOnPost(ctx context.Context, token, _, externalID, message string) (string, error) {
	return through(ctx, e.cloud, token, relay.CommentOnPost, relay.PostComment{ExternalID: externalID, Message: message})
}

func (e engagement) DeleteComment(ctx context.Context, token, _, commentID string) error {
	_, err := through(ctx, e.cloud, token, relay.DeleteComment, relay.Comment{CommentID: commentID})
	return err
}

type analytics struct {
	cloud  *Cloud
	native interface {
		AnalyticsSupport() platform.AnalyticsSupport
	}
}

func (a analytics) AnalyticsSupport() platform.AnalyticsSupport { return a.native.AnalyticsSupport() }

func (a analytics) FetchAccountAnalytics(ctx context.Context, token string, input platform.AccountAnalyticsRequest) (platform.AnalyticsValues, error) {
	return through(ctx, a.cloud, token, relay.AccountAnalytics, input)
}

func (a analytics) FetchContentAnalytics(ctx context.Context, token string, input platform.ContentAnalyticsRequest) (platform.AnalyticsValues, error) {
	return through(ctx, a.cloud, token, relay.ContentAnalytics, input)
}

type audience struct{ cloud *Cloud }

func (a audience) FetchAudience(ctx context.Context, token string, input platform.AccountAnalyticsRequest) (platform.Audience, error) {
	return through(ctx, a.cloud, token, relay.Audience, input)
}

type measurements struct{ cloud *Cloud }

func (m measurements) FetchAccountAnalyticsMeasurements(ctx context.Context, token string, input platform.AccountAnalyticsRequest) (platform.AnalyticsMeasurements, error) {
	return through(ctx, m.cloud, token, relay.AccountMeasurements, input)
}

func (m measurements) FetchContentAnalyticsMeasurements(ctx context.Context, token string, input platform.ContentAnalyticsRequest) (platform.AnalyticsMeasurements, error) {
	return through(ctx, m.cloud, token, relay.ContentMeasurements, input)
}

type limits struct {
	cloud  *Cloud
	native platform.AccountCapabilityKeyer
}

func (l limits) AccountCapabilityKeyInput(input platform.AccountCapabilityInput) string {
	return l.native.AccountCapabilityKeyInput(input)
}

func (l limits) ResolveAccountPublishingCapabilities(ctx context.Context, token string, input platform.AccountCapabilityInput) (platform.AccountCapabilityResult, error) {
	result, err := through(ctx, l.cloud, token, relay.Capabilities, input)
	if len(result.State) > 0 {
		result.State = throughCloud(result.State)
	}
	return result, err
}

type activity struct {
	cloud  *Cloud
	native interface {
		AccountActivitySupport() []platform.AccountActivitySupport
	}
}

func (a activity) AccountActivitySupport() []platform.AccountActivitySupport {
	return a.native.AccountActivitySupport()
}

func (a activity) ListAccountActivity(ctx context.Context, token, _ string, input platform.AccountActivityRequest) (platform.AccountActivityPage, error) {
	return through(ctx, a.cloud, token, relay.Activity, input)
}

type reviews struct{ cloud *Cloud }

func (r reviews) GetReview(ctx context.Context, token, _, reviewID string) (platform.AccountActivityItem, error) {
	return through(ctx, r.cloud, token, relay.Review, relay.Comment{CommentID: reviewID})
}

func (r reviews) SetReviewReply(ctx context.Context, token, _, reviewID, message string) (inboxactivity.ReviewReply, error) {
	return through(ctx, r.cloud, token, relay.ReplyToReview, relay.Comment{CommentID: reviewID, Message: message})
}

func (r reviews) DeleteReviewReply(ctx context.Context, token, _, reviewID string) error {
	_, err := through(ctx, r.cloud, token, relay.DeleteReviewReply, relay.Comment{CommentID: reviewID})
	return err
}

type choices struct{ cloud *Cloud }

func (o choices) ListDestinationOptions(ctx context.Context, token string, input platform.DestinationOptionsInput) (map[string][]platform.DestinationOption, error) {
	return through(ctx, o.cloud, token, relay.DestinationOptions, input)
}

type search struct{ cloud *Cloud }

func (s search) SearchPublishingOptions(ctx context.Context, token string, input platform.PublishingOptionsInput) (platform.PublishingOptionsPage, error) {
	return through(ctx, s.cloud, token, relay.PublishingOptions, input)
}

type newChoice struct{ cloud *Cloud }

func (n newChoice) CreatePublishingOption(ctx context.Context, token string, input platform.NewPublishingOption) (platform.DestinationOption, error) {
	return through(ctx, n.cloud, token, relay.CreatePublishingOption, input)
}

type links struct{ cloud *Cloud }

func (l links) ResolveContentURL(ctx context.Context, token, _, externalID string) (string, error) {
	return through(ctx, l.cloud, token, relay.ContentURL, relay.Post{ExternalID: externalID})
}

type deletion struct{ cloud *Cloud }

func (d deletion) DeletePublishedPost(ctx context.Context, token, _, externalID string) error {
	_, err := through(ctx, d.cloud, token, relay.DeletePost, relay.Post{ExternalID: externalID})
	return err
}

type facebook struct {
	channels
	engagement
	analytics
	links
	deletion
}

type instagram struct {
	channels
	engagement
	analytics
	audience
	links
	search
	deletion
}

type threads struct {
	channels
	engagement
	analytics
	audience
	links
	search
	activity
}

type tiktok struct {
	channels
	analytics
	limits
	choices
	words interface {
		AnalyticsFailureMessage(status platform.AnalyticsStatus, code string) string
	}
}

func (t tiktok) AnalyticsFailureMessage(status platform.AnalyticsStatus, code string) string {
	return t.words.AnalyticsFailureMessage(status, code)
}

func (t tiktok) ResolvePublicID(ctx context.Context, token, externalID string) (string, error) {
	if _, err := strconv.ParseUint(externalID, 10, 64); err == nil {
		return externalID, nil // Public videos have numbers, submissions don't.
	}
	return through(ctx, t.channels.cloud, token, relay.PublicID, relay.Post{ExternalID: externalID})
}

type googleBusiness struct {
	channels
	analytics
	measurements
	limits
	choices
	search
	links
	activity
	reviews
}

type pinterest struct {
	channels
	analytics
	measurements
	choices
	search
	newChoice
}

type linkedIn struct {
	channels
	engagement
	analytics
	accounts platform.AccountAnalyticsSupportResolver
}

func (l linkedIn) AnalyticsSupportForAccount(input platform.AnalyticsAccountContext) platform.AnalyticsSupport {
	return l.accounts.AnalyticsSupportForAccount(input)
}

func (l linkedIn) LookupMentions(ctx context.Context, token, query string) ([]platform.MentionCandidate, error) {
	return through(ctx, l.channels.cloud, token, relay.Mentions, relay.Mention{Query: query})
}

type tumblr struct {
	channels
	choices
	deletion
}

// erasable is a network that only adds deleting a post.
type erasable struct {
	channels
	deletion
}

// Adapters makes the adapter of every network the cloud can connect. X has
// publishing only: it bills every read, so its numbers and comments stay in
// the cloud's own app, which budgets them. YouTube is not here: its rules do
// not let the cloud pass it on (internal/youtubepolicy), so a server connects
// it with a Google app of its own.
func (c *Cloud) Adapters() map[string]platform.Adapter {
	var (
		fb       = platform.NewFacebookAdapter("", "", "")
		ig       = platform.NewInstagramAdapter("", "", "")
		th       = platform.NewThreadsAdapter("", "", "")
		tt       = platform.NewTikTokAdapterWithCapabilities("", "", "", platform.TikTokDefaultScopeCapabilities())
		business = platform.NewGoogleBusinessAdapter("", "", "")
		pins     = platform.NewPinterestAdapter("", "", "")
		li       = platform.NewLinkedInAdapter("", "", "", true, true)
	)
	on := func(network string) channels { return channels{cloud: c, network: network} }
	return map[string]platform.Adapter{
		capabilities.ProviderFacebook: facebook{
			channels: on(capabilities.ProviderFacebook), engagement: engagement{c, fb}, analytics: analytics{c, fb}, links: links{c}, deletion: deletion{c},
		},
		capabilities.ProviderInstagram: instagram{
			channels: on(capabilities.ProviderInstagram), engagement: engagement{c, ig}, analytics: analytics{c, ig}, audience: audience{c}, links: links{c}, search: search{c}, deletion: deletion{c},
		},
		capabilities.ProviderThreads: threads{
			channels: on(capabilities.ProviderThreads), engagement: engagement{c, th}, analytics: analytics{c, th}, audience: audience{c}, links: links{c}, search: search{c}, activity: activity{c, th},
		},
		capabilities.ProviderTikTok: tiktok{channels: on(capabilities.ProviderTikTok), analytics: analytics{c, tt}, limits: limits{c, tt}, choices: choices{c}, words: tt},
		capabilities.ProviderGoogleBusiness: googleBusiness{
			channels: on(capabilities.ProviderGoogleBusiness), analytics: analytics{c, business}, measurements: measurements{c}, limits: limits{c, business},
			choices: choices{c}, search: search{c}, links: links{c}, activity: activity{c, business}, reviews: reviews{c},
		},
		capabilities.ProviderPinterest: pinterest{
			channels: on(capabilities.ProviderPinterest), analytics: analytics{c, pins}, measurements: measurements{c}, choices: choices{c}, search: search{c}, newChoice: newChoice{c},
		},
		capabilities.ProviderLinkedIn: linkedIn{channels: on(capabilities.ProviderLinkedIn), engagement: engagement{c, li}, analytics: analytics{c, li}, accounts: li},
		capabilities.ProviderX:        on(capabilities.ProviderX),
		capabilities.ProviderSlack:    erasable{channels: on(capabilities.ProviderSlack), deletion: deletion{c}},
		capabilities.ProviderTumblr:   tumblr{channels: on(capabilities.ProviderTumblr), choices: choices{c}, deletion: deletion{c}},
		capabilities.ProviderTwitch:   erasable{channels: on(capabilities.ProviderTwitch), deletion: deletion{c}},
		capabilities.ProviderKick:     erasable{channels: on(capabilities.ProviderKick), deletion: deletion{c}},
		capabilities.ProviderDribbble: erasable{channels: on(capabilities.ProviderDribbble), deletion: deletion{c}},
	}
}
