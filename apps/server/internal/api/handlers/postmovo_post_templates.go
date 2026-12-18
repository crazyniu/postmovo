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

// PostMovo, as Buffer: a workspace's own post templates, text starters offered
// on Create beside the built-in ones. Everyone who can read the workspace sees
// them; editors manage them.

const tagPostTemplates = "Post templates"

// PostTemplatesHandler serves a workspace's post templates.
type PostTemplatesHandler struct {
	db   *bun.DB
	auth middleware.Authenticator
}

func NewPostTemplatesHandler(db *bun.DB, auth middleware.Authenticator) *PostTemplatesHandler {
	return &PostTemplatesHandler{db: db, auth: auth}
}

type PostTemplateListOutput struct {
	Body struct {
		Templates []models.PostTemplate `json:"templates"`
	}
}

type PostTemplateOutput struct {
	Body models.PostTemplate
}

type PostTemplatesWorkspaceInput struct {
	WorkspaceID string `query:"workspace_id" required:"true" doc:"Workspace ID"`
}

type postTemplateFields struct {
	WorkspaceID string `json:"workspace_id" minLength:"1"`
	Title       string `json:"title" minLength:"1" maxLength:"100"`
	Body        string `json:"body" minLength:"1" maxLength:"5000"`
}

type CreatePostTemplateInput struct {
	Body postTemplateFields
}

type UpdatePostTemplateInput struct {
	ID   string `path:"id"`
	Body postTemplateFields
}

type DeletePostTemplateInput struct {
	ID          string `path:"id"`
	WorkspaceID string `query:"workspace_id" required:"true"`
}

func (h *PostTemplatesHandler) RegisterRoutes(api huma.API) {
	op := func(id, method, path, summary string) huma.Operation {
		return huma.Operation{
			OperationID: id, Method: method, Path: "/post-templates" + path, Summary: summary,
			Tags:        []string{tagPostTemplates},
			Middlewares: huma.Middlewares{middleware.AuthMiddleware(api, h.auth)},
			Errors:      []int{400, 403, 404},
		}
	}

	huma.Register(api, op("list-post-templates", http.MethodGet, "", "List the workspace's post templates, oldest first"), h.listPostTemplates)
	huma.Register(api, op("create-post-template", http.MethodPost, "", "Save a post template"), h.createPostTemplate)
	huma.Register(api, op("update-post-template", http.MethodPatch, "/{id}", "Change a post template"), h.updatePostTemplate)
	huma.Register(api, op("delete-post-template", http.MethodDelete, "/{id}", "Delete a post template"), h.deletePostTemplate)
}

func (h *PostTemplatesHandler) listPostTemplates(ctx context.Context, input *PostTemplatesWorkspaceInput) (*PostTemplateListOutput, error) {
	if err := h.require(ctx, input.WorkspaceID, workspaceaccess.LevelRead); err != nil {
		return nil, err
	}
	out := &PostTemplateListOutput{}
	out.Body.Templates = []models.PostTemplate{}
	if err := h.db.NewSelect().Model(&out.Body.Templates).
		Where("workspace_id = ?", input.WorkspaceID).OrderExpr("created_at, id").Scan(ctx); err != nil {
		return nil, huma.Error500InternalServerError("failed to load the post templates")
	}
	return out, nil
}

func (h *PostTemplatesHandler) createPostTemplate(ctx context.Context, input *CreatePostTemplateInput) (*PostTemplateOutput, error) {
	body := input.Body
	if err := h.require(ctx, body.WorkspaceID, workspaceaccess.LevelEdit); err != nil {
		return nil, err
	}
	title, text, err := postTemplateText(body)
	if err != nil {
		return nil, err
	}
	template := models.PostTemplate{ID: uuid.NewString(), WorkspaceID: body.WorkspaceID, Title: title, Body: text}
	if _, err := h.db.NewInsert().Model(&template).Returning("created_at, updated_at").Exec(ctx); err != nil {
		return nil, huma.Error500InternalServerError("failed to save the template")
	}
	return &PostTemplateOutput{Body: template}, nil
}

func (h *PostTemplatesHandler) updatePostTemplate(ctx context.Context, input *UpdatePostTemplateInput) (*PostTemplateOutput, error) {
	body := input.Body
	if err := h.require(ctx, body.WorkspaceID, workspaceaccess.LevelEdit); err != nil {
		return nil, err
	}
	title, text, err := postTemplateText(body)
	if err != nil {
		return nil, err
	}
	var template models.PostTemplate
	err = h.db.NewUpdate().Model(&template).
		Set("title = ?, body = ?, updated_at = ?", title, text, time.Now().UTC()).
		Where("id = ? AND workspace_id = ?", input.ID, body.WorkspaceID).
		Returning("*").Scan(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, huma.Error404NotFound("post template not found")
	}
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to save the template")
	}
	return &PostTemplateOutput{Body: template}, nil
}

func (h *PostTemplatesHandler) deletePostTemplate(ctx context.Context, input *DeletePostTemplateInput) (*struct{}, error) {
	if err := h.require(ctx, input.WorkspaceID, workspaceaccess.LevelEdit); err != nil {
		return nil, err
	}
	res, err := h.db.NewDelete().Model((*models.PostTemplate)(nil)).
		Where("id = ? AND workspace_id = ?", input.ID, input.WorkspaceID).Exec(ctx)
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to delete the post template")
	}
	if rows, _ := res.RowsAffected(); rows == 0 {
		return nil, huma.Error404NotFound("post template not found")
	}
	return nil, nil
}

func (h *PostTemplatesHandler) require(ctx context.Context, workspaceID string, level workspaceaccess.Level) error {
	return requireWorkspaceLevel(ctx, h.db, workspaceID, middleware.GetUserID(ctx), level)
}

// postTemplateText trims both fields and rejects ones left empty.
func postTemplateText(body postTemplateFields) (string, string, error) {
	title, text := strings.TrimSpace(body.Title), strings.TrimSpace(body.Body)
	if title == "" || text == "" {
		return "", "", huma.Error400BadRequest("title and body must not be blank")
	}
	return title, text, nil
}
