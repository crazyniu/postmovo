package postmovocloud

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/openpost/backend/internal/deliveryfailure"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/platform"
	"github.com/openpost/backend/internal/services/providerwrite"
	"github.com/openpost/backend/internal/services/publications"
)

// inboxDelivered is a post that waits in the network's app for the person to
// finish it, as TikTok's drafts do.
const inboxDelivered = "inbox_delivered"

// postRef names a post in the cloud, with the revision this server saved. A
// post with a later one was changed by the person there.
type postRef struct {
	id       string
	revision int
}

func (p postRef) String() string { return p.id + ":" + strconv.Itoa(p.revision) }

func (p postRef) path() string { return "/publications/" + url.PathEscape(p.id) }

func parsePost(reference string) (postRef, error) {
	id, revision, _ := strings.Cut(reference, ":")
	number, err := strconv.Atoi(revision)
	if err != nil || id == "" {
		return postRef{}, fmt.Errorf("%q names no post of PostMovo's cloud", reference)
	}
	return postRef{id: id, revision: number}, nil
}

func (p postRef) pending() platform.PublishResult {
	return platform.PublishResult{
		SubmissionState: platform.PublishSubmissionPending, RetrySafety: platform.PublishRetryReconcileOnly,
		ProviderState: "processing", ProviderReference: p.String(), ReconcileAfter: 30 * time.Second,
	}
}

func (p postRef) rejected() platform.PublishResult {
	return platform.PublishResult{
		SubmissionState: platform.PublishSubmissionRejected, RetrySafety: platform.PublishRetryNever,
		ProviderState: "failed", ProviderReference: p.String(),
	}
}

func (c channels) Publish(ctx context.Context, token, accountID string, req *platform.PublishRequest) (platform.PublishResult, error) {
	return c.PublishWithMedia(ctx, token, accountID, req, nil)
}

func (c channels) PublishWithMedia(ctx context.Context, token, accountID string, req *platform.PublishRequest, media []platform.UploadMediaRequest) (platform.PublishResult, error) {
	return c.PublishThread(ctx, token, accountID, req, []platform.ThreadPost{{Request: req, Media: media}})
}

// PublishThread saves the posts as one draft in the cloud and publishes it
// there. The draft comes first because it can be saved twice without harm:
// from then on the post has a name to ask for when an answer gets lost.
func (c channels) PublishThread(ctx context.Context, token, _ string, req *platform.PublishRequest, posts []platform.ThreadPost) (platform.PublishResult, error) {
	channel, err := parseChannel(token)
	if err != nil {
		return platform.PublishResult{}, err
	}
	if req.ReplyToID != "" {
		return platform.PublishResult{}, &notPublished{deliveryfailure.Failure{
			Kind: deliveryfailure.KindValidation, Code: "postmovo:reply_unsupported",
			Message: "Replies to a published post are not available for channels connected with a PostMovo API key.",
		}}
	}
	post, err := c.saveDraft(ctx, channel, req, posts)
	if err != nil {
		return platform.PublishResult{}, c.cloud.explain(ctx, channel, err)
	}
	submitting := platform.PublishResult{ProviderState: "submitting", ProviderReference: post.String(), RetrySafety: platform.PublishRetryReconcileOnly}
	if err := req.BeginWrite(submitting); err != nil {
		return platform.PublishResult{}, err
	}
	if err := c.cloud.publishNow(ctx, post); err != nil {
		if !turnedAway(err) {
			return post.pending(), err
		}
		err = c.cloud.explain(ctx, channel, err)
		if !deliveryfailure.Classify(err).Retryable {
			c.cloud.discard(ctx, post)
		}
		return post.rejected(), err
	}
	if err := req.Checkpoint(post.pending()); err != nil {
		return post.pending(), err
	}
	return c.cloud.watch(ctx, post), nil
}

// ReconcilePublish looks up a post the cloud took earlier.
func (c channels) ReconcilePublish(ctx context.Context, _, _, reference string) (platform.PublishResult, error) {
	post, err := parsePost(reference)
	if err != nil {
		return platform.PublishResult{}, err
	}
	return c.cloud.follow(ctx, post)
}

func (c channels) saveDraft(ctx context.Context, channel channelRef, req *platform.PublishRequest, posts []platform.ThreadPost) (postRef, error) {
	first := posts[0].Request
	draft := publications.CreateCommand{WorkspaceID: channel.workspaceID, Title: first.Title, ContentProfile: req.Profile, SourceText: first.Content}
	rendition := publications.RenditionInput{SocialAccountID: channel.accountID, Profile: req.Profile, OutputProfile: req.OutputProfile}
	if req.OutputProfile != "" {
		locked := true
		rendition.FormatLocked = &locked
	}
	choices := make([]map[string]any, len(posts))
	for i, post := range posts {
		media, err := c.attachments(ctx, channel, post)
		if err != nil {
			return postRef{}, err
		}
		if choices[i], err = c.postSettings(ctx, channel, post.Request); err != nil {
			return postRef{}, err
		}
		draft.Segments = append(draft.Segments, publications.PublicationSegmentInput{
			ID: "post-" + strconv.Itoa(i+1), Body: post.Request.Content, Title: post.Request.Title, Description: post.Request.Description, Media: media,
		})
	}
	rendition.Settings = takeShared(choices)
	if hasSettings(choices) {
		for i, own := range choices {
			rendition.Segments = append(rendition.Segments, publications.RenditionSegmentInput{PublicationSegmentID: draft.Segments[i].ID, Settings: own})
		}
	}
	draft.Renditions = []publications.RenditionInput{rendition}

	encoded, err := json.Marshal(draft)
	if err != nil {
		return postRef{}, fmt.Errorf("writing a post for PostMovo's cloud: %w", err)
	}
	// Another try of the same post finds the draft of the first one, unless
	// something about the post has changed since.
	hash := sha256.Sum256(encoded)
	var saved struct {
		ID       string `json:"id"`
		Revision int    `json:"revision"`
	}
	_, err = c.cloud.client.do(ctx, request{
		method: http.MethodPost, path: "/publications", replay: req.IdempotencyKey + "-" + hex.EncodeToString(hash[:8]), input: json.RawMessage(encoded),
	}, &saved)
	if err == nil && saved.ID == "" {
		err = errAnswer
	}
	return postRef{id: saved.ID, revision: saved.Revision}, err
}

// takeShared moves the settings all posts agree on out of them: those belong
// to the thread as a whole.
func takeShared(posts []map[string]any) map[string]any {
	shared := map[string]any{}
	for key, value := range posts[0] {
		same := true
		for _, other := range posts[1:] {
			found, exists := other[key]
			same = same && exists && reflect.DeepEqual(found, value)
		}
		if same {
			shared[key] = value
		}
	}
	for key := range shared {
		for _, post := range posts {
			delete(post, key)
		}
	}
	return shared
}

func hasSettings(posts []map[string]any) bool {
	for _, settings := range posts {
		if len(settings) > 0 {
			return true
		}
	}
	return false
}

// publishNow sends a draft on its way. The cloud does this once however often
// it is asked.
func (c *Cloud) publishNow(ctx context.Context, post postRef) error {
	_, err := c.client.do(ctx, request{
		method: http.MethodPost, path: post.path() + "/publish-now", replay: post.id + "-publish", input: map[string]any{"expected_revision": post.revision},
	}, nil)
	return err
}

// discard deletes a draft the cloud refused to publish, so that such drafts
// don't pile up in the person's account.
func (c *Cloud) discard(ctx context.Context, post postRef) {
	path := post.path() + "?" + url.Values{"confirm": {"true"}, "expected_revision": {strconv.Itoa(post.revision)}}.Encode()
	if _, err := c.client.do(ctx, request{method: http.MethodDelete, path: path}, nil); err != nil {
		log.Printf("[PostMovo cloud] draft %s stays in the account: %v", post.id, err)
	}
}

// explain finds out whether the channel itself is why the cloud refused a
// post, because then only connecting it again helps.
func (c *Cloud) explain(ctx context.Context, channel channelRef, err error) error {
	var refused *refusal
	if !errors.As(err, &refused) || refused.passes() || refused.status == http.StatusUnauthorized || refused.status == http.StatusPaymentRequired {
		return err
	}
	if _, channelErr := c.describe(ctx, channel.accountID); needsReconnect(channelErr) {
		return channelErr
	}
	return err
}

// watch waits a moment for the usual quick success. Anything else is left to
// ReconcilePublish, which is where a refusal by the network counts as final.
func (c *Cloud) watch(ctx context.Context, post postRef) platform.PublishResult {
	for _, wait := range c.pauses {
		if pause(ctx, wait) != nil {
			break
		}
		result, err := c.follow(ctx, post)
		switch {
		case result.SubmissionState == platform.PublishSubmissionRejected:
			result = post.pending()
			result.ReconcileAfter = time.Second
			return result
		case err == nil && (result.SubmissionState == platform.PublishSubmissionAccepted || result.ProviderState == inboxDelivered):
			return result
		}
	}
	return post.pending()
}

// follow reads what became of a post.
func (c *Cloud) follow(ctx context.Context, post postRef) (platform.PublishResult, error) {
	var current publications.Publication
	_, err := c.client.do(ctx, request{method: http.MethodGet, path: post.path()}, &current)
	var refused *refusal
	if errors.As(err, &refused) && refused.status == http.StatusNotFound || err == nil && len(current.Renditions) == 0 {
		return post.rejected(), takenBack("This post was deleted in your PostMovo account.")
	}
	if err != nil {
		return post.pending(), asNetwork(err)
	}
	rendition := current.Renditions[0]
	switch {
	case rendition.Status == models.RenditionStatusPublished:
		result := platform.AcceptedPublishResult(rendition.ExternalID)
		result.ExternalURL, result.ProviderState, result.ProviderReference = rendition.ExternalURL, "published", post.String()
		return result, nil
	case rendition.Status == models.RenditionStatusFailed && !rendition.ErrorRetryable:
		return post.rejected(), failureOf(rendition)
	case current.Status != models.PublicationStatusDraft:
		return onItsWay(post, current), nil
	case current.Revision != post.revision:
		return post.rejected(), takenBack("This post was moved back to drafts in your PostMovo account.")
	}
	// The request to publish it never arrived.
	if err := c.publishNow(ctx, post); err != nil {
		if turnedAway(err) && !deliveryfailure.Classify(err).Retryable {
			return post.rejected(), err
		}
		return post.pending(), asNetwork(err)
	}
	return post.pending(), nil
}

func onItsWay(post postRef, current publications.Publication) platform.PublishResult {
	result := post.pending()
	delivery := current.Renditions[0].Delivery
	if delivery == nil || delivery.State != providerwrite.DeliveryAwaitingUser {
		return result
	}
	// The person may take days, and every look counts as an API request.
	result.ProviderState = inboxDelivered
	created, err := time.Parse(time.RFC3339, current.CreatedAt)
	switch age := time.Since(created); {
	case err != nil || age < time.Hour:
		result.ReconcileAfter = 15 * time.Minute
	case age < 24*time.Hour:
		result.ReconcileAfter = time.Hour
	default:
		result.ReconcileAfter = 6 * time.Hour
	}
	return result
}

func takenBack(what string) error {
	return &notPublished{deliveryfailure.Failure{
		Kind: deliveryfailure.KindUnknown, Code: "postmovo:taken_back", Action: deliveryfailure.ActionRetry,
		Message: what + " Look on the network before you publish it again.",
	}}
}

// failureOf passes on why the cloud could not publish a post.
func failureOf(rendition publications.RenditionResponse) error {
	failure := deliveryfailure.Failure{
		Kind: rendition.ErrorKind, Code: rendition.ErrorCode, HTTPStatus: rendition.ErrorHTTPStatus,
		Message: rendition.ErrorMessage, Action: rendition.ErrorAction,
	}
	if failure.Kind == "" {
		failure.Kind = deliveryfailure.KindUnknown
	}
	if failure.Message == "" {
		failure.Message = "The post did not go out. Open it in your PostMovo account to see why."
	}
	if failure.Action == deliveryfailure.ActionBilling {
		failure.Action = deliveryfailure.ActionRetry // This server has no billing page.
	}
	for _, segment := range rendition.Segments {
		if segment.Status == models.RenditionStatusPublished {
			failure.Action = deliveryfailure.ActionProvider
			failure.Message += " Part of the thread is already out, so finish it in your PostMovo account."
			break
		}
	}
	return &notPublished{failure}
}
