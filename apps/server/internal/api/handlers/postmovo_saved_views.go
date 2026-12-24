package handlers

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"unicode/utf8"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/api/middleware"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/workspaceaccess"
)

// PostMovo, as Buffer's saved views: a person bookmarks the page and filters
// they are on, and it becomes a shortcut in their own sidebar. Views are one
// person's, in one workspace; nobody else sees them.

const tagSavedViews = "Saved views"

// savedViewLimit is Buffer's limit of views a person keeps.
const savedViewLimit = 25

// savedViewPages are the pages a view can point at: Posts (list and
// calendar), Create (ideas, templates and feeds), Inbox (comments and
// mentions) and Analytics.
var savedViewPages = []string{"/publications", "/calendar", "/create", "/create/templates", "/create/feeds", "/community", "/community/mentions", "/insights", "/insights/inbox"}

// SavedViewsHandler serves a person's saved views.
type SavedViewsHandler struct {
	db   *bun.DB
	auth middleware.Authenticator
}

func NewSavedViewsHandler(db *bun.DB, auth middleware.Authenticator) *SavedViewsHandler {
	return &SavedViewsHandler{db: db, auth: auth}
}

type SavedViewListOutput struct {
	Body struct {
		Views []models.SavedView `json:"views"`
	}
}

type SavedViewOutput struct {
	Body models.SavedView
}

type SavedViewWorkspaceInput struct {
	WorkspaceID string `query:"workspace_id" required:"true" doc:"Workspace ID"`
}

type CreateSavedViewInput struct {
	Body struct {
		WorkspaceID string `json:"workspace_id" minLength:"1"`
		Name        string `json:"name" minLength:"1" maxLength:"60"`
		Path        string `json:"path" minLength:"1" maxLength:"1024" doc:"The page and filters to return to, such as /publications?channel=…&tab=sent"`
	}
}

type RenameSavedViewInput struct {
	ID   string `path:"id"`
	Body struct {
		WorkspaceID string `json:"workspace_id" minLength:"1"`
		Name        string `json:"name" minLength:"1" maxLength:"60"`
	}
}

type DeleteSavedViewInput struct {
	ID          string `path:"id"`
	WorkspaceID string `query:"workspace_id" required:"true"`
}

type OrderSavedViewsInput struct {
	Body struct {
		WorkspaceID string   `json:"workspace_id" minLength:"1"`
		IDs         []string `json:"ids" maxItems:"25" doc:"Every view, in the order the sidebar shows them"`
	}
}

func (h *SavedViewsHandler) RegisterRoutes(api huma.API) {
	op := func(id, method, path, summary string) huma.Operation {
		return huma.Operation{
			OperationID: id, Method: method, Path: "/saved-views" + path, Summary: summary,
			Tags:        []string{tagSavedViews},
			Middlewares: huma.Middlewares{middleware.AuthMiddleware(api, h.auth)},
			Errors:      []int{400, 403, 404, 409},
		}
	}
	huma.Register(api, op("list-saved-views", http.MethodGet, "", "List your saved views in a workspace"), h.list)
	create := op("create-saved-view", http.MethodPost, "", "Save the page and filters you are on as a view")
	create.DefaultStatus = http.StatusCreated
	huma.Register(api, create, h.create)
	huma.Register(api, op("order-saved-views", http.MethodPut, "/order", "Set the order of your saved views"), h.order)
	huma.Register(api, op("rename-saved-view", http.MethodPatch, "/{id}", "Rename a saved view"), h.rename)
	huma.Register(api, op("delete-saved-view", http.MethodDelete, "/{id}", "Delete a saved view"), h.delete)
}

// mine scopes a query to the caller's views in one workspace.
func (h *SavedViewsHandler) mine(ctx context.Context, workspaceID string) (string, error) {
	userID := middleware.GetUserID(ctx)
	return userID, requireWorkspaceLevel(ctx, h.db, workspaceID, userID, workspaceaccess.LevelRead)
}

func (h *SavedViewsHandler) views(ctx context.Context, db bun.IDB, workspaceID, userID string) (*SavedViewListOutput, error) {
	out := &SavedViewListOutput{}
	out.Body.Views = []models.SavedView{}
	err := db.NewSelect().Model(&out.Body.Views).
		Where("workspace_id = ? AND user_id = ?", workspaceID, userID).
		OrderExpr("position, created_at, id").Scan(ctx)
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to load saved views")
	}
	return out, nil
}

func (h *SavedViewsHandler) list(ctx context.Context, input *SavedViewWorkspaceInput) (*SavedViewListOutput, error) {
	userID, err := h.mine(ctx, input.WorkspaceID)
	if err != nil {
		return nil, err
	}
	return h.views(ctx, h.db, input.WorkspaceID, userID)
}

func (h *SavedViewsHandler) create(ctx context.Context, input *CreateSavedViewInput) (*SavedViewOutput, error) {
	body := input.Body
	userID, err := h.mine(ctx, body.WorkspaceID)
	if err != nil {
		return nil, err
	}
	name, err := savedViewName(body.Name)
	if err != nil {
		return nil, err
	}
	path, err := savedViewPath(body.Path)
	if err != nil {
		return nil, err
	}
	view := models.SavedView{ID: uuid.NewString(), WorkspaceID: body.WorkspaceID, UserID: userID, Name: name, Path: path}
	err = h.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		// One person's saves in a workspace run one at a time, so two at once
		// cannot both pass the limit.
		if _, err := tx.NewRaw("SELECT pg_advisory_xact_lock(hashtext(?))", "saved_views:"+body.WorkspaceID+":"+userID).Exec(ctx); err != nil {
			return err
		}
		var last struct {
			Count    int `bun:"count"`
			Position int `bun:"position"`
		}
		if err := tx.NewSelect().Model((*models.SavedView)(nil)).
			ColumnExpr("count(*) AS count, coalesce(max(position), -1) AS position").
			Where("workspace_id = ? AND user_id = ?", body.WorkspaceID, userID).Scan(ctx, &last); err != nil {
			return err
		}
		if last.Count >= savedViewLimit {
			return huma.Error409Conflict("You can keep 25 saved views. Delete one to save another.")
		}
		view.Position = last.Position + 1
		_, err := tx.NewInsert().Model(&view).Exec(ctx)
		return err
	})
	if err != nil {
		return nil, savedViewWriteError(err, "failed to save the view")
	}
	return &SavedViewOutput{Body: view}, nil
}

func (h *SavedViewsHandler) rename(ctx context.Context, input *RenameSavedViewInput) (*SavedViewOutput, error) {
	userID, err := h.mine(ctx, input.Body.WorkspaceID)
	if err != nil {
		return nil, err
	}
	name, err := savedViewName(input.Body.Name)
	if err != nil {
		return nil, err
	}
	var view models.SavedView
	result, err := h.db.NewUpdate().Model(&view).Set("name = ?", name).
		Where("id = ? AND workspace_id = ? AND user_id = ?", input.ID, input.Body.WorkspaceID, userID).
		Returning("*").Exec(ctx)
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to rename the view")
	}
	if rows, _ := result.RowsAffected(); rows == 0 {
		return nil, huma.Error404NotFound("saved view not found")
	}
	return &SavedViewOutput{Body: view}, nil
}

func (h *SavedViewsHandler) delete(ctx context.Context, input *DeleteSavedViewInput) (*struct{}, error) {
	userID, err := h.mine(ctx, input.WorkspaceID)
	if err != nil {
		return nil, err
	}
	result, err := h.db.NewDelete().Model((*models.SavedView)(nil)).
		Where("id = ? AND workspace_id = ? AND user_id = ?", input.ID, input.WorkspaceID, userID).Exec(ctx)
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to delete the view")
	}
	if rows, _ := result.RowsAffected(); rows == 0 {
		return nil, huma.Error404NotFound("saved view not found")
	}
	return nil, nil
}

func (h *SavedViewsHandler) order(ctx context.Context, input *OrderSavedViewsInput) (*SavedViewListOutput, error) {
	body := input.Body
	userID, err := h.mine(ctx, body.WorkspaceID)
	if err != nil {
		return nil, err
	}
	var out *SavedViewListOutput
	err = h.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		// Views the request leaves out keep their place after the listed ones.
		for position, id := range body.IDs {
			if _, err := tx.NewUpdate().Model((*models.SavedView)(nil)).Set("position = ?", position-len(body.IDs)).
				Where("id = ? AND workspace_id = ? AND user_id = ?", id, body.WorkspaceID, userID).Exec(ctx); err != nil {
				return err
			}
		}
		var err error
		out, err = h.views(ctx, tx, body.WorkspaceID, userID)
		if err != nil {
			return err
		}
		for position := range out.Body.Views {
			if _, err := tx.NewUpdate().Model((*models.SavedView)(nil)).Set("position = ?", position).
				Where("id = ?", out.Body.Views[position].ID).Exec(ctx); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, savedViewWriteError(err, "failed to reorder the views")
	}
	return out, nil
}

func savedViewName(raw string) (string, error) {
	name := strings.Join(strings.Fields(raw), " ")
	if name == "" || utf8.RuneCountInString(name) > 60 {
		return "", huma.Error400BadRequest("name must be 1 to 60 characters")
	}
	return name, nil
}

// savedViewPath accepts only a local path to one of the pages a view can
// point at, so a stored view can never lead outside the app.
func savedViewPath(raw string) (string, error) {
	invalid := huma.Error400BadRequest("path must be a Posts, Create, Inbox or Analytics page")
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme != "" || parsed.Host != "" || parsed.Fragment != "" || strings.Contains(raw, "\\") {
		return "", invalid
	}
	for _, page := range savedViewPages {
		if parsed.Path == page {
			query := parsed.Query()
			// The workspace is the view's own; a copied link's must not override it.
			query.Del("workspace_id")
			if encoded := query.Encode(); encoded != "" {
				return page + "?" + encoded, nil
			}
			return page, nil
		}
	}
	return "", invalid
}

func savedViewWriteError(err error, fallback string) error {
	var status huma.StatusError
	if errors.As(err, &status) {
		return err
	}
	return huma.Error500InternalServerError(fallback)
}
