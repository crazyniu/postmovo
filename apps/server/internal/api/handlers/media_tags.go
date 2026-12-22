package handlers

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
	"github.com/openpost/backend/internal/api/middleware"
	"github.com/openpost/backend/internal/models"
	"github.com/uptrace/bun"
)

type MediaTagResponse struct {
	ID          string `json:"id"`
	WorkspaceID string `json:"workspace_id"`
	Name        string `json:"name"`
	ItemCount   int    `json:"item_count"`
	CreatedAt   string `json:"created_at"`
}

type ListMediaTagsInput struct {
	WorkspaceID string `query:"workspace_id" required:"true"`
}

type ListMediaTagsOutput struct {
	Body struct {
		Tags    []MediaTagResponse `json:"tags"`
		CanEdit bool               `json:"can_edit"`
	}
}

type CreateMediaTagInput struct {
	Body struct {
		WorkspaceID string `json:"workspace_id"`
		Name        string `json:"name" minLength:"1" maxLength:"64"`
	}
}

type CreateMediaTagOutput struct {
	Body MediaTagResponse
}

type UpdateMediaTagInput struct {
	PathID string `path:"id"`
	Body   struct {
		Name string `json:"name" minLength:"1" maxLength:"64"`
	}
}

type UpdateMediaTagOutput struct {
	Body MediaTagResponse
}

type DeleteMediaTagInput struct {
	PathID string `path:"id"`
}

type DeleteMediaTagOutput struct {
	Body struct {
		Deleted bool `json:"deleted"`
	}
}

type ReplaceMediaTagItemsInput struct {
	PathID string `path:"id"`
	Body   struct {
		MediaIDs []string `json:"media_ids" maxItems:"500"`
		Mode     string   `json:"mode,omitempty" enum:"replace,add,remove" default:"replace"`
	}
}

type ReplaceMediaTagItemsOutput struct {
	Body struct {
		Count int `json:"count"`
	}
}

// MediaTagHandler serves the Media library's tags.
type MediaTagHandler struct {
	db   *bun.DB
	auth middleware.Authenticator
}

func NewMediaTagHandler(db *bun.DB, authenticator middleware.Authenticator) *MediaTagHandler {
	return &MediaTagHandler{db: db, auth: authenticator}
}

func (h *MediaTagHandler) RegisterRoutes(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "list-media-tags",
		Method:      http.MethodGet,
		Path:        "/media/tags",
		Summary:     "List media tags",
		Tags:        []string{tagMedia},
		Middlewares: huma.Middlewares{middleware.AuthMiddleware(api, h.auth)},
	}, h.listTags)
	huma.Register(api, huma.Operation{
		OperationID: "create-media-tag",
		Method:      http.MethodPost,
		Path:        "/media/tags",
		Summary:     "Create a media tag",
		Tags:        []string{tagMedia},
		Middlewares: huma.Middlewares{middleware.AuthMiddleware(api, h.auth)},
	}, h.createTag)
	huma.Register(api, huma.Operation{
		OperationID: "delete-media-tag",
		Method:      http.MethodDelete,
		Path:        "/media/tags/{id}",
		Summary:     "Delete a media tag without deleting media",
		Tags:        []string{tagMedia},
		Middlewares: huma.Middlewares{middleware.AuthMiddleware(api, h.auth)},
	}, h.deleteTag)
	huma.Register(api, huma.Operation{
		OperationID: "update-media-tag",
		Method:      http.MethodPatch,
		Path:        "/media/tags/{id}",
		Summary:     "Rename a media tag",
		Tags:        []string{tagMedia},
		Middlewares: huma.Middlewares{middleware.AuthMiddleware(api, h.auth)},
	}, h.updateTag)
	huma.Register(api, huma.Operation{
		OperationID: "replace-media-tag-items",
		Method:      http.MethodPut,
		Path:        "/media/tags/{id}/items",
		Summary:     "Replace a media tag's assignments",
		Tags:        []string{tagMedia},
		Middlewares: huma.Middlewares{middleware.AuthMiddleware(api, h.auth)},
	}, h.replaceTagItems)
}

func (h *MediaTagHandler) listTags(ctx context.Context, input *ListMediaTagsInput) (*ListMediaTagsOutput, error) {
	canEdit, err := h.requireAccess(ctx, input.WorkspaceID, false)
	if err != nil {
		return nil, err
	}
	var rows []struct {
		models.MediaTag
		ItemCount int `bun:"item_count"`
	}
	if err := h.db.NewSelect().
		TableExpr("media_tags AS t").
		ColumnExpr("t.*").
		ColumnExpr("(SELECT COUNT(*) FROM media_tag_assignments a WHERE a.tag_id = t.id) AS item_count").
		Where("t.workspace_id = ?", input.WorkspaceID).
		OrderExpr("LOWER(t.name) ASC").
		Scan(ctx, &rows); err != nil {
		return nil, huma.Error500InternalServerError("failed to list media tags")
	}
	out := &ListMediaTagsOutput{}
	out.Body.CanEdit = canEdit
	out.Body.Tags = make([]MediaTagResponse, 0, len(rows))
	for _, row := range rows {
		out.Body.Tags = append(out.Body.Tags, tagResponse(row.MediaTag, row.ItemCount))
	}
	return out, nil
}

func (h *MediaTagHandler) createTag(ctx context.Context, input *CreateMediaTagInput) (*CreateMediaTagOutput, error) {
	if _, err := h.requireAccess(ctx, input.Body.WorkspaceID, true); err != nil {
		return nil, err
	}
	name := strings.TrimSpace(input.Body.Name)
	if name == "" {
		return nil, huma.Error400BadRequest("tag name is required")
	}
	tag := &models.MediaTag{
		ID:             uuid.NewString(),
		WorkspaceID:    input.Body.WorkspaceID,
		Name:           name,
		NormalizedName: strings.ToLower(name),
		CreatedAt:      time.Now().UTC(),
	}
	if _, err := h.db.NewInsert().Model(tag).Exec(ctx); err != nil {
		return nil, huma.NewError(http.StatusConflict, "a tag with this name already exists")
	}
	return &CreateMediaTagOutput{Body: tagResponse(*tag, 0)}, nil
}

func (h *MediaTagHandler) deleteTag(ctx context.Context, input *DeleteMediaTagInput) (*DeleteMediaTagOutput, error) {
	tag, err := h.loadTag(ctx, input.PathID)
	if err != nil {
		return nil, err
	}
	if _, err := h.requireAccess(ctx, tag.WorkspaceID, true); err != nil {
		return nil, err
	}
	if _, err := h.db.NewDelete().Model(tag).WherePK().Exec(ctx); err != nil {
		return nil, huma.Error500InternalServerError("failed to delete media tag")
	}
	return &DeleteMediaTagOutput{Body: struct {
		Deleted bool `json:"deleted"`
	}{Deleted: true}}, nil
}

func (h *MediaTagHandler) updateTag(ctx context.Context, input *UpdateMediaTagInput) (*UpdateMediaTagOutput, error) {
	tag, err := h.loadTag(ctx, input.PathID)
	if err != nil {
		return nil, err
	}
	if _, err := h.requireAccess(ctx, tag.WorkspaceID, true); err != nil {
		return nil, err
	}
	name := strings.TrimSpace(input.Body.Name)
	if name == "" {
		return nil, huma.Error400BadRequest("tag name is required")
	}
	tag.Name = name
	tag.NormalizedName = strings.ToLower(name)
	if _, err := h.db.NewUpdate().Model(tag).Column("name", "normalized_name").WherePK().Exec(ctx); err != nil {
		return nil, huma.Error400BadRequest("a tag with that name already exists")
	}
	count, err := h.db.NewSelect().Model((*models.MediaTagAssignment)(nil)).Where("tag_id = ?", tag.ID).Count(ctx)
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to count tag items")
	}
	return &UpdateMediaTagOutput{Body: tagResponse(*tag, int(count))}, nil
}

func (h *MediaTagHandler) replaceTagItems(ctx context.Context, input *ReplaceMediaTagItemsInput) (*ReplaceMediaTagItemsOutput, error) {
	tag, err := h.loadTag(ctx, input.PathID)
	if err != nil {
		return nil, err
	}
	if _, err := h.requireAccess(ctx, tag.WorkspaceID, true); err != nil {
		return nil, err
	}
	ids := uniqueMediaTagStrings(input.Body.MediaIDs)
	if _, err := h.workspaceMediaByID(ctx, tag.WorkspaceID, ids); err != nil {
		return nil, err
	}
	mode := strings.TrimSpace(input.Body.Mode)
	if mode == "" {
		mode = "replace"
	}
	if err := h.db.RunInTx(ctx, &sql.TxOptions{}, func(txCtx context.Context, tx bun.Tx) error {
		if mode == "replace" {
			if _, err := tx.NewDelete().Model((*models.MediaTagAssignment)(nil)).Where("tag_id = ?", tag.ID).Exec(txCtx); err != nil {
				return err
			}
		}
		if mode == "remove" {
			if len(ids) == 0 {
				return nil
			}
			_, err := tx.NewDelete().
				Model((*models.MediaTagAssignment)(nil)).
				Where("tag_id = ? AND media_id IN (?)", tag.ID, bun.List(ids)).
				Exec(txCtx)
			return err
		}
		if len(ids) == 0 {
			return nil
		}
		items := make([]models.MediaTagAssignment, 0, len(ids))
		for _, mediaID := range ids {
			items = append(items, models.MediaTagAssignment{TagID: tag.ID, MediaID: mediaID, CreatedAt: time.Now().UTC()})
		}
		query := tx.NewInsert().Model(&items)
		if mode == "add" {
			query = query.On("CONFLICT (tag_id, media_id) DO NOTHING")
		}
		_, err := query.Exec(txCtx)
		return err
	}); err != nil {
		return nil, huma.Error500InternalServerError("failed to update media tag")
	}
	if err := h.promoteTaggedMedia(ctx, tag.WorkspaceID, mode, ids); err != nil {
		return nil, err
	}
	count, err := h.db.NewSelect().
		Model((*models.MediaTagAssignment)(nil)).
		Where("tag_id = ?", tag.ID).
		Count(ctx)
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to count media tag items")
	}
	return &ReplaceMediaTagItemsOutput{Body: struct {
		Count int `json:"count"`
	}{Count: int(count)}}, nil
}

func (h *MediaTagHandler) promoteTaggedMedia(ctx context.Context, workspaceID, mode string, mediaIDs []string) error {
	if mode == "remove" || len(mediaIDs) == 0 {
		return nil
	}
	if _, err := h.db.NewUpdate().Model((*models.MediaAttachment)(nil)).
		Set("retention_class = ?", "library").
		Where("workspace_id = ? AND id IN (?)", workspaceID, bun.List(mediaIDs)).
		Exec(ctx); err != nil {
		return huma.Error500InternalServerError("failed to keep tagged media in the library")
	}
	return nil
}

func (h *MediaTagHandler) loadTag(ctx context.Context, id string) (*models.MediaTag, error) {
	var tag models.MediaTag
	err := h.db.NewSelect().Model(&tag).Where("id = ?", id).Scan(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, huma.Error404NotFound("media tag not found")
	}
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to load media tag")
	}
	return &tag, nil
}

func (h *MediaTagHandler) workspaceMediaByID(ctx context.Context, workspaceID string, ids []string) (map[string]models.MediaAttachment, error) {
	ids = uniqueMediaTagStrings(ids)
	result := make(map[string]models.MediaAttachment, len(ids))
	if len(ids) == 0 {
		return result, nil
	}
	var media []models.MediaAttachment
	if err := h.db.NewSelect().Model(&media).
		Where("workspace_id = ? AND id IN (?)", workspaceID, bun.List(ids)).
		Scan(ctx); err != nil {
		return nil, huma.Error500InternalServerError("failed to validate media")
	}
	if len(media) != len(ids) {
		return nil, huma.Error400BadRequest("every media item must belong to the workspace")
	}
	for _, item := range media {
		result[item.ID] = item
	}
	return result, nil
}

func tagResponse(tag models.MediaTag, itemCount int) MediaTagResponse {
	return MediaTagResponse{
		ID:          tag.ID,
		WorkspaceID: tag.WorkspaceID,
		Name:        tag.Name,
		ItemCount:   itemCount,
		CreatedAt:   tag.CreatedAt.UTC().Format(time.RFC3339),
	}
}

func (h *MediaTagHandler) requireAccess(ctx context.Context, workspaceID string, edit bool) (bool, error) {
	userID := middleware.GetUserID(ctx)
	readAllowed, err := workspaceReadAllowed(ctx, h.db, workspaceID, userID)
	if err != nil {
		return false, huma.Error500InternalServerError(errValidateWorkspaceAccess)
	}
	if !readAllowed {
		return false, huma.Error403Forbidden(errWorkspaceAccessDenied)
	}
	canEdit, err := workspaceEditAllowed(ctx, h.db, workspaceID, userID)
	if err != nil {
		return false, huma.Error500InternalServerError(errValidateWorkspaceAccess)
	}
	if edit && !canEdit {
		return false, huma.Error403Forbidden("workspace is read-only for this user")
	}
	return canEdit, nil
}

func uniqueMediaTagStrings(values []string) []string {
	set := make(map[string]struct{}, len(values))
	for _, value := range values {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			set[trimmed] = struct{}{}
		}
	}
	result := make([]string, 0, len(set))
	for value := range set {
		result = append(result, value)
	}
	sort.Strings(result)
	return result
}
