package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"

	"github.com/danielgtaylor/huma/v2"
	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/publicationauth"
	"github.com/openpost/backend/internal/youtubepolicy"
)

// PostMovo: what a program (an API key, an AI app, the CLI, a connected app)
// gets to see of YouTube. Package youtubepolicy explains the rule.

// visibleAccount is the channel as the request may see it. A program learns
// that a YouTube channel is connected and the name its owner gave it in
// PostMovo, not what YouTube says about it.
func visibleAccount(ctx context.Context, account models.SocialAccount) models.SocialAccount {
	if !youtubepolicy.Hides(ctx, account.Platform) {
		return account
	}
	account.Slug = youTubeSlug(account.ID)
	account.AccountID, account.AccountUsername = "", youtubepolicy.Label
	account.AccountAvatarURL, account.CapabilityState = "", ""
	return account
}

// youTubeSlug names the channel by PostMovo's own ID: the stored slug is made
// from the channel's name.
func youTubeSlug(accountID string) string {
	if len(accountID) > 8 {
		accountID = accountID[:8]
	}
	return youtubepolicy.Platform + "-" + accountID
}

// hideYouTubeResults takes out what YouTube answered about a published or
// failed video. The post, its times and its state are PostMovo's own.
func hideYouTubeResults(ctx context.Context, responses []PublicationResponse) []PublicationResponse {
	if !youtubepolicy.Outside(ctx) {
		return responses
	}
	for i := range responses {
		for j := range responses[i].Renditions {
			rendition := &responses[i].Renditions[j]
			if !youtubepolicy.IsYouTube(rendition.Platform) {
				continue
			}
			rendition.ExternalID, rendition.ExternalURL = "", ""
			rendition.ErrorMessage = youtubepolicy.Failure(rendition.ErrorMessage)
			rendition.ErrorCode, rendition.ErrorHTTPStatus = "", 0
			rendition.NetworkDeletion = nil
			hideYouTubeDelivery(rendition.Delivery)
			for k := range rendition.Segments {
				segment := &rendition.Segments[k]
				segment.ExternalID, segment.ExternalURL = "", ""
				segment.ErrorMessage = youtubepolicy.Failure(segment.ErrorMessage)
				segment.ErrorCode, segment.ErrorHTTPStatus = "", 0
			}
		}
	}
	return responses
}

func hideYouTubeDelivery(delivery *ProviderDeliveryResponse) {
	if delivery == nil {
		return
	}
	delivery.ExternalID, delivery.ExternalURL = "", ""
	delivery.ErrorCode, delivery.ErrorHTTPStatus, delivery.MediaFailure = "", 0, nil
}

// hideYouTubeEvent does the same for one entry of a post's history.
func hideYouTubeEvent(ctx context.Context, event PublicationLifecycleEventResponse) PublicationLifecycleEventResponse {
	destination := ""
	if event.Destination != nil {
		destination = event.Destination.Platform
	}
	if !youtubepolicy.Hides(ctx, event.Platform) && !youtubepolicy.Hides(ctx, destination) {
		return event
	}
	hideYouTubeDelivery(event.Delivery)
	if event.Error != nil {
		event.Error = &PublicationLifecycleError{Kind: event.Error.Kind, Retryable: event.Error.Retryable, Action: event.Error.Action}
	}
	return event
}

// refuseYouTubeData answers a program that asks for one YouTube item.
func refuseYouTubeData(ctx context.Context, platform string) error {
	if youtubepolicy.Hides(ctx, platform) {
		return huma.Error403Forbidden(youtubepolicy.ErrDataUnavailable.Error())
	}
	return nil
}

// requirePersonToSend answers a program that asks to send a post to YouTube
// before anything else is checked: whatever is missing, the person has to
// approve it. The receipt in publicationauth decides again.
func (h *PublicationHandler) requirePersonToSend(ctx context.Context, publicationID string) error {
	if !youtubepolicy.Outside(ctx) {
		return nil
	}
	var renditions []models.Rendition
	if err := h.db.NewSelect().Model(&renditions).Column("platform", "status", "delivery_mode").
		Where("publication_id = ?", publicationID).Scan(ctx); err != nil {
		return fmt.Errorf("load destinations: %w", err)
	}
	if publicationauth.YouTubeNeedsPerson(renditions) {
		return youtubepolicy.ErrPersonRequired
	}
	return nil
}

// requirePersonToDeleteFromYouTube keeps deleting a published video with the
// signed-in person.
func (h *PublicationHandler) requirePersonToDeleteFromYouTube(ctx context.Context, publicationID, accountID string) error {
	if !youtubepolicy.Outside(ctx) {
		return nil
	}
	onYouTube, err := h.db.NewSelect().Model((*models.Rendition)(nil)).
		Where("publication_id = ? AND social_account_id = ? AND platform = ?", publicationID, accountID, youtubepolicy.Platform).
		Exists(ctx)
	if err != nil {
		return huma.Error500InternalServerError("failed to load the published post")
	}
	if onYouTube {
		return huma.Error403Forbidden(youtubepolicy.ErrPersonRequired.Error())
	}
	return nil
}

// requirePersonToConnect keeps connecting a YouTube channel in PostMovo itself.
func requirePersonToConnect(ctx context.Context, platform string) error {
	if youtubepolicy.Hides(ctx, platform) {
		return huma.Error403Forbidden(youtubepolicy.ErrPersonConnects.Error())
	}
	return nil
}

// hideYouTubeErrors takes out why a job about YouTube failed: the text can be
// YouTube's own answer.
func (h *JobHandler) hideYouTubeErrors(ctx context.Context, jobs []JobResponse) ([]JobResponse, error) {
	if !youtubepolicy.Outside(ctx) {
		return jobs, nil
	}
	failed := []string{}
	for _, job := range jobs {
		if job.LastError != "" {
			failed = append(failed, job.ID)
		}
	}
	if len(failed) == 0 {
		return jobs, nil
	}
	var aboutYouTube []string
	if err := h.db.NewSelect().TableExpr("jobs AS job").ColumnExpr("job.id").
		Where("job.id IN (?)", bun.List(failed)).
		Where(`(EXISTS (SELECT 1 FROM social_accounts AS a WHERE a.platform = ? AND a.id = job.payload ->> 'account_id')
			OR EXISTS (SELECT 1 FROM engagement_items AS e WHERE e.platform = ? AND e.id = job.payload ->> 'item_id')
			OR EXISTS (SELECT 1 FROM renditions AS r WHERE r.platform = ? AND (
				r.id IN (job.payload ->> 'id', job.payload ->> 'rendition_id')
				OR r.publication_id = COALESCE(NULLIF(TRIM(job.scope_id), ''), job.payload ->> 'publication_id'))))`,
			youtubepolicy.Platform, youtubepolicy.Platform, youtubepolicy.Platform).
		Scan(ctx, &aboutYouTube); err != nil {
		return nil, err
	}
	for i := range jobs {
		if slices.Contains(aboutYouTube, jobs[i].ID) {
			jobs[i].LastError = ""
		}
	}
	return jobs, nil
}

// hideYouTubeNames takes commenters and channel names out of notifications
// about YouTube.
func hideYouTubeNames(ctx context.Context, items []models.UserNotification) {
	if !youtubepolicy.Outside(ctx) {
		return
	}
	for i := range items {
		var facts map[string]any
		if json.Unmarshal([]byte(items[i].PayloadJSON), &facts) != nil {
			continue
		}
		if provider, _ := facts["provider"].(string); !youtubepolicy.IsYouTube(provider) {
			continue
		}
		delete(facts, "author_name")
		delete(facts, "account_label")
		if encoded, err := json.Marshal(facts); err == nil {
			items[i].PayloadJSON = string(encoded)
		}
	}
}
