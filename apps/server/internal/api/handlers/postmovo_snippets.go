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

// PostMovo, as Buffer: snippets, text a workspace adds to posts often. The
// composer inserts them; one may be added to every new post. Everyone who can
// read the workspace sees them; editors manage them.

const tagSnippets = "Snippets"

// SnippetsHandler serves a workspace's snippets.
type SnippetsHandler struct {
	db   *bun.DB
	auth middleware.Authenticator
}

func NewSnippetsHandler(db *bun.DB, auth middleware.Authenticator) *SnippetsHandler {
	return &SnippetsHandler{db: db, auth: auth}
}

type SnippetListOutput struct {
	Body struct {
		Snippets []models.Snippet `json:"snippets"`
	}
}

type SnippetOutput struct {
	Body models.Snippet
}

type SnippetsWorkspaceInput struct {
	WorkspaceID string `query:"workspace_id" required:"true" doc:"Workspace ID"`
}

type snippetFields struct {
	WorkspaceID string `json:"workspace_id" minLength:"1"`
	Title       string `json:"title" minLength:"1" maxLength:"100"`
	Body        string `json:"body" minLength:"1" maxLength:"5000"`
	AutoAdd     bool   `json:"auto_add,omitempty" doc:"Add this snippet to every new post; another snippet that was added stops being added"`
}

type CreateSnippetInput struct {
	Body snippetFields
}

type UpdateSnippetInput struct {
	ID   string `path:"id"`
	Body snippetFields
}

type DeleteSnippetInput struct {
	ID          string `path:"id"`
	WorkspaceID string `query:"workspace_id" required:"true"`
}

func (h *SnippetsHandler) RegisterRoutes(api huma.API) {
	op := func(id, method, path, summary string) huma.Operation {
		return huma.Operation{
			OperationID: id, Method: method, Path: "/snippets" + path, Summary: summary,
			Tags:        []string{tagSnippets},
			Middlewares: huma.Middlewares{middleware.AuthMiddleware(api, h.auth)},
			Errors:      []int{400, 403, 404},
		}
	}

	huma.Register(api, op("list-snippets", http.MethodGet, "", "List the workspace's snippets, oldest first"), h.listSnippets)
	huma.Register(api, op("create-snippet", http.MethodPost, "", "Save a snippet"), h.createSnippet)
	huma.Register(api, op("update-snippet", http.MethodPatch, "/{id}", "Change a snippet"), h.updateSnippet)
	huma.Register(api, op("delete-snippet", http.MethodDelete, "/{id}", "Delete a snippet"), h.deleteSnippet)
}

func (h *SnippetsHandler) listSnippets(ctx context.Context, input *SnippetsWorkspaceInput) (*SnippetListOutput, error) {
	if err := h.require(ctx, input.WorkspaceID, workspaceaccess.LevelRead); err != nil {
		return nil, err
	}
	out := &SnippetListOutput{}
	out.Body.Snippets = []models.Snippet{}
	if err := h.db.NewSelect().Model(&out.Body.Snippets).
		Where("workspace_id = ?", input.WorkspaceID).OrderExpr("created_at, id").Scan(ctx); err != nil {
		return nil, huma.Error500InternalServerError("failed to load the snippets")
	}
	return out, nil
}

func (h *SnippetsHandler) createSnippet(ctx context.Context, input *CreateSnippetInput) (*SnippetOutput, error) {
	body := input.Body
	if err := h.require(ctx, body.WorkspaceID, workspaceaccess.LevelEdit); err != nil {
		return nil, err
	}
	title, text, err := snippetText(body)
	if err != nil {
		return nil, err
	}
	snippet := models.Snippet{ID: uuid.NewString(), WorkspaceID: body.WorkspaceID, Title: title, Body: text, AutoAdd: body.AutoAdd}
	err = h.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		if err := clearAutoAdd(ctx, tx, body.WorkspaceID, body.AutoAdd); err != nil {
			return err
		}
		_, err := tx.NewInsert().Model(&snippet).Returning("created_at, updated_at").Exec(ctx)
		return err
	})
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to save the snippet")
	}
	return &SnippetOutput{Body: snippet}, nil
}

func (h *SnippetsHandler) updateSnippet(ctx context.Context, input *UpdateSnippetInput) (*SnippetOutput, error) {
	body := input.Body
	if err := h.require(ctx, body.WorkspaceID, workspaceaccess.LevelEdit); err != nil {
		return nil, err
	}
	title, text, err := snippetText(body)
	if err != nil {
		return nil, err
	}
	var snippet models.Snippet
	err = h.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		if err := clearAutoAdd(ctx, tx, body.WorkspaceID, body.AutoAdd); err != nil {
			return err
		}
		return tx.NewUpdate().Model(&snippet).
			Set("title = ?, body = ?, auto_add = ?, updated_at = ?", title, text, body.AutoAdd, time.Now().UTC()).
			Where("id = ? AND workspace_id = ?", input.ID, body.WorkspaceID).
			Returning("*").Scan(ctx)
	})
	if errors.Is(err, sql.ErrNoRows) {
		return nil, huma.Error404NotFound("snippet not found")
	}
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to save the snippet")
	}
	return &SnippetOutput{Body: snippet}, nil
}

func (h *SnippetsHandler) deleteSnippet(ctx context.Context, input *DeleteSnippetInput) (*struct{}, error) {
	if err := h.require(ctx, input.WorkspaceID, workspaceaccess.LevelEdit); err != nil {
		return nil, err
	}
	res, err := h.db.NewDelete().Model((*models.Snippet)(nil)).
		Where("id = ? AND workspace_id = ?", input.ID, input.WorkspaceID).Exec(ctx)
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to delete the snippet")
	}
	if rows, _ := res.RowsAffected(); rows == 0 {
		return nil, huma.Error404NotFound("snippet not found")
	}
	return nil, nil
}

func (h *SnippetsHandler) require(ctx context.Context, workspaceID string, level workspaceaccess.Level) error {
	return requireWorkspaceLevel(ctx, h.db, workspaceID, middleware.GetUserID(ctx), level)
}

// clearAutoAdd stops the workspace's other snippet being added to new posts
// when this one takes its place.
func clearAutoAdd(ctx context.Context, tx bun.Tx, workspaceID string, autoAdd bool) error {
	if !autoAdd {
		return nil
	}
	_, err := tx.NewUpdate().Model((*models.Snippet)(nil)).
		Set("auto_add = false").Where("workspace_id = ? AND auto_add", workspaceID).Exec(ctx)
	return err
}

// snippetText trims the title and rejects blank fields. The body keeps its
// spacing: a sign-off starts on its own line.
func snippetText(body snippetFields) (string, string, error) {
	title := strings.TrimSpace(body.Title)
	if title == "" || strings.TrimSpace(body.Body) == "" {
		return "", "", huma.Error400BadRequest("title and body must not be blank")
	}
	return title, strings.TrimRight(body.Body, " \t\r\n"), nil
}
