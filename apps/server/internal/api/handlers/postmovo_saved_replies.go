package handlers

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/api/middleware"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/workspaceaccess"
)

// PostMovo, as Buffer: saved replies, text a workspace sends often, offered as
// quick replies in Community. Everyone who can read the workspace sees them;
// editors manage them.

const tagSavedReplies = "Saved replies"

// SavedRepliesHandler serves a workspace's saved replies.
type SavedRepliesHandler struct {
	db   *bun.DB
	auth middleware.Authenticator
}

func NewSavedRepliesHandler(db *bun.DB, auth middleware.Authenticator) *SavedRepliesHandler {
	return &SavedRepliesHandler{db: db, auth: auth}
}

type SavedReplyListOutput struct {
	Body struct {
		Replies []models.SavedReply `json:"replies"`
	}
}

type SavedReplyOutput struct {
	Body models.SavedReply
}

type SavedRepliesWorkspaceInput struct {
	WorkspaceID string `query:"workspace_id" required:"true" doc:"Workspace ID"`
}

type savedReplyFields struct {
	WorkspaceID string `json:"workspace_id" minLength:"1"`
	Title       string `json:"title" minLength:"1" maxLength:"100"`
	Body        string `json:"body" minLength:"1" maxLength:"2000"`
}

type CreateSavedReplyInput struct {
	Body savedReplyFields
}

type UpdateSavedReplyInput struct {
	ID   string `path:"id"`
	Body savedReplyFields
}

type DeleteSavedReplyInput struct {
	ID          string `path:"id"`
	WorkspaceID string `query:"workspace_id" required:"true"`
}

func (h *SavedRepliesHandler) RegisterRoutes(api huma.API) {
	op := func(id, method, path, summary string) huma.Operation {
		return huma.Operation{
			OperationID: id, Method: method, Path: "/saved-replies" + path, Summary: summary,
			Tags:        []string{tagSavedReplies},
			Middlewares: huma.Middlewares{middleware.AuthMiddleware(api, h.auth)},
			Errors:      []int{400, 403, 404},
		}
	}

	huma.Register(api, op("list-saved-replies", http.MethodGet, "", "List the workspace's saved replies, oldest first"), h.listSavedReplies)
	huma.Register(api, op("create-saved-reply", http.MethodPost, "", "Save a reply"), h.createSavedReply)
	huma.Register(api, op("update-saved-reply", http.MethodPatch, "/{id}", "Change a saved reply"), h.updateSavedReply)
	huma.Register(api, op("delete-saved-reply", http.MethodDelete, "/{id}", "Delete a saved reply"), h.deleteSavedReply)
}

func (h *SavedRepliesHandler) listSavedReplies(ctx context.Context, input *SavedRepliesWorkspaceInput) (*SavedReplyListOutput, error) {
	if err := h.require(ctx, input.WorkspaceID, workspaceaccess.LevelRead); err != nil {
		return nil, err
	}
	out := &SavedReplyListOutput{}
	out.Body.Replies = []models.SavedReply{}
	if err := h.db.NewSelect().Model(&out.Body.Replies).
		Where("workspace_id = ?", input.WorkspaceID).OrderExpr("created_at, id").Scan(ctx); err != nil {
		return nil, huma.Error500InternalServerError("failed to load the saved replies")
	}
	return out, nil
}

func (h *SavedRepliesHandler) createSavedReply(ctx context.Context, input *CreateSavedReplyInput) (*SavedReplyOutput, error) {
	body := input.Body
	if err := h.require(ctx, body.WorkspaceID, workspaceaccess.LevelEdit); err != nil {
		return nil, err
	}
	title, text, err := savedReplyText(body)
	if err != nil {
		return nil, err
	}
	reply := models.SavedReply{ID: uuid.NewString(), WorkspaceID: body.WorkspaceID, Title: title, Body: text}
	if _, err := h.db.NewInsert().Model(&reply).Returning("created_at, updated_at").Exec(ctx); err != nil {
		return nil, huma.Error500InternalServerError("failed to save the reply")
	}
	return &SavedReplyOutput{Body: reply}, nil
}

func (h *SavedRepliesHandler) updateSavedReply(ctx context.Context, input *UpdateSavedReplyInput) (*SavedReplyOutput, error) {
	body := input.Body
	if err := h.require(ctx, body.WorkspaceID, workspaceaccess.LevelEdit); err != nil {
		return nil, err
	}
	title, text, err := savedReplyText(body)
	if err != nil {
		return nil, err
	}
	var reply models.SavedReply
	err = h.db.NewUpdate().Model(&reply).
		Set("title = ?, body = ?, updated_at = ?", title, text, time.Now().UTC()).
		Where("id = ? AND workspace_id = ?", input.ID, body.WorkspaceID).
		Returning("*").Scan(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, huma.Error404NotFound("saved reply not found")
	}
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to save the reply")
	}
	return &SavedReplyOutput{Body: reply}, nil
}

func (h *SavedRepliesHandler) deleteSavedReply(ctx context.Context, input *DeleteSavedReplyInput) (*struct{}, error) {
	if err := h.require(ctx, input.WorkspaceID, workspaceaccess.LevelEdit); err != nil {
		return nil, err
	}
	res, err := h.db.NewDelete().Model((*models.SavedReply)(nil)).
		Where("id = ? AND workspace_id = ?", input.ID, input.WorkspaceID).Exec(ctx)
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to delete the saved reply")
	}
	if rows, _ := res.RowsAffected(); rows == 0 {
		return nil, huma.Error404NotFound("saved reply not found")
	}
	return nil, nil
}

func (h *SavedRepliesHandler) require(ctx context.Context, workspaceID string, level workspaceaccess.Level) error {
	return requireWorkspaceLevel(ctx, h.db, workspaceID, middleware.GetUserID(ctx), level)
}

// savedReplyText trims both fields and rejects ones left empty.
func savedReplyText(body savedReplyFields) (string, string, error) {
	title, text := strings.TrimSpace(body.Title), strings.TrimSpace(body.Body)
	if title == "" || text == "" {
		return "", "", huma.Error400BadRequest("title and body must not be blank")
	}
	return title, text, nil
}
