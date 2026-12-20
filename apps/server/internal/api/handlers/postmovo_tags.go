package handlers

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/api/middleware"
	"github.com/openpost/backend/internal/database"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/postmovoplans"
	"github.com/openpost/backend/internal/services/workspaceaccess"
)

// PostMovo, as Buffer: workspace tags with a colour, put on posts and on
// ideas (Scratchpad items). Everyone who can read the workspace sees them;
// editors manage and assign them.

const tagContentTags = "Tags"

// TagsHandler serves tags and their assignments.
type TagsHandler struct {
	db   *bun.DB
	auth middleware.Authenticator
	// plans is set on an instance with plans; it caps how many tags there are.
	plans *postmovoplans.Service
}

func NewTagsHandler(db *bun.DB, auth middleware.Authenticator) *TagsHandler {
	return &TagsHandler{db: db, auth: auth}
}

// TagSummary is a tag with how many posts and ideas carry it.
type TagSummary struct {
	ID        string `json:"id" bun:"id"`
	Name      string `json:"name" bun:"name"`
	Color     string `json:"color" bun:"color" enum:"blue,green,pink,amber,violet,teal,red,gray"`
	PostCount int    `json:"post_count" bun:"post_count"`
	IdeaCount int    `json:"idea_count" bun:"idea_count"`
}

type TagListOutput struct {
	Body struct {
		Tags []TagSummary `json:"tags"`
	}
}

type TagOutput struct {
	Body models.ContentTag
}

// TagAssignments lists every tagged post and idea in a workspace.
type TagAssignments struct {
	Publications []models.PublicationTag `json:"publications"`
	Ideas        []models.IdeaTag        `json:"ideas"`
}

type TagAssignmentsOutput struct {
	Body TagAssignments
}

type TagWorkspaceInput struct {
	WorkspaceID string `query:"workspace_id" required:"true" doc:"Workspace ID"`
}

type tagFields struct {
	WorkspaceID string `json:"workspace_id" minLength:"1"`
	Name        string `json:"name" minLength:"1" maxLength:"50"`
	Color       string `json:"color" enum:"blue,green,pink,amber,violet,teal,red,gray"`
}

type CreateTagInput struct {
	Body tagFields
}

type UpdateTagInput struct {
	ID   string `path:"id"`
	Body tagFields
}

type DeleteTagInput struct {
	ID          string `path:"id"`
	WorkspaceID string `query:"workspace_id" required:"true"`
}

type SetTagsInput struct {
	ID   string `path:"id"`
	Body struct {
		WorkspaceID string   `json:"workspace_id" minLength:"1"`
		TagIDs      []string `json:"tag_ids" maxItems:"50" doc:"Every tag it carries; tags not listed come off"`
	}
}

func (h *TagsHandler) RegisterRoutes(api huma.API) {
	op := func(id, method, path, summary string) huma.Operation {
		return huma.Operation{
			OperationID: id, Method: method, Path: "/tags" + path, Summary: summary,
			Tags:        []string{tagContentTags},
			Middlewares: huma.Middlewares{middleware.AuthMiddleware(api, h.auth)},
			Errors:      []int{400, 403, 404, 409},
		}
	}

	huma.Register(api, op("list-tags", http.MethodGet, "", "List the workspace's tags with their post and idea counts"), h.listTags)
	huma.Register(api, op("create-tag", http.MethodPost, "", "Create a tag"), h.createTag)
	huma.Register(api, op("update-tag", http.MethodPatch, "/{id}", "Rename or recolour a tag"), h.updateTag)
	huma.Register(api, op("delete-tag", http.MethodDelete, "/{id}", "Delete a tag and take it off every post and idea"), h.deleteTag)
	huma.Register(api, op("list-tag-assignments", http.MethodGet, "/assignments", "List which posts and ideas carry which tags"), h.listTagAssignments)
	huma.Register(api, op("set-publication-tags", http.MethodPut, "/publications/{id}", "Set the tags a post carries"), h.setPublicationTags)
	huma.Register(api, op("set-idea-tags", http.MethodPut, "/ideas/{id}", "Set the tags an idea carries"), h.setIdeaTags)
}

func (h *TagsHandler) listTags(ctx context.Context, input *TagWorkspaceInput) (*TagListOutput, error) {
	if err := h.require(ctx, input.WorkspaceID, workspaceaccess.LevelRead); err != nil {
		return nil, err
	}
	out := &TagListOutput{}
	out.Body.Tags = []TagSummary{}
	err := h.db.NewSelect().TableExpr("content_tags AS t").
		ColumnExpr("t.id, t.name, t.color").
		ColumnExpr("(SELECT count(*) FROM publication_tags p WHERE p.tag_id = t.id) AS post_count").
		ColumnExpr("(SELECT count(*) FROM idea_tags i WHERE i.tag_id = t.id) AS idea_count").
		Where("t.workspace_id = ?", input.WorkspaceID).
		OrderExpr("lower(t.name), t.id").Scan(ctx, &out.Body.Tags)
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to load tags")
	}
	return out, nil
}

func (h *TagsHandler) createTag(ctx context.Context, input *CreateTagInput) (*TagOutput, error) {
	body := input.Body
	if err := h.require(ctx, body.WorkspaceID, workspaceaccess.LevelEdit); err != nil {
		return nil, err
	}
	name, err := tagName(body.Name)
	if err != nil {
		return nil, err
	}
	if h.plans != nil {
		if err := planCountError(h.plans.CheckTags(ctx, body.WorkspaceID)); err != nil {
			return nil, err
		}
	}
	tag := models.ContentTag{ID: uuid.NewString(), WorkspaceID: body.WorkspaceID, Name: name, NormalizedName: normalizeTagName(name), Color: body.Color}
	if _, err := h.db.NewInsert().Model(&tag).Returning("created_at").Exec(ctx); err != nil {
		return nil, tagWriteError(err, "failed to create the tag")
	}
	return &TagOutput{Body: tag}, nil
}

func (h *TagsHandler) updateTag(ctx context.Context, input *UpdateTagInput) (*TagOutput, error) {
	body := input.Body
	if err := h.require(ctx, body.WorkspaceID, workspaceaccess.LevelEdit); err != nil {
		return nil, err
	}
	name, err := tagName(body.Name)
	if err != nil {
		return nil, err
	}
	var tag models.ContentTag
	err = h.db.NewUpdate().Model(&tag).
		Set("name = ?, normalized_name = ?, color = ?", name, normalizeTagName(name), body.Color).
		Where("id = ? AND workspace_id = ?", input.ID, body.WorkspaceID).
		Returning("*").Scan(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, huma.Error404NotFound("tag not found")
	}
	if err != nil {
		return nil, tagWriteError(err, "failed to update the tag")
	}
	return &TagOutput{Body: tag}, nil
}

func (h *TagsHandler) deleteTag(ctx context.Context, input *DeleteTagInput) (*struct{}, error) {
	if err := h.require(ctx, input.WorkspaceID, workspaceaccess.LevelEdit); err != nil {
		return nil, err
	}
	res, err := h.db.NewDelete().Model((*models.ContentTag)(nil)).
		Where("id = ? AND workspace_id = ?", input.ID, input.WorkspaceID).Exec(ctx)
	if err != nil {
		return nil, huma.Error500InternalServerError("failed to delete the tag")
	}
	if rows, _ := res.RowsAffected(); rows == 0 {
		return nil, huma.Error404NotFound("tag not found")
	}
	return nil, nil
}

func (h *TagsHandler) listTagAssignments(ctx context.Context, input *TagWorkspaceInput) (*TagAssignmentsOutput, error) {
	if err := h.require(ctx, input.WorkspaceID, workspaceaccess.LevelRead); err != nil {
		return nil, err
	}
	out := &TagAssignmentsOutput{Body: TagAssignments{Publications: []models.PublicationTag{}, Ideas: []models.IdeaTag{}}}
	if err := h.db.NewSelect().Model(&out.Body.Publications).Where("workspace_id = ?", input.WorkspaceID).
		Order("publication_id", "tag_id").Scan(ctx); err != nil {
		return nil, huma.Error500InternalServerError("failed to load tags")
	}
	if err := h.db.NewSelect().Model(&out.Body.Ideas).Where("workspace_id = ?", input.WorkspaceID).
		Order("item_id", "tag_id").Scan(ctx); err != nil {
		return nil, huma.Error500InternalServerError("failed to load tags")
	}
	return out, nil
}

func (h *TagsHandler) setPublicationTags(ctx context.Context, input *SetTagsInput) (*TagAssignmentsOutput, error) {
	return h.set(ctx, input, "publications", (*models.PublicationTag)(nil), "publication_id",
		func(tagID string) any {
			return &models.PublicationTag{PublicationID: input.ID, TagID: tagID, WorkspaceID: input.Body.WorkspaceID}
		})
}

func (h *TagsHandler) setIdeaTags(ctx context.Context, input *SetTagsInput) (*TagAssignmentsOutput, error) {
	return h.set(ctx, input, "scratchpad_items", (*models.IdeaTag)(nil), "item_id",
		func(tagID string) any {
			return &models.IdeaTag{ItemID: input.ID, TagID: tagID, WorkspaceID: input.Body.WorkspaceID}
		})
}

// set replaces the tags one post or idea carries, after checking it and every
// tag belong to the workspace. It answers with that item's assignments.
func (h *TagsHandler) set(ctx context.Context, input *SetTagsInput, ownerTable string, model any, ownerColumn string, row func(string) any) (*TagAssignmentsOutput, error) {
	body := input.Body
	if err := h.require(ctx, body.WorkspaceID, workspaceaccess.LevelEdit); err != nil {
		return nil, err
	}
	if len(body.TagIDs) > 0 && !uniqueIDs(body.TagIDs) {
		return nil, huma.Error400BadRequest("tag_ids must not repeat")
	}
	err := h.db.RunInTx(ctx, &sql.TxOptions{}, func(ctx context.Context, tx bun.Tx) error {
		if err := checkTagOwner(ctx, tx, ownerTable, input.ID, body.WorkspaceID, body.TagIDs); err != nil {
			return err
		}
		if _, err := tx.NewDelete().Model(model).
			Where("? = ? AND workspace_id = ?", bun.Ident(ownerColumn), input.ID, body.WorkspaceID).Exec(ctx); err != nil {
			return err
		}
		for _, tagID := range body.TagIDs {
			if _, err := tx.NewInsert().Model(row(tagID)).Exec(ctx); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, postmovoError(err, "failed to save the tags")
	}
	out := &TagAssignmentsOutput{Body: TagAssignments{Publications: []models.PublicationTag{}, Ideas: []models.IdeaTag{}}}
	if ownerTable == "publications" {
		for _, tagID := range body.TagIDs {
			out.Body.Publications = append(out.Body.Publications, models.PublicationTag{PublicationID: input.ID, TagID: tagID})
		}
	} else {
		for _, tagID := range body.TagIDs {
			out.Body.Ideas = append(out.Body.Ideas, models.IdeaTag{ItemID: input.ID, TagID: tagID})
		}
	}
	return out, nil
}

// checkTagOwner answers 404 unless the post or idea and every tag belong to
// the workspace.
func checkTagOwner(ctx context.Context, tx bun.Tx, ownerTable, id, workspaceID string, tagIDs []string) error {
	exists, err := tx.NewSelect().Table(ownerTable).
		Where("id = ? AND workspace_id = ?", id, workspaceID).Exists(ctx)
	if err != nil {
		return err
	}
	if !exists {
		return huma.Error404NotFound("not found in this workspace")
	}
	if len(tagIDs) == 0 {
		return nil
	}
	count, err := tx.NewSelect().Model((*models.ContentTag)(nil)).
		Where("workspace_id = ? AND id IN (?)", workspaceID, bun.List(tagIDs)).Count(ctx)
	if err != nil {
		return err
	}
	if count != int64(len(tagIDs)) {
		return huma.Error404NotFound("a tag was not found")
	}
	return nil
}

func (h *TagsHandler) require(ctx context.Context, workspaceID string, level workspaceaccess.Level) error {
	return requireWorkspaceLevel(ctx, h.db, workspaceID, middleware.GetUserID(ctx), level)
}

func tagName(raw string) (string, error) {
	name := strings.Join(strings.Fields(raw), " ")
	if name == "" || utf8.RuneCountInString(name) > 50 {
		return "", huma.Error400BadRequest("name must be 1 to 50 characters")
	}
	return name, nil
}

func normalizeTagName(name string) string {
	return strings.ToLower(name)
}

func tagWriteError(err error, fallback string) error {
	if database.IsUniqueViolation(err) {
		return huma.Error409Conflict("a tag with this name already exists")
	}
	return huma.Error500InternalServerError(fallback)
}
