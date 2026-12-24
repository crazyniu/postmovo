package handlers

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/api/middleware"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/workspaceaccess"
)

// PostMovo, as Buffer: Scratchpad items are the ideas, and this board adds
// the columns they sit in. Ideas themselves are still created, edited and
// handed off to drafts through Scratchpad (API and MCP); an idea with no
// placement is in Unassigned.

const tagIdeaBoard = "Ideas board"

// IdeaBoardHandler serves the Ideas board columns and placements.
type IdeaBoardHandler struct {
	db   *bun.DB
	auth middleware.Authenticator
}

func NewIdeaBoardHandler(db *bun.DB, auth middleware.Authenticator) *IdeaBoardHandler {
	return &IdeaBoardHandler{db: db, auth: auth}
}

// IdeaBoard is a workspace's columns and where each placed idea sits.
type IdeaBoard struct {
	Groups     []models.IdeaGroup     `json:"groups" doc:"Columns in board order; Unassigned is implicit and comes first"`
	Placements []models.IdeaPlacement `json:"placements" doc:"Placed ideas; an idea not listed is in Unassigned"`
}

type IdeaBoardOutput struct {
	Body IdeaBoard
}

type IdeaGroupOutput struct {
	Body models.IdeaGroup
}

type GetIdeaBoardInput struct {
	WorkspaceID string `query:"workspace_id" required:"true" doc:"Workspace ID"`
}

type CreateIdeaGroupInput struct {
	Body struct {
		WorkspaceID string `json:"workspace_id" minLength:"1"`
		Name        string `json:"name" minLength:"1" maxLength:"100"`
	}
}

type UpdateIdeaGroupInput struct {
	ID   string `path:"id"`
	Body struct {
		WorkspaceID string `json:"workspace_id" minLength:"1"`
		Name        string `json:"name" minLength:"1" maxLength:"100"`
	}
}

type DeleteIdeaGroupInput struct {
	ID          string `path:"id"`
	WorkspaceID string `query:"workspace_id" required:"true"`
}

type OrderIdeaGroupsInput struct {
	Body struct {
		WorkspaceID string   `json:"workspace_id" minLength:"1"`
		IDs         []string `json:"ids" maxItems:"200" doc:"Every column, in the new order"`
	}
}

type PlaceIdeasInput struct {
	Body struct {
		WorkspaceID string   `json:"workspace_id" minLength:"1"`
		GroupID     string   `json:"group_id" doc:"Target column; empty for Unassigned"`
		ItemIDs     []string `json:"item_ids" maxItems:"500" doc:"The column's ideas in order. Ideas listed move here. Ideas the column already holds stay, after the listed ones; place them in Unassigned to take them out."`
	}
}

func (h *IdeaBoardHandler) RegisterRoutes(api huma.API) {
	op := func(id, method, path, summary string) huma.Operation {
		return huma.Operation{
			OperationID: id, Method: method, Path: "/idea-board" + path, Summary: summary,
			Tags:        []string{tagIdeaBoard},
			Middlewares: huma.Middlewares{middleware.AuthMiddleware(api, h.auth)},
			Errors:      []int{400, 403, 404},
		}
	}

	huma.Register(api, op("get-idea-board", http.MethodGet, "", "List the Ideas board columns and placements"), h.getIdeaBoard)
	huma.Register(api, op("create-idea-group", http.MethodPost, "/groups", "Add a column at the end of the board"), h.createIdeaGroup)
	huma.Register(api, op("update-idea-group", http.MethodPatch, "/groups/{id}", "Rename a column"), h.updateIdeaGroup)
	huma.Register(api, op("delete-idea-group", http.MethodDelete, "/groups/{id}", "Delete a column; its ideas go to Unassigned"), h.deleteIdeaGroup)
	huma.Register(api, op("order-idea-groups", http.MethodPost, "/groups/order", "Reorder the columns"), h.orderIdeaGroups)
	huma.Register(api, op("place-ideas", http.MethodPost, "/place", "Set the ideas a column holds and their order"), h.placeIdeas)
}

func (h *IdeaBoardHandler) getIdeaBoard(ctx context.Context, input *GetIdeaBoardInput) (*IdeaBoardOutput, error) {
	if err := h.require(ctx, input.WorkspaceID); err != nil {
		return nil, err
	}
	if err := h.seedIdeaBoard(ctx, input.WorkspaceID); err != nil {
		return nil, huma.Error500InternalServerError("failed to load the board")
	}
	return h.board(ctx, input.WorkspaceID)
}

func (h *IdeaBoardHandler) createIdeaGroup(ctx context.Context, input *CreateIdeaGroupInput) (*IdeaGroupOutput, error) {
	body := input.Body
	if err := h.require(ctx, body.WorkspaceID); err != nil {
		return nil, err
	}
	name, err := ideaGroupName(body.Name)
	if err != nil {
		return nil, err
	}
	group := models.IdeaGroup{ID: uuid.NewString(), WorkspaceID: body.WorkspaceID, Name: name}
	err = h.db.RunInTx(ctx, &sql.TxOptions{}, func(ctx context.Context, tx bun.Tx) error {
		if err := tx.NewSelect().Model((*models.IdeaGroup)(nil)).
			ColumnExpr("COALESCE(MAX(position) + 1, 0)").Where("workspace_id = ?", body.WorkspaceID).
			Scan(ctx, &group.Position); err != nil {
			return err
		}
		_, err := tx.NewInsert().Model(&group).Exec(ctx)
		return err
	})
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to add the column")
	}
	return &IdeaGroupOutput{Body: group}, nil
}

func (h *IdeaBoardHandler) updateIdeaGroup(ctx context.Context, input *UpdateIdeaGroupInput) (*IdeaGroupOutput, error) {
	body := input.Body
	if err := h.require(ctx, body.WorkspaceID); err != nil {
		return nil, err
	}
	name, err := ideaGroupName(body.Name)
	if err != nil {
		return nil, err
	}
	var group models.IdeaGroup
	err = h.db.NewUpdate().Model(&group).
		Set("name = ?, updated_at = ?", name, time.Now().UTC()).
		Where("id = ? AND workspace_id = ?", input.ID, body.WorkspaceID).
		Returning("*").Scan(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, huma.Error404NotFound("column not found")
	}
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to rename the column")
	}
	return &IdeaGroupOutput{Body: group}, nil
}

func (h *IdeaBoardHandler) deleteIdeaGroup(ctx context.Context, input *DeleteIdeaGroupInput) (*struct{}, error) {
	if err := h.require(ctx, input.WorkspaceID); err != nil {
		return nil, err
	}
	res, err := h.db.NewDelete().Model((*models.IdeaGroup)(nil)).
		Where("id = ? AND workspace_id = ?", input.ID, input.WorkspaceID).Exec(ctx)
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to delete the column")
	}
	if rows, _ := res.RowsAffected(); rows == 0 {
		return nil, huma.Error404NotFound("column not found")
	}
	return nil, nil
}

func (h *IdeaBoardHandler) orderIdeaGroups(ctx context.Context, input *OrderIdeaGroupsInput) (*IdeaBoardOutput, error) {
	body := input.Body
	if err := h.require(ctx, body.WorkspaceID); err != nil {
		return nil, err
	}
	err := h.db.RunInTx(ctx, &sql.TxOptions{}, func(ctx context.Context, tx bun.Tx) error {
		var ids []string
		if err := tx.NewSelect().Model((*models.IdeaGroup)(nil)).Column("id").
			Where("workspace_id = ?", body.WorkspaceID).For("UPDATE").Scan(ctx, &ids); err != nil {
			return err
		}
		if !sameIDSet(ids, body.IDs) {
			return huma.Error400BadRequest("ids must list every column exactly once")
		}
		for position, id := range body.IDs {
			if _, err := tx.NewUpdate().Model((*models.IdeaGroup)(nil)).Set("position = ?", position).
				Where("id = ? AND workspace_id = ?", id, body.WorkspaceID).Exec(ctx); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, postmovoError(err, "failed to reorder the columns")
	}
	return h.board(ctx, body.WorkspaceID)
}

func (h *IdeaBoardHandler) placeIdeas(ctx context.Context, input *PlaceIdeasInput) (*IdeaBoardOutput, error) {
	body := input.Body
	if err := h.require(ctx, body.WorkspaceID); err != nil {
		return nil, err
	}
	if !uniqueIDs(body.ItemIDs) {
		return nil, huma.Error400BadRequest("item_ids must not repeat")
	}
	err := h.db.RunInTx(ctx, &sql.TxOptions{}, func(ctx context.Context, tx bun.Tx) error {
		return placeIdeas(ctx, tx, body.WorkspaceID, body.GroupID, body.ItemIDs)
	})
	if err != nil {
		return nil, postmovoError(err, "failed to move the ideas")
	}
	return h.board(ctx, body.WorkspaceID)
}

func (h *IdeaBoardHandler) require(ctx context.Context, workspaceID string) error {
	return requireWorkspaceLevel(ctx, h.db, workspaceID, middleware.GetUserID(ctx), workspaceaccess.LevelEdit)
}

func (h *IdeaBoardHandler) board(ctx context.Context, workspaceID string) (*IdeaBoardOutput, error) {
	out := &IdeaBoardOutput{Body: IdeaBoard{Groups: []models.IdeaGroup{}, Placements: []models.IdeaPlacement{}}}
	if err := h.db.NewSelect().Model(&out.Body.Groups).Where("workspace_id = ?", workspaceID).
		Order("position ASC", "created_at ASC").Scan(ctx); err != nil {
		return nil, huma.Error500InternalServerError("failed to load the board")
	}
	if err := h.db.NewSelect().Model(&out.Body.Placements).Where("workspace_id = ?", workspaceID).
		Order("group_id ASC", "position ASC").Scan(ctx); err != nil {
		return nil, huma.Error500InternalServerError("failed to load the board")
	}
	return out, nil
}

// placeIdeas puts itemIDs in groupID, in order. Ideas listed leave any other
// column. Ideas the column holds that are not listed stay after them: a teammate
// added those since the caller loaded the board.
func placeIdeas(ctx context.Context, tx bun.Tx, workspaceID, groupID string, itemIDs []string) error {
	if groupID != "" {
		exists, err := tx.NewSelect().Model((*models.IdeaGroup)(nil)).
			Where("id = ? AND workspace_id = ?", groupID, workspaceID).For("UPDATE").Exists(ctx)
		if err != nil {
			return err
		}
		if !exists {
			return huma.Error404NotFound("column not found")
		}
	}
	if len(itemIDs) > 0 {
		count, err := tx.NewSelect().Table("scratchpad_items").
			Where("workspace_id = ? AND id IN (?)", workspaceID, bun.List(itemIDs)).Count(ctx)
		if err != nil {
			return err
		}
		if count != int64(len(itemIDs)) {
			return huma.Error404NotFound("an idea was not found")
		}
	}
	if len(itemIDs) == 0 {
		return nil
	}
	if _, err := tx.NewDelete().Model((*models.IdeaPlacement)(nil)).
		Where("workspace_id = ? AND item_id IN (?)", workspaceID, bun.List(itemIDs)).Exec(ctx); err != nil {
		return err
	}
	if groupID == "" {
		return nil
	}
	var staying []string
	if err := tx.NewSelect().Model((*models.IdeaPlacement)(nil)).Column("item_id").
		Where("workspace_id = ? AND group_id = ?", workspaceID, groupID).Order("position ASC").
		Scan(ctx, &staying); err != nil {
		return err
	}
	if _, err := tx.NewDelete().Model((*models.IdeaPlacement)(nil)).
		Where("workspace_id = ? AND group_id = ?", workspaceID, groupID).Exec(ctx); err != nil {
		return err
	}
	placements := make([]models.IdeaPlacement, len(itemIDs)+len(staying))
	for position, id := range slices.Concat(itemIDs, staying) {
		placements[position] = models.IdeaPlacement{ItemID: id, WorkspaceID: workspaceID, GroupID: groupID, Position: position}
	}
	_, err := tx.NewInsert().Model(&placements).Exec(ctx)
	return err
}

func ideaGroupName(raw string) (string, error) {
	name := strings.TrimSpace(raw)
	if name == "" || utf8.RuneCountInString(name) > 100 {
		return "", huma.Error400BadRequest("name must be 1 to 100 characters")
	}
	return name, nil
}

func postmovoError(err error, fallback string) error {
	var status huma.StatusError
	if errors.As(err, &status) {
		return status
	}
	return huma.Error500InternalServerError(fallback)
}

func uniqueIDs(ids []string) bool {
	seen := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		if _, ok := seen[id]; ok || id == "" {
			return false
		}
		seen[id] = struct{}{}
	}
	return true
}

func sameIDSet(have, want []string) bool {
	if len(have) != len(want) || !uniqueIDs(want) {
		return false
	}
	set := make(map[string]struct{}, len(have))
	for _, id := range have {
		set[id] = struct{}{}
	}
	for _, id := range want {
		if _, ok := set[id]; !ok {
			return false
		}
	}
	return true
}
