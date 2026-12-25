package deliveryfailure

import (
	"errors"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/openpost/backend/internal/capabilities"
	"github.com/openpost/backend/internal/platform"
	"github.com/openpost/backend/internal/posttext"
	"github.com/openpost/backend/internal/services/providerwrite"
)

const (
	KindValidation         = "validation"
	KindAuthExpired        = "auth_expired"
	KindReconnectRequired  = "reconnect_required"
	KindPermission         = "permission"
	KindBillingRequired    = "billing_required"
	KindDuplicateContent   = "duplicate_content"
	KindRateLimited        = "rate_limited"
	KindNetwork            = "network"
	KindProviderServer     = "provider_server"
	KindProviderProcessing = "provider_processing"
	KindUnknown            = "unknown"
)

const (
	ActionEdit      = "edit"
	ActionReconnect = "reconnect"
	ActionBilling   = "billing"
	ActionRetry     = "retry"
	ActionProvider  = "open_provider"
)

type Failure struct {
	Subcode    string
	TraceID    string
	Kind       string
	Message    string
	Code       string
	HTTPStatus int
	Retryable  bool
	RetryAfter time.Duration
	Action     string
}

// ClassifiedError allows domain errors to supply their own Failure without
// coupling this package back to domain packages such as publisher.
type ClassifiedError interface {
	DeliveryFailure() Failure
}

// CredentialCauseError marks a failure to obtain or refresh an account
// credential while exposing the underlying error for transient classification.
type CredentialCauseError interface {
	CredentialCause() error
}

func Classify(err error) Failure {
	if err == nil {
		return Failure{}
	}
	if failure, ok := classifyLocalFailure(err); ok {
		return failure
	}
	if retryAfter, pending := providerwrite.IsPending(err); pending {
		return pendingProviderFailure(err, retryAfter)
	}
	if errors.Is(err, providerwrite.ErrReconciliationExpired) {
		failure := classifyAmbiguousWrite(err)
		failure.Kind = KindProviderProcessing
		failure.Code = "provider_reconciliation_expired"
		return failure
	}
	if providerwrite.IsAmbiguous(err) {
		return classifyAmbiguousWrite(err)
	}
	// Without a verdict on the media the failure is classified by its cause.
	if retryClass, ok := platform.MediaRetryClassificationForError(err); ok && retryClass != platform.MediaRetryNone {
		return classifyMediaUploadFailure(err, retryClass)
	}
	// A typed provider response outranks message heuristics: a rejected
	// request that mentions processing is still a definite rejection.
	if failure, ok := classifyProviderHTTPFailure(err); ok {
		return failure
	}
	lower := strings.ToLower(err.Error())
	if strings.Contains(lower, "processing") &&
		(strings.Contains(lower, "failed") || strings.Contains(lower, "timeout")) {
		return failureForKind(KindProviderProcessing, "", 0, 0)
	}

	var statusErr huma.StatusError
	if errors.As(err, &statusErr) && statusErr.GetStatus() == http.StatusPaymentRequired {
		return failureForKind(KindBillingRequired, "", http.StatusPaymentRequired, 0)
	}
	if platform.IsNetworkError(err) {
		return failureForKind(KindNetwork, "", 0, 0)
	}
	return classifyFailureMessage(lower)
}

// classifyCredentialFailure keeps a transient token-endpoint failure retryable.
// Every other failure to obtain a credential requires reconnecting the account.
func classifyCredentialFailure(cause error) Failure {
	if platform.IsNetworkError(cause) || platform.IsCanceledRequest(cause) {
		return failureForKind(KindNetwork, "", 0, 0)
	}
	if failure, ok := classifyProviderHTTPFailure(cause); ok &&
		(failure.Retryable || failure.Action == ActionReconnect) {
		return failure
	}
	return failureForKind(KindReconnectRequired, "", 0, 0)
}

func classifyLocalFailure(err error) (Failure, bool) {
	var limit platform.TikTokPublishError
	if errors.As(err, &limit) && limit.Valid() {
		action := ActionEdit
		if limit == platform.TikTokPostingUnavailable {
			action = ActionProvider
		}
		return Failure{Kind: KindValidation, Code: string(limit), Action: action, Message: limit.Error()}, true
	}
	if errors.Is(err, posttext.ErrInvalid) || errors.Is(err, posttext.ErrMetadataRequired) {
		return failureForKind(KindValidation, "mention_choice_invalid", 0, 0), true
	}
	var credential CredentialCauseError
	if errors.As(err, &credential) {
		return classifyCredentialFailure(credential.CredentialCause()), true
	}
	var classified ClassifiedError
	if errors.As(err, &classified) {
		return classified.DeliveryFailure(), true
	}
	var recovered *PanicError
	if errors.As(err, &recovered) {
		return Failure{
			Kind:    KindUnknown,
			Code:    "publication_panic",
			Action:  ActionEdit,
			Message: "PostMovo could not finish publishing this post.",
		}, true
	}
	return Failure{}, false
}

func classifyAmbiguousWrite(err error) Failure {
	if retryAfter, retryable := providerwrite.IsRetryable(err); retryable {
		failure := failureForKind(KindProviderProcessing, "idempotent_provider_retry", 0, retryAfter)
		failure.Message = "The connection to the provider broke off. PostMovo will try again without posting twice."
		return failure
	}
	failure := failureForKind(KindUnknown, "ambiguous_provider_write", 0, 0)
	failure.Message = "The provider may have published this post already, so PostMovo did not send it again. Check there before you try again."
	failure.Action = ActionProvider
	failure.Retryable = false
	return failure
}

func classifyProviderHTTPFailure(err error) (Failure, bool) {
	var providerErr *platform.HTTPError
	if !errors.As(err, &providerErr) {
		return Failure{}, false
	}
	if failure, ok := classifyProviderSpecificFailure(err, providerErr); ok {
		return failure, true
	}
	code := strings.ToLower(providerErr.Code)
	kind := providerFailureKindByStatus(providerErr.StatusCode, code)
	if kind == "" {
		return Failure{}, false
	}
	failure := failureForKind(kind, providerErr.Code, providerErr.StatusCode, providerErr.RetryAfter)
	if override, ok := providerFailureOverrides[code]; ok && (override.kind == "" || override.kind == kind) {
		failure.Message = override.message
		if override.action != "" {
			failure.Action = override.action
		}
	}
	failure.Subcode = providerErr.Subcode
	failure.TraceID = providerErr.TraceID
	return failure, true
}

// providerFailureOverride replaces the generic guidance for a provider code.
// An empty action keeps the action of the classified kind; a kind limits the
// override to that classification.
type providerFailureOverride struct {
	message string
	action  string
	kind    string
}

var providerFailureOverrides = map[string]providerFailureOverride{
	"x:credits_depleted": {
		message: "The X developer account has run out of API credits. Add credits in the X developer console, then try again.",
		action:  ActionProvider,
	},
	"bluesky:unconfirmed_email": {
		message: "Verify your email in Bluesky before publishing videos. Text and image posts remain available.",
		action:  ActionProvider,
	},
	"devnull:signature_rejected": {
		message: "dev/null rejected the commit signature. Reconnect with the SSH key on your GitHub account.",
		action:  ActionReconnect,
	},
	"devnull:key_or_user_unknown": {
		message: "dev/null did not recognize this SSH key or user. Add the key to GitHub, sign in at dev-null.sh, then reconnect.",
		action:  ActionReconnect,
	},
	"devnull:commit_rejected": {
		message: "dev/null rejected the commit. It may exceed 4000 characters, 3 images, or 10 MB per image.",
		action:  ActionEdit,
	},
	"devnull:rate_limited": {
		message: "dev/null allows 10 commits a minute. PostMovo will retry.",
	},
	"google:invalid_rapt": {
		message: "Google asks for a new sign-in, or your Google Workspace administrator must allow PostMovo first. Then reconnect this channel.",
		action:  ActionReconnect,
	},
	"pinterest:board_permission:29": {
		message: "This Pinterest account cannot publish to the chosen board. Choose another board, or reconnect the channel if its access changed.",
		action:  ActionEdit,
	},
	"youtube:thumbnail_channel_verification_required": {
		message: "YouTube published the video without your thumbnail: it takes one only from channels with a verified phone number. Verify yours at youtube.com/verify, then set the thumbnail on YouTube.",
		action:  ActionProvider,
	},
	"youtube:thumbnail_refused": {
		message: "YouTube published the video without your thumbnail. Set it in YouTube Studio.",
		action:  ActionProvider,
	},
	"youtube:caption_refused": {
		message: "YouTube published the video without your caption file. Add captions in YouTube Studio.",
		action:  ActionProvider,
	},
	"youtube:playlist_refused": {
		message: "YouTube published the video but did not add it to the playlist. Add it in YouTube Studio.",
		action:  ActionProvider,
	},
	"peertube:thumbnail_refused": {
		message: "PeerTube published the video without your thumbnail. Set it on PeerTube.",
		action:  ActionProvider,
	},
	"peertube:caption_refused": {
		message: "PeerTube published the video without your caption file. Add captions on PeerTube.",
		action:  ActionProvider,
	},
	"discord_attach_files_permission_lost": {
		message: "Allow Attach Files for the bot in this Discord channel, or remove the attachments.",
		kind:    KindPermission,
	},
	"discord_mention_permission_lost": {
		message: "Allow the bot to mention those roles, people or @everyone in this Discord channel, or change who the post mentions.",
		kind:    KindPermission,
		action:  ActionEdit,
	},
	"community_unknown":                           {message: "The provider does not know this community. Choose another one, then publish again."},
	"community_moderators_only":                   {message: "Only moderators can post in this community. Choose another one, then publish again."},
	"slack:not_in_channel":                        {message: slackChannelLostMessage},
	"slack:channel_not_found":                     {message: slackChannelLostMessage},
	"slack:is_archived":                           {message: "This Slack channel is archived. Restore it in Slack, then publish again."},
	"slack:restricted_action":                     {message: slackChannelRestrictedMessage},
	"slack:restricted_action_read_only_channel":   {message: slackChannelRestrictedMessage},
	"slack:restricted_action_thread_only_channel": {message: slackChannelRestrictedMessage},
}

// MissingExtras says what a network left out of a post it published.
func MissingExtras(codes []string) string {
	messages := make([]string, 0, len(codes))
	for _, code := range codes {
		if message := providerFailureOverrides[code].message; message != "" {
			messages = append(messages, message)
		}
	}
	return strings.Join(messages, " ")
}

const (
	slackChannelLostMessage       = "PostMovo cannot reach this Slack channel. Invite PostMovo to it in Slack, then publish again."
	slackChannelRestrictedMessage = "This Slack channel does not let PostMovo post. Ask an admin of the Slack workspace to allow it, then publish again."
)

func classifyProviderSpecificFailure(err error, providerErr *platform.HTTPError) (Failure, bool) {
	if providerErr.Code == "youtube:daily_upload_quota_exceeded" {
		failure := failureForKind(KindRateLimited, providerErr.Code, providerErr.StatusCode, 0)
		failure.Message = "YouTube takes no more uploads from PostMovo today. Reschedule this post for tomorrow."
		failure.Retryable = false
		failure.Action = ActionEdit
		return failure, true
	}
	if providerErr.Code == "discord:bot_token_invalid" {
		// The instance-configured bot token is server configuration, not a
		// user credential. Reconnecting the user's Discord OAuth cannot fix
		// it, so the failure must not mark their account for reconnection.
		failure := failureForKind(KindPermission, providerErr.Code, providerErr.StatusCode, 0)
		failure.Message = "Discord rejected PostMovo's bot. This is not your channel's fault: contact support, then publish again."
		return failure, true
	}
	if providerErr.Code == "pinterest:create_timeout:21" {
		// Pinterest timed out creating the Pin without confirming whether it
		// succeeded. Never auto-retry because replaying POST /v5/pins can
		// create a duplicate Pin.
		failure := failureForKind(KindProviderProcessing, providerErr.Code, providerErr.StatusCode, 0)
		failure.Retryable = false
		failure.Action = ActionProvider
		failure.Message = "Pinterest took too long to answer, so the Pin may be published already. Check Pinterest before you try again."
		return failure, true
	}
	if providerErr.Code == "pinterest:temporarily_refused:1" {
		failure := failureForKind(KindProviderServer, providerErr.Code, providerErr.StatusCode, 0)
		failure.Retryable = true
		failure.Action = ActionRetry
		failure.Message = "Pinterest refused this Pin for now. PostMovo will try again."
		return failure, true
	}
	if providerErr.Code == "linkedin:duplicate_content" {
		failure := failureForKind(KindDuplicateContent, providerErr.Code, providerErr.StatusCode, 0)
		failure.Retryable = false
		failure.Action = ActionEdit
		failure.Message = "LinkedIn says this post is a duplicate of one that exists. Check LinkedIn before you change or publish it again."
		return failure, true
	}
	return classifyMetaFailure(err, providerErr)
}

func providerFailureKindByStatus(status int, code string) string {
	switch {
	case strings.Contains(code, "duplicate") || status == http.StatusConflict:
		return KindDuplicateContent
	case strings.Contains(code, "expired"):
		return KindAuthExpired
	case status == http.StatusUnauthorized:
		return KindReconnectRequired
	case status == http.StatusForbidden:
		return KindPermission
	case status == http.StatusPaymentRequired:
		return KindBillingRequired
	case status == http.StatusTooManyRequests:
		return KindRateLimited
	case status == http.StatusBadRequest || status == http.StatusUnprocessableEntity:
		return KindValidation
	case status >= 500:
		return KindProviderServer
	default:
		return ""
	}
}

type metaFailureSpec struct {
	kind      string
	retryable bool
}

var metaFailureSpecs = map[string]metaFailureSpec{
	"meta:checkpoint:190:459":                {kind: KindReconnectRequired},
	"meta:checkpoint:instagram":              {kind: KindReconnectRequired},
	"meta:missing_page_role:190:492":         {kind: KindPermission},
	"meta:nonexistent:100:33":                {kind: KindValidation},
	"meta:rate_limit:368:1390008":            {kind: KindRateLimited, retryable: true},
	"meta:trial_reel_limit:2207078":          {kind: KindRateLimited, retryable: true},
	"meta:media_silent_audio:2207082":        {kind: KindProviderProcessing, retryable: true},
	"meta:media_not_ready:9004:2207052":      {kind: KindProviderProcessing},
	"meta:invalid_collaborator:110:2207018":  {kind: KindValidation},
	"meta:first_comment_rejected:20:1772107": {kind: KindValidation},
	"meta:invalid_link_attachment:4279047":   {kind: KindValidation},
	"meta:media_url_blocked_by_robots":       {kind: KindValidation},
	"meta:media_format:2207085":              {kind: KindValidation},
	// The adapter already retried the download within the publish. Offer a
	// retry without editing, but do not repeat it unattended: a URL Threads
	// cannot reach usually needs the operator to fix the media host.
	platform.MetaMediaDownloadFailedCode: {kind: KindProviderProcessing},
}

// classifyMetaFailure maps normalized Meta error codes to failure kinds with
// distinct recovery actions: checkpoint and expired credentials reconnect,
// a lost Page role reconnects after an admin grants it back, terminal media
// or missing objects ask for an edit, and transient outages retry.
func classifyMetaFailure(err error, providerErr *platform.HTTPError) (Failure, bool) {
	spec, ok := metaFailureSpecs[providerErr.Code]
	if !ok && strings.HasPrefix(providerErr.Code, "meta:media_rejected:") {
		spec = metaFailureSpec{kind: KindValidation}
		ok = true
	}
	if !ok {
		return Failure{}, false
	}
	failure := failureForKind(spec.kind, providerErr.Code, providerErr.StatusCode, providerErr.RetryAfter)
	failure.Retryable = spec.retryable
	if message := platform.MetaFailureMessageForItem(providerErr.Code, platform.FailedMediaItem(err)); message != "" {
		failure.Message = message
	}
	if providerErr.Code == "meta:missing_page_role:190:492" {
		// The fix happens in the provider (Page admin grants a role) and
		// completes with a reconnect, not by opening the provider post.
		failure.Action = ActionReconnect
	}
	failure.Subcode = providerErr.Subcode
	failure.TraceID = providerErr.TraceID
	return failure, true
}

func classifyFailureMessage(lower string) Failure {
	switch {
	case strings.Contains(lower, "quota exceeded"):
		return failureForKind(KindBillingRequired, "", http.StatusPaymentRequired, 0)
	case strings.Contains(lower, "refresh") || strings.Contains(lower, "auth error") ||
		strings.Contains(lower, "token"):
		return failureForKind(KindReconnectRequired, "", 0, 0)
	case strings.Contains(lower, "duplicate"):
		return failureForKind(KindDuplicateContent, "", 0, 0)
	case strings.Contains(lower, "permission") || strings.Contains(lower, "scope"):
		return failureForKind(KindPermission, "", 0, 0)
	case strings.Contains(lower, "validation") || strings.Contains(lower, "required") ||
		strings.Contains(lower, "unsupported"):
		return failureForKind(KindValidation, "", 0, 0)
	}
	return failureForKind(KindUnknown, "", 0, 0)
}

func failureForKind(kind, code string, status int, retryAfter time.Duration) Failure {
	failure := Failure{
		Kind:       kind,
		Code:       code,
		HTTPStatus: status,
		RetryAfter: retryAfter,
	}
	switch kind {
	case KindValidation:
		failure.Message = "The provider rejected this post. Change its text, media or settings, then publish again."
		failure.Action = ActionEdit
	case KindAuthExpired:
		failure.Message = "The provider signed this channel out. Reconnect it, then publish again."
		failure.Action = ActionReconnect
	case KindReconnectRequired:
		failure.Message = "Reconnect this channel, then publish again."
		failure.Action = ActionReconnect
	case KindPermission:
		failure.Message = "The provider did not allow this post. Reconnect the channel and approve every permission it asks for, then publish again."
		failure.Action = ActionProvider
	case KindBillingRequired:
		failure.Message = "Your plan does not allow this post. Upgrade under Settings › Plans and billing, then publish again."
		failure.Action = ActionBilling
	case KindDuplicateContent:
		failure.Message = "The provider rejected this post as a duplicate of a recent one. Change its text or media, then publish again."
		failure.Action = ActionEdit
	case KindRateLimited:
		failure.Message = "The provider limits how often this channel can post. PostMovo will try again."
		failure.Action = ActionRetry
		failure.Retryable = true
	case KindNetwork:
		failure.Message = "The provider could not be reached. PostMovo will try again."
		failure.Action = ActionRetry
		failure.Retryable = true
	case KindProviderServer:
		failure.Message = "The provider is not available right now. PostMovo will try again."
		failure.Action = ActionRetry
		failure.Retryable = true
	case KindProviderProcessing:
		failure.Message = "The provider did not finish processing the media. PostMovo will try again."
		failure.Action = ActionRetry
		failure.Retryable = true
	default:
		failure.Kind = KindUnknown
		failure.Message = "The provider could not publish this post and gave no reason. Check its text and media, then publish again. If it keeps failing, reconnect the channel."
		failure.Action = ActionEdit
	}
	return failure
}

// RetryDelay returns bounded exponential backoff with caller-supplied jitter.
// jitterFraction is clamped to [-0.2, 0.2] for a predictable retry window.
func RetryDelay(attempt int, retryAfter time.Duration, jitterFraction float64) time.Duration {
	if attempt < 1 {
		attempt = 1
	}
	base := 30 * time.Second * time.Duration(math.Pow(2, float64(attempt-1)))
	if base > 15*time.Minute {
		base = 15 * time.Minute
	}
	if retryAfter > base {
		base = retryAfter
	}
	if base > 30*time.Minute {
		base = 30 * time.Minute
	}
	jitterFraction = max(-0.2, min(0.2, jitterFraction))
	return time.Duration(float64(base) * (1 + jitterFraction))
}

func pendingProviderFailure(err error, retryAfter time.Duration) Failure {
	failure := failureForKind(KindProviderProcessing, "provider_submission_pending", 0, retryAfter)
	failure.Message = "The provider is still processing this post. PostMovo keeps checking and does not send it again."
	var outcome *providerwrite.OutcomeError
	if errors.As(err, &outcome) && outcome.ProviderState == "inbox_delivered" {
		failure.Code = "tiktok_inbox_delivered"
		failure.Action = ActionProvider
		failure.Message = "This post is in your TikTok inbox. Open TikTok to publish it."
	}
	return failure
}

func classifyMediaUploadFailure(err error, retryClass platform.MediaRetryClassification) Failure {
	if retryClass != platform.MediaRetryTerminal {
		if failure, ok := classifyProviderHTTPFailure(err); ok {
			return failure
		}
	}
	failure := failureForKind(KindProviderProcessing, "", 0, 0)
	if retryClass == platform.MediaRetryTerminal {
		failure.Message = "The provider could not use this media. Replace it, then publish again."
		failure.Retryable = false
		failure.Action = ActionEdit
	}
	return failure
}

// Named replaces the generic "the provider" wording with the network's display
// name so a failed post says which network needs attention.
func (f Failure) Named(provider string) Failure {
	name := strings.TrimSpace(capabilities.ProviderDisplayName(provider))
	if name == "" {
		return f
	}
	f.Message = strings.NewReplacer("The provider", name, "the provider", name).Replace(f.Message)
	return f
}
