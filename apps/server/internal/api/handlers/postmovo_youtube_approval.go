package handlers

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/api/middleware"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/lifecycle"
	"github.com/openpost/backend/internal/services/providerreadiness"
	"github.com/openpost/backend/internal/services/publicationauth"
	"github.com/openpost/backend/internal/youtubepolicy"
)

// PostMovo: a YouTube video that an AI app, the API or an automation planned
// waits for a person here. Package youtubepolicy explains the rule.

type ApproveYouTubeVideoInput struct {
	ID        string `path:"id" doc:"Post ID"`
	AccountID string `path:"account_id" doc:"YouTube channel the video goes to"`
	Body      struct {
		ExpectedRevision int `json:"expected_revision" minimum:"1" doc:"Revision of the post the person looked at"`
	}
}

// RegisterYouTubeApprovalRoutes adds approving a planned YouTube video.
func (h *PublicationHandler) RegisterYouTubeApprovalRoutes(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "approve-youtube-video", Method: http.MethodPost,
		Path:        publicationsPath + "/{id}/channels/{account_id}/approve",
		Summary:     "Approve a planned YouTube video",
		Description: "Lets a video that an AI app, the API or an automation planned go out on YouTube at its time, or right away if that has passed. Only a signed-in person can approve; an API key or an app gets 403.",
		Tags:        []string{tagPublications},
		Middlewares: huma.Middlewares{middleware.AuthMiddleware(api, h.auth)},
		Errors:      []int{400, 403, 404, 409},
	}, h.approveYouTubeVideo)
}

func (h *PublicationHandler) approveYouTubeVideo(ctx context.Context, input *ApproveYouTubeVideoInput) (*postedByPersonOutput, error) {
	if youtubepolicy.Outside(ctx) {
		return nil, huma.Error403Forbidden(youtubepolicy.ErrPersonApproves.Error())
	}
	waiting := func(query *bun.SelectQuery) *bun.SelectQuery {
		return query.Where("platform = ? AND delivery_mode <> ?", youtubepolicy.Platform, models.DeliveryReminder)
	}
	return h.answerWaiting(ctx, input.ID, input.AccountID, waiting, "This video is not waiting to go out. Schedule it first.",
		func(ctx context.Context, tx bun.Tx, post *models.Publication, renditions []models.Rendition) error {
			var current models.Publication
			if err := tx.NewSelect().Model(&current).Where("id = ?", post.ID).Scan(ctx); err != nil {
				return err
			}
			// The approval covers what the person looked at.
			if current.Revision != input.Body.ExpectedRevision {
				return h.publicationRevisionConflict(ctx, tx, &current, input.Body.ExpectedRevision)
			}
			if err := h.rejectProcessingPrimaryPublicationJobTx(ctx, tx, post.ID); err != nil {
				return err
			}
			if err := publicationauth.ApproveUpload(ctx, tx, post.ID, input.AccountID, middleware.GetUserID(ctx)); err != nil {
				return err
			}
			for _, rendition := range renditions {
				if err := h.sendOverdueVideoTx(ctx, tx, &current, rendition); err != nil {
					return err
				}
			}
			return nil
		})
}

// sendOverdueVideoTx sends an approved video whose time passed while it
// waited: its job is gone, so it gets a new one for now. In a paused queue it
// goes on waiting, unless it was meant to go out at once.
func (h *PublicationHandler) sendOverdueVideoTx(ctx context.Context, tx bun.Tx, post *models.Publication, rendition models.Rendition) error {
	var jobs []models.Job
	if err := tx.NewSelect().Model(&jobs).
		Where(primaryPublishPublicationJobWhere(), jobTypePublishPublication, post.ID).
		Where("status = ?", jobStatusPending).Scan(ctx); err != nil {
		return err
	}
	targets, err := h.pendingPrimaryJobTargetsTx(ctx, tx, post.ID, jobs)
	if err != nil {
		return err
	}
	for _, covered := range targets {
		if slices.Contains(covered, rendition.ID) {
			return nil
		}
	}
	var planned models.PublicationAuthorization
	if err := tx.NewSelect().Model(&planned).
		Where("publication_id = ? AND rendition_id = ? AND action = ?", post.ID, rendition.ID, publicationauth.ActionPublish).
		Order("confirmed_at DESC", "created_at DESC").Limit(1).Scan(ctx); err != nil {
		return err
	}
	if planned.PolicyMode == publicationauth.PolicyScheduled {
		paused, err := tx.NewSelect().Model((*models.ChannelQueuePause)(nil)).
			Where("social_account_id = ?", rendition.SocialAccountID).Exists(ctx)
		if err != nil || paused {
			return err
		}
	}
	now, batchID := time.Now().UTC(), uuid.NewString()
	intent := providerreadiness.ExecutionIntentProduction
	jobID, err := insertPublicationJobTx(ctx, tx, post.ID, rendition.ID, batchID, now, intent)
	if err != nil {
		return err
	}
	if _, _, err := publicationauth.CreateBatch(ctx, tx, publicationauth.BatchInput{
		BatchID: batchID, PublicationID: post.ID, Actor: publicationAuthorizationActor(ctx, post.CreatedByID),
		Action: publicationauth.ActionPublish, PolicyMode: planned.PolicyMode,
		ExecutionIntent: string(intent), ConfirmedAt: now,
		Targets: []publicationauth.JobTarget{{JobID: jobID, RenditionID: rendition.ID, RunAt: now}},
	}); err != nil {
		return err
	}
	_, err = lifecycle.NewService(tx).Record(ctx, lifecycle.EventInput{
		WorkspaceID: post.WorkspaceID, PublicationID: post.ID, RenditionID: rendition.ID,
		Type: lifecycle.EventPublishQueued, Status: lifecycle.StatusStarted,
		Message: "Approved video queued", Metadata: map[string]any{"job_id": jobID},
		IdempotencyKey: lifecycle.EventPublishQueued + ":" + jobID, CreatedAt: now,
	})
	return err
}

// attachAwaitingApproval marks the YouTube videos that wait for a person.
func attachAwaitingApproval(ctx context.Context, db bun.IDB, responses []PublicationResponse) error {
	postIDs, renditionIDs := []string{}, []string{}
	for _, response := range responses {
		for _, rendition := range response.Renditions {
			if waitsForItsTime(rendition.Platform, rendition.Status, rendition.DeliveryMode) {
				postIDs, renditionIDs = append(postIDs, response.ID), append(renditionIDs, rendition.ID)
			}
		}
	}
	waiting, err := publicationauth.AwaitingApproval(ctx, db, postIDs, renditionIDs)
	if err != nil {
		return err
	}
	for i := range responses {
		for j := range responses[i].Renditions {
			rendition := &responses[i].Renditions[j]
			rendition.AwaitingApproval = slices.Contains(waiting, rendition.ID)
		}
	}
	return nil
}

// markAwaitingApproval does the same for the answer to planning or sending.
func markAwaitingApproval(ctx context.Context, db bun.IDB, publicationID string, renditions []models.Rendition, outcomes []RenditionActionOutcome) error {
	ids := []string{}
	for _, rendition := range renditions {
		if waitsForItsTime(rendition.Platform, rendition.Status, rendition.DeliveryMode) {
			ids = append(ids, rendition.ID)
		}
	}
	waiting, err := publicationauth.AwaitingApproval(ctx, db, []string{publicationID}, ids)
	if err != nil {
		return err
	}
	for i := range outcomes {
		outcomes[i].AwaitingApproval = slices.Contains(waiting, outcomes[i].ID)
	}
	return nil
}

func waitsForItsTime(platform, status, deliveryMode string) bool {
	return youtubepolicy.IsYouTube(platform) && status == models.RenditionStatusScheduled && deliveryMode != models.DeliveryReminder
}

// askToApproveVideos tells the author which of the just planned videos wait
// for them. One sent at once is asked for by the worker, which holds it.
func (h *PublicationHandler) askToApproveVideos(ctx context.Context, tx bun.Tx, post *models.Publication, batch publicationauth.BatchInput, receipts []models.PublicationAuthorization) error {
	if h.notifications == nil || batch.Actor.ByPerson() || batch.PolicyMode == publicationauth.PolicyImmediate {
		return nil
	}
	waiting, err := publicationauth.WaitingUploads(ctx, tx, receipts)
	if err != nil {
		return err
	}
	for _, receipt := range waiting {
		if err := h.notifications.AskToApproveVideo(ctx, tx, post, receipt, false); err != nil {
			return err
		}
	}
	return nil
}

// youTubeRefusal answers a program that asked for something a person does
// themselves on YouTube. It is nil for every other error.
func youTubeRefusal(err error) error {
	answer, refused := youtubepolicy.Refusal(err)
	switch {
	case !refused:
		return nil
	case errors.Is(err, youtubepolicy.ErrNoStoredComment):
		return huma.Error409Conflict(answer)
	default:
		return huma.Error403Forbidden(answer)
	}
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
		return huma.Error403Forbidden(youtubepolicy.ErrPersonDeletes.Error())
	}
	return nil
}
