package handlers

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/api/middleware"
	"github.com/openpost/backend/internal/config"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/workspaceaccess"
	"github.com/openpost/backend/internal/usernames"
)

const (
	mcpToolListApprovals   = "list_approvals"
	mcpToolRequestApproval = "request_approval"
	mcpApprovalsPage       = 50
)

// mcpApproval is one request to approve a post. An assistant asks for
// approval and reads the answer; only a person in PostMovo decides.
type mcpApproval struct {
	ReviewID        string    `json:"review_id"`
	PostID          string    `json:"post_id"`
	Title           string    `json:"title,omitempty"`
	Excerpt         string    `json:"excerpt,omitempty"`
	State           string    `json:"state" enum:"pending,approved,changes_requested"`
	Current         bool      `json:"current" doc:"False when the post changed after this version was sent"`
	RequestedByName string    `json:"requested_by_name,omitempty"`
	ReviewerID      string    `json:"reviewer_id"`
	Note            string    `json:"note,omitempty"`
	Feedback        string    `json:"feedback,omitempty" doc:"What the reviewer wants changed"`
	CreatedAt       time.Time `json:"created_at"`
	DecidedAt       time.Time `json:"decided_at,omitzero"`
}

type mcpReviewer struct {
	UserID string `json:"user_id"`
	Name   string `json:"name"`
	Role   string `json:"role"`
}

type mcpApprovalList struct {
	Approvals []mcpApproval `json:"approvals"`
	Reviewers []mcpReviewer `json:"reviewers" doc:"Members request_approval can send a post to"`
	HasMore   bool          `json:"has_more"`
	// NextCursor is the last request returned; its row stays after a decision.
	NextCursor string `json:"next_cursor,omitempty"`
}

func mcpApprovalTools() []mcpPostMovoTool {
	return []mcpPostMovoTool{
		{
			name: mcpToolListApprovals, title: "List approvals", mode: mcpOperationQuery,
			description: "Read which posts wait for approval, oldest first, and who can approve. With post_id, returns that post's requests with each decision and the changes asked for, newest first. A person decides in PostMovo; no tool approves a post.",
			status:      mcpToolStatus{Invoking: "Loading approvals", Invoked: "Approvals loaded"},
			properties: map[string]any{
				"post_id": mcpTextProperty("Post ID from list_posts, to read one post's requests."),
				"cursor":  mcpTextProperty("next_cursor of the previous answer, to read the next 50 waiting posts."),
			},
			output: mcpAuthoringSchema[mcpApprovalList],
			run:    (*MCPHandler).listMCPApprovals,
		},
		{
			name: mcpToolRequestApproval, title: "Request approval", mode: mcpOperationExecute,
			description: "Send a draft to a member for approval, who is notified. Returns the request. Give the draft its date first: once approved, PostMovo schedules it at that time or in the next free queue slot. Editing the post later needs a new request. Cancel a scheduled post before sending it.",
			status:      mcpToolStatus{Invoking: "Requesting approval", Invoked: "Approval requested"},
			properties: map[string]any{
				"post_id":           mcpTextProperty("Draft to send, by its ID from list_posts."),
				"expected_revision": map[string]any{"type": "integer", "minimum": 1, "description": "Revision returned by get_post."},
				"reviewer_id":       mcpTextProperty("user_id of a reviewer from list_approvals."),
				"note":              map[string]any{"type": "string", "maxLength": 4000, "description": "Message to the reviewer."},
			},
			required: []string{"post_id", "expected_revision", "reviewer_id"},
			output:   mcpAuthoringSchema[mcpApproval],
			run:      (*MCPHandler).requestMCPApproval,
		},
	}
}

func (h *MCPHandler) listMCPApprovals(ctx context.Context, args map[string]any) (any, string, error) {
	input, err := mcpToolInput[struct {
		WorkspaceID string `json:"workspace_id"`
		PostID      string `json:"post_id"`
		Cursor      string `json:"cursor"`
	}](args)
	if err != nil {
		return nil, "", err
	}
	if !config.ClientReviewsEnabled() {
		return nil, "", errClientReviewsDisabled()
	}
	userID := middleware.GetUserID(ctx)
	if err := requireWorkspaceLevel(ctx, h.db, input.WorkspaceID, userID, workspaceaccess.LevelRead); err != nil {
		return nil, "", err
	}
	list := mcpApprovalList{Approvals: []mcpApproval{}, Reviewers: []mcpReviewer{}}
	if input.PostID != "" {
		out, err := h.publicationHandler().listPublicationReviews(ctx, &PublicationReviewsInput{PathID: input.PostID})
		if err != nil {
			return nil, "", publicationMutationHTTPError(err, "list the post's approvals")
		}
		for _, review := range out.Body {
			if review.WorkspaceID != input.WorkspaceID {
				return nil, "", huma.Error404NotFound("post not found in this workspace")
			}
			list.Approvals = append(list.Approvals, mcpApprovalFrom(review))
		}
	} else if err := h.loadMCPPendingApprovals(ctx, input.WorkspaceID, input.Cursor, &list); err != nil {
		return nil, "", err
	}
	if list.Reviewers, err = h.mcpReviewers(ctx, input.WorkspaceID, userID); err != nil {
		return nil, "", err
	}
	return list, fmt.Sprintf("%d approval request(s).", len(list.Approvals)), nil
}

func (h *MCPHandler) loadMCPPendingApprovals(ctx context.Context, workspaceID, cursor string, list *mcpApprovalList) error {
	failed := huma.Error500InternalServerError("failed to load the approvals")
	var reviews []models.PublicationReview
	query := h.db.NewSelect().Model(&reviews).
		Join("JOIN publications AS publication ON publication.review_id = publication_review.id AND publication.review_epoch = publication_review.epoch").
		Where("publication_review.workspace_id = ? AND publication.workspace_id = ?", workspaceID, workspaceID).
		Where("publication_review.decision = '' AND publication.review_state = 'pending'")
	if cursor != "" {
		last := new(models.PublicationReview)
		err := h.db.NewSelect().Model(last).Column("id", "created_at").Where("id = ? AND workspace_id = ?", cursor, workspaceID).Scan(ctx)
		if errors.Is(err, sql.ErrNoRows) {
			return huma.Error400BadRequest("cursor is not a next_cursor of this list")
		}
		if err != nil {
			return failed
		}
		query = query.Where("(publication_review.created_at, publication_review.id) > (?, ?)", last.CreatedAt, last.ID)
	}
	if err := query.Order("publication_review.created_at ASC", "publication_review.id ASC").Limit(mcpApprovalsPage + 1).Scan(ctx); err != nil {
		return failed
	}
	list.HasMore = len(reviews) > mcpApprovalsPage
	pending := make([]PublicationReviewResponse, 0, len(reviews))
	for _, review := range reviews[:min(len(reviews), mcpApprovalsPage)] {
		item, err := reviewResponse(review, &models.Publication{ReviewID: review.ID, ReviewEpoch: review.Epoch})
		if err != nil {
			return failed
		}
		pending = append(pending, item)
	}
	if err := nameReviewSenders(ctx, h.db, pointersTo(pending)...); err != nil {
		return failed
	}
	if list.HasMore {
		list.NextCursor = pending[len(pending)-1].ID
	}
	for _, review := range pending {
		list.Approvals = append(list.Approvals, mcpApprovalFrom(review))
	}
	return nil
}

// mcpReviewers names the members who may approve; nobody approves their own request.
func (h *MCPHandler) mcpReviewers(ctx context.Context, workspaceID, userID string) ([]mcpReviewer, error) {
	var members []struct {
		UserID      string `bun:"user_id"`
		Role        string `bun:"role"`
		DisplayName string `bun:"display_name"`
		Username    string `bun:"username"`
	}
	err := h.db.NewSelect().TableExpr("workspace_members AS member").
		Join("JOIN users AS u ON u.id = member.user_id").
		ColumnExpr("member.user_id, member.role, u.display_name, u.username").
		Where("member.workspace_id = ? AND member.status = ? AND member.user_id <> ?", workspaceID, models.WorkspaceMemberStatusActive, userID).
		Where("member.role IN (?)", bun.List(workspaceaccess.RolesMeeting(workspaceaccess.LevelApprove))).
		OrderExpr("member.created_at, member.user_id").Limit(100).Scan(ctx, &members)
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to load the reviewers")
	}
	reviewers := make([]mcpReviewer, 0, len(members))
	for _, member := range members {
		reviewers = append(reviewers, mcpReviewer{
			UserID: member.UserID, Role: member.Role,
			Name: usernames.Called(member.DisplayName, member.Username, member.UserID),
		})
	}
	return reviewers, nil
}

func (h *MCPHandler) requestMCPApproval(ctx context.Context, args map[string]any) (any, string, error) {
	input, err := mcpToolInput[struct {
		WorkspaceID      string `json:"workspace_id"`
		PostID           string `json:"post_id"`
		ExpectedRevision int    `json:"expected_revision"`
		ReviewerID       string `json:"reviewer_id"`
		Note             string `json:"note"`
	}](args)
	if err != nil {
		return nil, "", err
	}
	if err := h.requireMCPPost(ctx, input.WorkspaceID, input.PostID); err != nil {
		return nil, "", err
	}
	request := &PublicationReviewInput{PathID: input.PostID}
	request.Body.ExpectedRevision, request.Body.ReviewerID, request.Body.Note = input.ExpectedRevision, input.ReviewerID, input.Note
	out, err := h.publicationHandler().requestPublicationReview(ctx, request)
	if err != nil {
		return nil, "", err
	}
	return mcpApprovalFrom(out.Body), "Approval requested.", nil
}

func (h *MCPHandler) requireMCPPost(ctx context.Context, workspaceID, postID string) error {
	found, err := h.db.NewSelect().Model((*models.Publication)(nil)).
		Where("id = ? AND workspace_id = ?", postID, workspaceID).Exists(ctx)
	if err != nil {
		return huma.Error500InternalServerError("failed to load the post")
	}
	if !found {
		return huma.Error404NotFound("post not found in this workspace")
	}
	return nil
}

func mcpApprovalFrom(review PublicationReviewResponse) mcpApproval {
	const excerptLength = 200
	excerpt := []rune(review.Snapshot.SourceText)
	return mcpApproval{
		ReviewID: review.ID, PostID: review.PublicationID, Title: review.Snapshot.Title,
		Excerpt: string(excerpt[:min(len(excerpt), excerptLength)]),
		State:   cmp.Or(review.Decision, "pending"), Current: review.Current,
		RequestedByName: review.RequestedByName, ReviewerID: review.ReviewerID, Note: review.Note,
		Feedback: review.Feedback, CreatedAt: review.CreatedAt, DecidedAt: review.DecidedAt,
	}
}
