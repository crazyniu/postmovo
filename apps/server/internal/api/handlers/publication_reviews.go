package handlers

import (
	"cmp"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
	"github.com/openpost/backend/internal/api/middleware"
	"github.com/openpost/backend/internal/config"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/notifications"
	"github.com/openpost/backend/internal/services/publicationauth"
	"github.com/openpost/backend/internal/services/publicationtracking"
	"github.com/openpost/backend/internal/services/workspaceaccess"
	"github.com/openpost/backend/internal/usernames"
	"github.com/openpost/backend/internal/youtubepolicy"
	"github.com/uptrace/bun"
)

type PublicationReviewInput struct {
	PathID string `path:"id"`
	Body   struct {
		ExpectedRevision int    `json:"expected_revision" minimum:"1"`
		ReviewerID       string `json:"reviewer_id" minLength:"1"`
		Note             string `json:"note" maxLength:"4000"`
	}
}
type PublicationReviewDecisionInput struct {
	PathID   string `path:"id"`
	ReviewID string `path:"review_id"`
	Body     struct {
		ExpectedEpoch int    `json:"expected_epoch" minimum:"1"`
		Decision      string `json:"decision" enum:"approved,changes_requested"`
		Feedback      string `json:"feedback" maxLength:"4000"`
	}
}
type PublicationReviewResponse struct {
	models.PublicationReview
	RequestedByName string              `json:"requested_by_name" doc:"Display name of the team member who sent this version, or their username. Empty when they have set neither."`
	Snapshot        PublicationResponse `json:"snapshot"`
	Current         bool                `json:"current"`
	ScheduledAt     string              `json:"scheduled_at,omitempty" doc:"After an approval: when the post goes out on its first channel (ISO 8601)"`
	Problem         string              `json:"problem,omitempty" doc:"After an approval: why the approved post could not be scheduled. It stays a draft with a valid approval."`
}
type PublicationReviewOutput struct{ Body PublicationReviewResponse }
type PublicationReviewsOutput struct{ Body []PublicationReviewResponse }

func reviewResponse(review models.PublicationReview, post *models.Publication) (PublicationReviewResponse, error) {
	response := PublicationReviewResponse{PublicationReview: review, Current: post.ReviewID == review.ID && post.ReviewEpoch == review.Epoch}
	err := json.Unmarshal([]byte(review.SnapshotJSON), &response.Snapshot)
	return response, err
}

func (h *PublicationHandler) registerPublicationReviews(api huma.API) {
	huma.Register(api, huma.Operation{OperationID: "request-publication-review", Method: http.MethodPost, Path: "/publications/{id}/reviews", Summary: "Send this version for approval", Tags: []string{tagPublications}, MaxBodyBytes: 16384, Middlewares: huma.Middlewares{middleware.AuthMiddleware(api, h.auth)}, Errors: []int{403, 404, 409}}, h.requestPublicationReview)
	huma.Register(api, huma.Operation{OperationID: "decide-publication-review", Method: http.MethodPut, Path: "/publications/{id}/reviews/{review_id}", Summary: "Approve a submitted version or request changes", Description: approvalSendsDescription, Tags: []string{tagPublications}, MaxBodyBytes: 16384, Middlewares: huma.Middlewares{middleware.AuthMiddleware(api, h.auth)}, Errors: []int{403, 404, 409}}, h.decidePublicationReview)
	huma.Register(api, huma.Operation{OperationID: "list-publication-reviews", Method: http.MethodGet, Path: "/publications/{id}/reviews", Summary: "Read the last 50 review requests and submitted versions", Tags: []string{tagPublications}, Middlewares: huma.Middlewares{middleware.AuthMiddleware(api, h.auth)}}, h.listPublicationReviews)
	h.registerPublicationReviewBatches(api)
}

func (h *PublicationHandler) requestPublicationReview(ctx context.Context, input *PublicationReviewInput) (*PublicationReviewOutput, error) {
	if !config.ClientReviewsEnabled() {
		return nil, errClientReviewsDisabled()
	}
	userID := middleware.GetUserID(ctx)
	var response PublicationReviewResponse
	err := h.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		var err error
		response, _, err = h.requestPublicationReviewTx(ctx, tx, userID, "", input, true)
		if err != nil {
			return err
		}
		return nameReviewSenders(ctx, tx, &response)
	})
	if err != nil {
		return nil, publicationMutationHTTPError(err, "request post review")
	}
	return &PublicationReviewOutput{Body: response}, nil
}

func errClientReviewsDisabled() error {
	return huma.Error503ServiceUnavailable("client review admission is not enabled on this deployment")
}

// requestPublicationReviewTx sends one post for review inside the caller's
// transaction. A non-empty workspaceID confines it to that workspace. It
// reports whether a new review was created; false means an exact replay.
func (h *PublicationHandler) requestPublicationReviewTx(ctx context.Context, tx bun.Tx, userID, workspaceID string, input *PublicationReviewInput, notify bool) (PublicationReviewResponse, bool, error) {
	post, err := h.loadAuthorizedPublicationForMutationTx(ctx, tx, input.PathID, func(postWorkspaceID string) error {
		if workspaceID != "" && postWorkspaceID != workspaceID {
			return errPublicationNotFound
		}
		decision, err := workspaceDecision(ctx, tx, postWorkspaceID, userID, workspaceaccess.LevelEdit)
		if err != nil {
			return err
		}
		if !decision.Allowed {
			return huma.Error403Forbidden("workspace edit access required")
		}
		return nil
	})
	if err != nil {
		return PublicationReviewResponse{}, false, err
	}
	prior, err := replayPublicationReviewTx(ctx, tx, post, userID, input)
	if err != nil {
		return PublicationReviewResponse{}, false, err
	}
	if prior != nil {
		return *prior, false, nil
	}
	review, err := h.preparePublicationReviewTx(ctx, tx, post, userID, input)
	if err != nil {
		return PublicationReviewResponse{}, false, err
	}
	if _, err := tx.NewInsert().Model(&review).Exec(ctx); err != nil {
		return PublicationReviewResponse{}, false, err
	}
	post.ReviewID = review.ID
	post.ReviewEpoch = review.Epoch
	post.ReviewState = "pending"
	post.Revision++
	post.UpdatedAt = review.CreatedAt
	if _, err := tx.NewUpdate().Model(post).WherePK().Exec(ctx); err != nil {
		return PublicationReviewResponse{}, false, err
	}
	if notify {
		if err := h.notifyPublicationReview(ctx, tx, review, false); err != nil {
			return PublicationReviewResponse{}, false, err
		}
	}
	response, err := reviewResponse(review, post)
	return response, true, err
}

// Review decision failures. Each maps to one HTTP status for the single
// decision and to one per-item outcome for approve-all.
var (
	errReviewAccessDenied = errors.New("you need the Approver or Admin role in this workspace")
	errReviewNotAssigned  = errors.New("only the person this post was sent to can approve it")
	errReviewSuperseded   = errors.New("this post changed; ask the author to send a new review")
	errReviewDecided      = errors.New("this post already has a review decision; refresh to see it")
	errReviewNotPending   = errors.New("this post changed after it was reviewed; send it for review again")
)

func reviewDecisionHTTPError(err error) error {
	switch {
	case errors.Is(err, errReviewAccessDenied), errors.Is(err, errReviewNotAssigned):
		return huma.Error403Forbidden(err.Error())
	case errors.Is(err, errReviewSuperseded), errors.Is(err, errReviewDecided), errors.Is(err, errReviewNotPending):
		return huma.Error409Conflict(err.Error())
	default:
		return publicationMutationHTTPError(err, "decide post review")
	}
}

type publicationReviewDecision struct {
	PublicationID, ReviewID, WorkspaceID string
	ExpectedEpoch                        int
	Decision, Feedback                   string
}

func (h *PublicationHandler) decidePublicationReview(ctx context.Context, input *PublicationReviewDecisionInput) (*PublicationReviewOutput, error) {
	userID := middleware.GetUserID(ctx)
	var response PublicationReviewResponse
	err := h.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		var err error
		response, _, err = h.decidePublicationReviewTx(ctx, tx, userID, publicationReviewDecision{PublicationID: input.PathID, ReviewID: input.ReviewID, ExpectedEpoch: input.Body.ExpectedEpoch, Decision: input.Body.Decision, Feedback: input.Body.Feedback}, true)
		if err != nil {
			return err
		}
		return nameReviewSenders(ctx, tx, &response)
	})
	if err != nil {
		return nil, reviewDecisionHTTPError(err)
	}
	return &PublicationReviewOutput{Body: response}, nil
}

// decidePublicationReviewTx records the assigned reviewer's decision inside the
// caller's transaction. It reports whether it wrote; false means the same
// decision was already recorded and is returned as a replay.
func (h *PublicationHandler) decidePublicationReviewTx(ctx context.Context, tx bun.Tx, userID string, input publicationReviewDecision, notify bool) (PublicationReviewResponse, bool, error) {
	post, review, err := h.loadAssignedPublicationReviewTx(ctx, tx, userID, input)
	if err != nil {
		return PublicationReviewResponse{}, false, err
	}
	feedback := strings.TrimSpace(input.Feedback)
	if review.Decision != "" {
		response, err := replayReviewDecision(review, post, input.Decision, feedback)
		return response, false, err
	}
	if post.ReviewState != "pending" {
		return PublicationReviewResponse{}, false, errReviewNotPending
	}
	if input.Decision == "changes_requested" && feedback == "" {
		return PublicationReviewResponse{}, false, huma.Error400BadRequest("describe the changes you need")
	}
	review.Decision = input.Decision
	review.Feedback = feedback
	review.DecidedAt = time.Now().UTC()
	var sent approvedPost
	if review.Decision == "approved" {
		sent, err = h.approveReviewTx(ctx, tx, userID, post, &review)
	} else {
		err = storeReviewDecisionTx(ctx, tx, post, &review)
	}
	if err != nil {
		return PublicationReviewResponse{}, false, err
	}
	if notify {
		if err := h.notifyPublicationReview(ctx, tx, review, !sent.scheduledAt.IsZero()); err != nil {
			return PublicationReviewResponse{}, false, err
		}
	}
	response, err := reviewResponse(review, post)
	response.ScheduledAt, response.Problem = formatOptionalTime(sent.scheduledAt), sent.problem
	return response, true, err
}

func replayReviewDecision(review models.PublicationReview, post *models.Publication, decision, feedback string) (PublicationReviewResponse, error) {
	if review.Decision != decision || review.Feedback != feedback {
		return PublicationReviewResponse{}, errReviewDecided
	}
	response, err := reviewResponse(review, post)
	if post.Status == models.PublicationStatusScheduled {
		response.ScheduledAt = formatOptionalTime(post.ScheduledAt)
	}
	return response, err
}

func storeReviewDecisionTx(ctx context.Context, tx bun.Tx, post *models.Publication, review *models.PublicationReview) error {
	if _, err := tx.NewUpdate().Model(review).Column("decision", "feedback", "decided_at", "includes_schedule").WherePK().Exec(ctx); err != nil {
		return err
	}
	post.ReviewState = review.Decision
	post.Revision++
	post.UpdatedAt = review.DecidedAt
	_, err := tx.NewUpdate().Model(post).WherePK().Exec(ctx)
	return err
}

// approveReviewedVersionTx makes sure an approval covers what would publish.
// RequireReview rejects any other version, so refuse it here rather than record
// a dead grant.
func approveReviewedVersionTx(ctx context.Context, tx bun.Tx, publicationID, submitted, userID string) error {
	same, err := reviewFingerprintsMatch(ctx, tx, publicationID, submitted)
	if err != nil {
		return err
	}
	if !same {
		return errReviewSuperseded
	}
	// PostMovo: a person who approves a post approves its YouTube video.
	if youtubepolicy.Outside(ctx) {
		return nil
	}
	return publicationauth.ApproveUpload(ctx, tx, publicationID, "", userID)
}

func reviewFingerprintsMatch(ctx context.Context, tx bun.Tx, publicationID, stored string) (bool, error) {
	current, err := publicationauth.ReviewFingerprints(ctx, tx, publicationID)
	if err != nil {
		return false, err
	}
	// jsonb re-serializes the stored value, so compare decoded snapshots.
	var submitted, now []publicationauth.Snapshot
	if err := json.Unmarshal([]byte(stored), &submitted); err != nil {
		return false, nil
	}
	if err := json.Unmarshal([]byte(current), &now); err != nil {
		return false, err
	}
	return slices.Equal(submitted, now), nil
}

type PublicationReviewsInput struct {
	PathID string `path:"id"`
}

func (h *PublicationHandler) listPublicationReviews(ctx context.Context, input *PublicationReviewsInput) (*PublicationReviewsOutput, error) {
	userID := middleware.GetUserID(ctx)
	var reviews []models.PublicationReview
	post, err := h.loadPublicationInReviewScope(ctx, input.PathID, userID)
	if err != nil {
		return nil, err
	}
	reviewOnly, err := requireReviewScope(ctx, h.db, post.WorkspaceID, userID)
	if err != nil {
		return nil, err
	}
	query := h.db.NewSelect().Model(&reviews).Where("publication_id = ?", post.ID)
	if reviewOnly {
		// Versions sent to another client are earlier drafts of this post.
		query = query.Where("reviewer_id = ?", userID)
	}
	if err := query.Order("created_at DESC").Limit(50).Scan(ctx); err != nil {
		return nil, err
	}
	response := make([]PublicationReviewResponse, 0, len(reviews))
	for _, review := range reviews {
		item, err := reviewResponse(review, post)
		if err != nil {
			return nil, err
		}
		response = append(response, item)
	}
	if err := nameReviewSenders(ctx, h.db, pointersTo(response)...); err != nil {
		return nil, err
	}
	return &PublicationReviewsOutput{Body: response}, nil
}

// Invalidate after authored changes, in the same transaction that owns the
// Publication lock. Schedule changes matter only when timing was submitted.
func (h *PublicationHandler) invalidatePublicationReviewTx(ctx context.Context, tx bun.Tx, post *models.Publication, domains []string) (bool, error) {
	if post.ReviewID == "" || len(domains) == 0 {
		return false, nil
	}
	var review models.PublicationReview
	if err := tx.NewSelect().Model(&review).Where("id = ?", post.ReviewID).Scan(ctx); err != nil {
		return false, err
	}
	changed := false
	for _, domain := range domains {
		if domain != "schedule" || review.IncludesSchedule {
			changed = true
		}
	}
	if !changed {
		return false, nil
	}
	// Keep authored times visible for the next review; remove only delivery jobs.
	if err := h.deletePendingPrimaryPublicationJobsTx(ctx, tx, post.ID); err != nil {
		return false, err
	}
	if _, err := tx.NewUpdate().Model((*models.Rendition)(nil)).Set("status = ?", models.RenditionStatusDraft).Where("publication_id = ? AND status = ?", post.ID, models.RenditionStatusScheduled).Exec(ctx); err != nil {
		return false, err
	}
	post.ReviewEpoch++
	post.ReviewState = "needs_review"
	post.Status = models.PublicationStatusDraft
	post.ActualRunAt = time.Time{}
	_, err := tx.NewUpdate().Model(post).Column("review_epoch", "review_state", "status", "actual_run_at").WherePK().Exec(ctx)
	return true, err
}

// notifyPublicationReview tells the reviewer that a post waits for them or, once
// they decided, the author what they decided.
func (h *PublicationHandler) notifyPublicationReview(ctx context.Context, tx bun.Tx, review models.PublicationReview, scheduled bool) error {
	if h.notifications == nil {
		return nil
	}
	facts := notifications.PostReviewFacts{RecipientUserID: review.RequestedBy, WorkspaceID: review.WorkspaceID, PublicationID: review.PublicationID, ReviewID: review.ID, State: review.Decision, Scheduled: scheduled, Text: review.Feedback}
	actorID := review.ReviewerID
	if review.Decision == "" {
		var submitted struct {
			SourceText string `json:"source_text"`
		}
		if err := json.Unmarshal([]byte(review.SnapshotJSON), &submitted); err != nil {
			return err
		}
		facts.RecipientUserID, facts.State, actorID = review.ReviewerID, "pending", review.RequestedBy
		facts.Text = cmp.Or(strings.TrimSpace(submitted.SourceText), review.Note)
	}
	var err error
	if facts.ActorName, err = personName(ctx, tx, actorID); err != nil {
		return err
	}
	outcome, err := notifications.NewPostReviewOutcome(facts)
	if err != nil {
		return err
	}
	return h.notifications.RecordWithDB(ctx, tx, outcome)
}

// personName is what colleagues call a person.
func personName(ctx context.Context, db bun.IDB, userID string) (string, error) {
	var person models.User
	err := db.NewSelect().Model(&person).Column("display_name", "username").Where("id = ?", userID).Scan(ctx)
	return usernames.Called(person.DisplayName, person.Username, userID), err
}

func replayPublicationReviewTx(ctx context.Context, tx bun.Tx, post *models.Publication, userID string, input *PublicationReviewInput) (*PublicationReviewResponse, error) {
	// Replay a lost submission response only for this exact submitted
	// version, author, reviewer and note. A later edit cannot reuse it.
	if post.ReviewID != "" && post.Revision == input.Body.ExpectedRevision+1 && post.ReviewState == "pending" {
		var previous models.PublicationReview
		if err := tx.NewSelect().Model(&previous).Where("id = ?", post.ReviewID).Scan(ctx); err != nil {
			return nil, err
		}
		prior, err := reviewResponse(previous, post)
		if err != nil {
			return nil, err
		}
		if previous.RequestedBy == userID && previous.ReviewerID == strings.TrimSpace(input.Body.ReviewerID) && previous.Note == strings.TrimSpace(input.Body.Note) && prior.Snapshot.Revision == input.Body.ExpectedRevision && prior.Current {
			return &prior, nil
		}
	}
	return nil, nil
}

func (h *PublicationHandler) preparePublicationReviewTx(ctx context.Context, tx bun.Tx, post *models.Publication, userID string, input *PublicationReviewInput) (models.PublicationReview, error) {
	if post.Revision != input.Body.ExpectedRevision {
		return models.PublicationReview{}, h.publicationRevisionConflict(ctx, tx, post, input.Body.ExpectedRevision)
	}
	if post.Status != models.PublicationStatusDraft {
		return models.PublicationReview{}, huma.Error409Conflict("cancel the schedule before sending this post for review")
	}
	// PostMovo fork: an admin approves for the team, too. Nobody approves their own request.
	reviewer := strings.TrimSpace(input.Body.ReviewerID)
	valid, err := tx.NewSelect().Model((*models.WorkspaceMember)(nil)).
		Where("workspace_id = ? AND user_id = ? AND status = ?", post.WorkspaceID, reviewer, models.WorkspaceMemberStatusActive).
		Where("role IN (?)", bun.List(workspaceaccess.RolesMeeting(workspaceaccess.LevelApprove))).
		Exists(ctx)
	if err != nil {
		return models.PublicationReview{}, err
	}
	if !valid || reviewer == userID {
		return models.PublicationReview{}, huma.Error400BadRequest("choose another member of this workspace who can approve posts")
	}
	snapshot, err := h.loadPublicationRevisionResponseTx(ctx, tx, post)
	if err != nil {
		return models.PublicationReview{}, err
	}
	encoded, err := json.Marshal(snapshot.response)
	if err != nil {
		return models.PublicationReview{}, err
	}
	includesSchedule := !post.ScheduledAt.IsZero()
	for _, rendition := range snapshot.response.Renditions {
		includesSchedule = includesSchedule || rendition.ScheduleOverride != ""
	}
	// The reviewed destinations must be the ones that get published.
	if err := publicationtracking.Lock(ctx, tx, post.ID, nil, nil); err != nil {
		if errors.Is(err, publicationtracking.ErrUnavailable) {
			return models.PublicationReview{}, huma.Error409Conflict(err.Error())
		}
		return models.PublicationReview{}, err
	}
	fingerprints, err := publicationauth.ReviewFingerprints(ctx, tx, post.ID)
	if err != nil {
		return models.PublicationReview{}, err
	}
	review := models.PublicationReview{FingerprintsJSON: fingerprints, ID: uuid.NewString(), PublicationID: post.ID, WorkspaceID: post.WorkspaceID, RequestedBy: userID, ReviewerID: reviewer, Epoch: post.ReviewEpoch + 1, IncludesSchedule: includesSchedule, SnapshotJSON: string(encoded), Note: strings.TrimSpace(input.Body.Note), CreatedAt: time.Now().UTC()}
	return review, nil
}

func (h *PublicationHandler) loadAssignedPublicationReviewTx(ctx context.Context, tx bun.Tx, userID string, input publicationReviewDecision) (*models.Publication, models.PublicationReview, error) {
	var decision workspaceaccess.Decision
	post, err := h.loadAuthorizedPublicationForMutationTx(ctx, tx, input.PublicationID, func(workspaceID string) error {
		if input.WorkspaceID != "" && workspaceID != input.WorkspaceID {
			return errReviewAccessDenied
		}
		var err error
		decision, err = workspaceDecision(ctx, tx, workspaceID, userID, workspaceaccess.LevelApprove)
		if err != nil {
			return err
		}
		if !decision.Allowed {
			return errReviewAccessDenied
		}
		return nil
	})
	if err != nil {
		return nil, models.PublicationReview{}, err
	}
	// Check assignment before the epoch so a caller who is not the reviewer
	// learns nothing about the review's progress.
	var review models.PublicationReview
	if err := tx.NewSelect().Model(&review).Where("id = ? AND publication_id = ?", input.ReviewID, post.ID).Scan(ctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, models.PublicationReview{}, errReviewNotAssigned
		}
		return nil, models.PublicationReview{}, err
	}
	if review.ReviewerID != userID {
		return nil, models.PublicationReview{}, errReviewNotAssigned
	}
	if post.ReviewID != input.ReviewID || post.ReviewEpoch != input.ExpectedEpoch {
		return nil, models.PublicationReview{}, errReviewSuperseded
	}
	return post, review, nil
}
