package handlers

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/api/middleware"
	"github.com/openpost/backend/internal/database"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/workspaceaccess"
)

// PostMovo, as Zernio: API customers keep their own ID on a workspace, such as
// the ID of the customer it serves, and find the workspace by it. Admins set
// it; anyone who can read the workspace can find it by its ID.

// WorkspaceExternalIDsHandler serves workspace external IDs.
type WorkspaceExternalIDsHandler struct {
	db   *bun.DB
	auth middleware.Authenticator
}

func NewWorkspaceExternalIDsHandler(db *bun.DB, auth middleware.Authenticator) *WorkspaceExternalIDsHandler {
	return &WorkspaceExternalIDsHandler{db: db, auth: auth}
}

type WorkspaceExternalIDBody struct {
	WorkspaceID string `json:"workspace_id"`
	Name        string `json:"name"`
	ExternalID  string `json:"external_id" doc:"Empty when the workspace has none"`
}

type WorkspaceExternalIDOutput struct {
	Body WorkspaceExternalIDBody
}

type SetWorkspaceExternalIDInput struct {
	ID   string `path:"id" doc:"Workspace ID"`
	Body struct {
		ExternalID string `json:"external_id" maxLength:"200" doc:"Your own ID for this workspace, unique in its organization. Empty removes it."`
	}
}

type FindWorkspaceByExternalIDInput struct {
	ExternalID string `query:"external_id" required:"true" minLength:"1" maxLength:"200" doc:"Your own ID for the workspace"`
}

func (h *WorkspaceExternalIDsHandler) RegisterRoutes(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "set-workspace-external-id", Method: http.MethodPut, Path: "/workspaces/{id}/external-id",
		Summary:     "Set your own ID for a workspace",
		Description: "Stores an ID from your system, such as your customer's ID, so you can find the workspace by it. Needs workspace admin access.",
		Tags:        []string{tagWorkspaces},
		Middlewares: huma.Middlewares{middleware.AuthMiddleware(api, h.auth)},
		Errors:      []int{400, 403, 404, 409},
	}, h.set)
	huma.Register(api, huma.Operation{
		OperationID: "find-workspace-by-external-id", Method: http.MethodGet, Path: "/workspaces/by-external-id",
		Summary:     "Find a workspace by your own ID",
		Tags:        []string{tagWorkspaces},
		Middlewares: huma.Middlewares{middleware.AuthMiddleware(api, h.auth)},
		Errors:      []int{403, 404},
	}, h.find)
}

func (h *WorkspaceExternalIDsHandler) set(ctx context.Context, input *SetWorkspaceExternalIDInput) (*WorkspaceExternalIDOutput, error) {
	if err := requireWorkspaceLevel(ctx, h.db, input.ID, middleware.GetUserID(ctx), workspaceaccess.LevelAdminister); err != nil {
		return nil, err
	}
	var workspace models.Workspace
	if err := h.db.NewSelect().Model(&workspace).Where("id = ?", input.ID).Scan(ctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, huma.Error404NotFound("workspace not found")
		}
		return nil, huma.Error500InternalServerError("failed to load workspace")
	}
	externalID := strings.TrimSpace(input.Body.ExternalID)
	if externalID == "" {
		if _, err := h.db.NewDelete().Model((*models.WorkspaceExternalID)(nil)).Where("workspace_id = ?", workspace.ID).Exec(ctx); err != nil {
			return nil, huma.Error500InternalServerError("failed to remove the external ID")
		}
		return &WorkspaceExternalIDOutput{Body: WorkspaceExternalIDBody{WorkspaceID: workspace.ID, Name: workspace.Name}}, nil
	}
	row := models.WorkspaceExternalID{
		WorkspaceID: workspace.ID, OrganizationID: workspace.OrganizationID, ExternalID: externalID, UpdatedAt: time.Now().UTC(),
	}
	if _, err := h.db.NewInsert().Model(&row).
		On("CONFLICT (workspace_id) DO UPDATE").
		Set("organization_id = EXCLUDED.organization_id, external_id = EXCLUDED.external_id, updated_at = EXCLUDED.updated_at").
		Exec(ctx); err != nil {
		if database.IsUniqueViolation(err, "workspace_external_ids_org_idx") {
			return nil, huma.Error409Conflict("another workspace in this organization already has this external ID")
		}
		return nil, huma.Error500InternalServerError("failed to save the external ID")
	}
	return &WorkspaceExternalIDOutput{Body: WorkspaceExternalIDBody{WorkspaceID: workspace.ID, Name: workspace.Name, ExternalID: externalID}}, nil
}

func (h *WorkspaceExternalIDsHandler) find(ctx context.Context, input *FindWorkspaceByExternalIDInput) (*WorkspaceExternalIDOutput, error) {
	userID := middleware.GetUserID(ctx)
	var rows []models.WorkspaceExternalID
	if err := h.db.NewSelect().Model(&rows).Where("external_id = ?", strings.TrimSpace(input.ExternalID)).Order("workspace_id").Scan(ctx); err != nil {
		return nil, huma.Error500InternalServerError("failed to find the workspace")
	}
	// The same ID may exist in several organizations; return the one the
	// caller can read.
	for _, row := range rows {
		if err := requireWorkspaceLevel(ctx, h.db, row.WorkspaceID, userID, workspaceaccess.LevelRead); err != nil {
			continue
		}
		var workspace models.Workspace
		if err := h.db.NewSelect().Model(&workspace).Where("id = ?", row.WorkspaceID).Scan(ctx); err != nil {
			return nil, huma.Error500InternalServerError("failed to find the workspace")
		}
		return &WorkspaceExternalIDOutput{Body: WorkspaceExternalIDBody{WorkspaceID: workspace.ID, Name: workspace.Name, ExternalID: row.ExternalID}}, nil
	}
	return nil, huma.Error404NotFound("no workspace you can open has this external ID")
}
