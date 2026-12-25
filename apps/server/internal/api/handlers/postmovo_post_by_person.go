package handlers

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/api/middleware"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/lifecycle"
	"github.com/openpost/backend/internal/services/notifications"
	"github.com/openpost/backend/internal/services/publisher"
	"github.com/openpost/backend/internal/services/workspaceaccess"
)

// PostMovo: the phone app hands a due post to the network's own app and asks
// afterwards whether it is out. The person's answer is the only proof there is.

type postedByPersonInput struct {
	ID        string `path:"id"`
	AccountID string `path:"account_id"`
	Body      struct {
		URL string `json:"url,omitempty" maxLength:"2000" doc:"Address of the post on its network, if the person has it"`
	}
}

type remindLaterInput struct {
	ID        string `path:"id"`
	AccountID string `path:"account_id"`
	Body      struct {
		Minutes int `json:"minutes" minimum:"5" maximum:"1440"`
	}
}

type postedByPersonOutput struct {
	Body PublicationResponse
}

// RegisterPostByPersonRoutes adds the phone app's answers to a reminder.
func (h *PublicationHandler) RegisterPostByPersonRoutes(api huma.API) {
	auth := huma.Middlewares{middleware.AuthMiddleware(api, h.auth)}
	huma.Register(api, huma.Operation{
		OperationID: "confirm-post-by-person", Method: http.MethodPost,
		Path:    publicationsPath + "/{id}/channels/{account_id}/posted",
		Summary: "Say that a post you posted yourself is out", Hidden: true,
		Tags: []string{tagPublications}, Middlewares: auth, Errors: []int{400, 403, 404, 409},
	}, func(ctx context.Context, input *postedByPersonInput) (*postedByPersonOutput, error) {
		link := strings.TrimSpace(input.Body.URL)
		if parsed, err := url.Parse(link); link != "" && (err != nil || (parsed.Scheme != "https" && parsed.Scheme != "http") || parsed.Host == "") {
			return nil, huma.Error400BadRequest("The link must be a web address.")
		}
		return h.answerReminder(ctx, input.ID, input.AccountID, func(ctx context.Context, tx bun.Tx, post *models.Publication, renditions []models.Rendition) error {
			return h.markPostedByPersonTx(ctx, tx, post, renditions, link)
		})
	})
	huma.Register(api, huma.Operation{
		OperationID: "remind-post-later", Method: http.MethodPost,
		Path:    publicationsPath + "/{id}/channels/{account_id}/remind-later",
		Summary: "Remind me again of a post I post myself", Hidden: true,
		Tags: []string{tagPublications}, Middlewares: auth, Errors: []int{403, 404, 409},
	}, func(ctx context.Context, input *remindLaterInput) (*postedByPersonOutput, error) {
		at := time.Now().UTC().Add(time.Duration(input.Body.Minutes) * time.Minute).Truncate(time.Second)
		return h.answerReminder(ctx, input.ID, input.AccountID, func(ctx context.Context, tx bun.Tx, _ *models.Publication, renditions []models.Rendition) error {
			for _, rendition := range renditions {
				if _, err := tx.NewUpdate().Model((*models.Rendition)(nil)).Set("remind_at = ?", at).
					Where("id = ?", rendition.ID).Exec(ctx); err != nil {
					return err
				}
				if err := notifications.ScheduleReminder(ctx, tx, rendition.ID, at); err != nil {
					return err
				}
			}
			return nil
		})
	})
}

// answerReminder runs a change on the channel's destinations that the person
// posts themselves.
func (h *PublicationHandler) answerReminder(
	ctx context.Context,
	publicationID, accountID string,
	change func(context.Context, bun.Tx, *models.Publication, []models.Rendition) error,
) (*postedByPersonOutput, error) {
	return h.answerWaiting(ctx, publicationID, accountID, func(query *bun.SelectQuery) *bun.SelectQuery {
		return query.Where("delivery_mode = ?", models.DeliveryReminder)
	}, "This post is not waiting for you to post it.", change)
}

// answerWaiting runs a change on the channel's destinations that still wait
// for the person, with the post locked against a publishing job.
func (h *PublicationHandler) answerWaiting(
	ctx context.Context,
	publicationID, accountID string,
	waiting func(*bun.SelectQuery) *bun.SelectQuery,
	nothingWaits string,
	change func(context.Context, bun.Tx, *models.Publication, []models.Rendition) error,
) (*postedByPersonOutput, error) {
	userID := middleware.GetUserID(ctx)
	post, err := h.loadPublication(ctx, publicationID, userID)
	if err != nil {
		return nil, publicationMutationHTTPError(err, "failed to load the post")
	}
	if err := requireWorkspaceLevel(ctx, h.db, post.WorkspaceID, userID, workspaceaccess.LevelEdit); err != nil {
		return nil, err
	}
	err = h.db.RunInTx(ctx, &sql.TxOptions{}, func(ctx context.Context, tx bun.Tx) error {
		if err := lockOrganizationForPublicationMutationTx(ctx, tx, post.ID); err != nil {
			return err
		}
		if err := lockPublicationMutationTx(ctx, tx, post.ID); err != nil {
			return err
		}
		if err := h.lockActivePrimaryPublicationJobsTx(ctx, tx, post.ID); err != nil {
			return err
		}
		var renditions []models.Rendition
		if err := waiting(tx.NewSelect().Model(&renditions).
			Where("publication_id = ? AND social_account_id = ?", post.ID, accountID).
			Where("status = ?", models.RenditionStatusScheduled)).
			Order("position ASC", "id ASC").Scan(ctx); err != nil {
			return err
		}
		if len(renditions) == 0 {
			return huma.Error409Conflict(nothingWaits)
		}
		return change(ctx, tx, post, renditions)
	})
	if err != nil {
		return nil, publicationMutationHTTPError(err, "failed to update the post")
	}
	response, err := h.publicationApplication().Get(ctx, userID, post.ID)
	if err != nil {
		return nil, publicationMutationHTTPError(err, "failed to load the post")
	}
	return &postedByPersonOutput{Body: response}, nil
}

func (h *PublicationHandler) markPostedByPersonTx(ctx context.Context, tx bun.Tx, post *models.Publication, posted []models.Rendition, link string) error {
	now := time.Now().UTC()
	for _, rendition := range posted {
		if _, err := tx.NewUpdate().Model((*models.Rendition)(nil)).
			Set("status = ?", models.RenditionStatusPublished).
			Set("published_at = ?", now).Set("external_url = ?", link).
			Set("error_message = ''").
			Set("remind_at = NULL").Set("updated_at = ?", now).
			Where("id = ?", rendition.ID).Exec(ctx); err != nil {
			return err
		}
		if _, err := tx.NewUpdate().Model((*models.RenditionSegment)(nil)).
			Set("status = ?", models.RenditionStatusPublished).Set("updated_at = ?", now).
			Where("rendition_id = ?", rendition.ID).Exec(ctx); err != nil {
			return err
		}
		if _, err := lifecycle.NewService(tx).Record(ctx, lifecycle.EventInput{
			WorkspaceID: post.WorkspaceID, PublicationID: post.ID, RenditionID: rendition.ID,
			Type: lifecycle.EventPublished, Status: lifecycle.StatusSucceeded, Message: "Posted by the person",
			Metadata:       map[string]any{"platform": rendition.Platform, "delivery_mode": models.DeliveryReminder},
			IdempotencyKey: "posted-by-person:" + rendition.ID, CreatedAt: now,
		}); err != nil {
			return err
		}
	}
	if err := h.dropFinishedPublicationJobsTx(ctx, tx, post.ID); err != nil {
		return err
	}
	var renditions []models.Rendition
	if err := tx.NewSelect().Model(&renditions).Where("publication_id = ?", post.ID).Scan(ctx); err != nil {
		return err
	}
	update := tx.NewUpdate().Model((*models.Publication)(nil)).Set("updated_at = ?", now).Where("id = ?", post.ID)
	// A job that is sending another destination settles the post's state itself.
	err := h.rejectProcessingPrimaryPublicationJobTx(ctx, tx, post.ID)
	if err != nil && !errors.Is(err, errPublicationAlreadyProcessing) {
		return err
	}
	if err == nil {
		status := publisher.StatusFor(renditions)
		update = update.Set("status = ?", status)
		if status == models.PublicationStatusPublished {
			update = update.Set("actual_run_at = ?", now)
		}
	}
	_, err = update.Exec(ctx)
	return err
}

// dropFinishedPublicationJobsTx removes waiting jobs whose destinations are
// all out, such as the reminder of a post the person posted early.
func (h *PublicationHandler) dropFinishedPublicationJobsTx(ctx context.Context, tx bun.Tx, publicationID string) error {
	var jobs []models.Job
	if err := tx.NewSelect().Model(&jobs).
		Where(primaryPublishPublicationJobWhere(), jobTypePublishPublication, publicationID).
		Where("status = ?", jobStatusPending).Scan(ctx); err != nil || len(jobs) == 0 {
		return err
	}
	targets, err := h.pendingPrimaryJobTargetsTx(ctx, tx, publicationID, jobs)
	if err != nil {
		return err
	}
	var open []string
	if err := tx.NewSelect().Model((*models.Rendition)(nil)).Column("id").
		Where("publication_id = ? AND status <> ?", publicationID, models.RenditionStatusPublished).
		Scan(ctx, &open); err != nil {
		return err
	}
	waiting := make(map[string]bool, len(open))
	for _, id := range open {
		waiting[id] = true
	}
	for _, job := range jobs {
		done := true
		for _, id := range targets[job.ID] {
			done = done && !waiting[id]
		}
		if !done {
			continue
		}
		if _, err := tx.NewDelete().Model((*models.Job)(nil)).
			Where("id = ? AND status = ?", job.ID, jobStatusPending).Exec(ctx); err != nil {
			return err
		}
	}
	return nil
}
