package handlers

import (
	"context"
	"fmt"

	"github.com/danielgtaylor/huma/v2"

	"github.com/openpost/backend/internal/models"
)

const (
	mcpToolListTags       = "list_tags"
	mcpToolSaveTag        = "save_tag"
	mcpToolDeleteTag      = "delete_tag"
	mcpToolSetTags        = "set_tags"
	mcpToolListTemplates  = "list_post_templates"
	mcpToolSaveTemplate   = "save_post_template"
	mcpToolDeleteTemplate = "delete_post_template"
	mcpToolIdeaBoard      = "get_idea_board"
	mcpToolPlaceIdeas     = "place_ideas"
	mcpToolSaveColumn     = "save_idea_column"
	mcpToolDeleteColumn   = "delete_idea_column"
)

func (h *MCPHandler) tagsHandler() *TagsHandler {
	return NewTagsHandler(h.db, nil).WithPlans(h.entitlement)
}

func (h *MCPHandler) templatesHandler() *PostTemplatesHandler {
	return NewPostTemplatesHandler(h.db, nil)
}

func (h *MCPHandler) ideaBoardHandler() *IdeaBoardHandler {
	return NewIdeaBoardHandler(h.db, nil)
}

type mcpTagList struct {
	Tags     []TagSummary `json:"tags"`
	Assigned []string     `json:"assigned,omitempty" doc:"IDs of the tags on the post or idea asked for"`
}

type mcpTagsSet struct {
	PostID string   `json:"post_id,omitempty"`
	ItemID string   `json:"item_id,omitempty"`
	TagIDs []string `json:"tag_ids"`
}

func mcpTagTools() []mcpPostMovoTool {
	owner := func(properties map[string]any) map[string]any {
		properties["post_id"] = mcpTextProperty("Post ID from list_posts. Do not combine with item_id.")
		properties["item_id"] = mcpTextProperty("Idea ID from list_scratchpad. Do not combine with post_id.")
		return properties
	}
	return []mcpPostMovoTool{
		{
			name: mcpToolListTags, title: "List tags", mode: mcpOperationQuery,
			description: "List the workspace's tags with how many posts and ideas carry each. Returns the tag IDs other tools take, and with post_id or item_id also which tags that post or idea carries.",
			status:      mcpToolStatus{Invoking: "Loading tags", Invoked: "Tags loaded"},
			properties:  owner(map[string]any{}),
			output:      mcpAuthoringSchema[mcpTagList],
			run:         (*MCPHandler).listMCPTags,
		},
		{
			name: mcpToolSaveTag, title: "Save tag", mode: mcpOperationExecute,
			description: "Create a tag, or rename and recolour one when tag_id is given. Names are unique in a workspace. Returns the saved tag.",
			status:      mcpToolStatus{Invoking: "Saving tag", Invoked: "Tag saved"},
			properties: map[string]any{
				"tag_id": mcpTextProperty("Tag to change. Leave out to create one."),
				"name":   map[string]any{"type": "string", "minLength": 1, "maxLength": 50},
				"color":  map[string]any{"type": "string", "enum": []string{"blue", "green", "pink", "amber", "violet", "teal", "red", "gray"}},
			},
			required: []string{"name", "color"},
			output:   mcpAuthoringSchema[models.ContentTag],
			run:      (*MCPHandler).saveMCPTag,
		},
		{
			name: mcpToolDeleteTag, title: "Delete tag", mode: mcpOperationExecute,
			description: "Delete a tag and take it off every post and idea. The posts and ideas stay. Returns the deleted ID. Needs confirm=true.",
			status:      mcpToolStatus{Invoking: "Deleting tag", Invoked: "Tag deleted"},
			properties:  map[string]any{"tag_id": mcpTextProperty("Tag ID from list_tags."), "confirm": mcpConfirmSchema("Must be true to delete the tag.")},
			required:    []string{"tag_id"},
			output:      mcpAuthoringSchema[mcpDeleted],
			run:         (*MCPHandler).deleteMCPTag,
		},
		{
			name: mcpToolSetTags, title: "Set tags", mode: mcpOperationExecute,
			description: "Set every tag a post or an idea carries. Tags left out come off, so read the present ones with list_tags first when adding one. Returns the tags it carries now.",
			status:      mcpToolStatus{Invoking: "Setting tags", Invoked: "Tags set"},
			properties:  owner(map[string]any{"tag_ids": mcpIDListProperty(50, "Every tag it should carry. An empty list takes all tags off.")}),
			required:    []string{"tag_ids"},
			output:      mcpAuthoringSchema[mcpTagsSet],
			run:         (*MCPHandler).setMCPTags,
		},
	}
}

func (h *MCPHandler) listMCPTags(ctx context.Context, args map[string]any) (any, string, error) {
	input, err := mcpToolInput[struct {
		WorkspaceID string `json:"workspace_id"`
		PostID      string `json:"post_id"`
		ItemID      string `json:"item_id"`
	}](args)
	if err != nil {
		return nil, "", err
	}
	workspace := &TagWorkspaceInput{WorkspaceID: input.WorkspaceID}
	tags, err := h.tagsHandler().listTags(ctx, workspace)
	if err != nil {
		return nil, "", err
	}
	list := mcpTagList{Tags: tags.Body.Tags}
	if input.PostID != "" || input.ItemID != "" {
		assignments, err := h.tagsHandler().listTagAssignments(ctx, workspace)
		if err != nil {
			return nil, "", err
		}
		for _, assigned := range assignments.Body.Publications {
			if assigned.PublicationID == input.PostID {
				list.Assigned = append(list.Assigned, assigned.TagID)
			}
		}
		for _, assigned := range assignments.Body.Ideas {
			if assigned.ItemID == input.ItemID {
				list.Assigned = append(list.Assigned, assigned.TagID)
			}
		}
	}
	return list, fmt.Sprintf("%d tag(s).", len(list.Tags)), nil
}

func (h *MCPHandler) saveMCPTag(ctx context.Context, args map[string]any) (any, string, error) {
	input, err := mcpToolInput[struct {
		TagID string `json:"tag_id"`
		tagFields
	}](args)
	if err != nil {
		return nil, "", err
	}
	var out *TagOutput
	if input.TagID == "" {
		out, err = h.tagsHandler().createTag(ctx, &CreateTagInput{Body: input.tagFields})
	} else {
		out, err = h.tagsHandler().updateTag(ctx, &UpdateTagInput{ID: input.TagID, Body: input.tagFields})
	}
	if err != nil {
		return nil, "", err
	}
	return out.Body, "Tag saved: " + out.Body.Name, nil
}

func (h *MCPHandler) deleteMCPTag(ctx context.Context, args map[string]any) (any, string, error) {
	input, err := mcpToolInput[struct {
		WorkspaceID string `json:"workspace_id"`
		TagID       string `json:"tag_id"`
		Confirm     bool   `json:"confirm"`
	}](args)
	if err != nil {
		return nil, "", err
	}
	if err := mcpRequireConfirmation(input.Confirm, "Deleting a tag takes it off every post and idea."); err != nil {
		return nil, "", err
	}
	if _, err := h.tagsHandler().deleteTag(ctx, &DeleteTagInput{ID: input.TagID, WorkspaceID: input.WorkspaceID}); err != nil {
		return nil, "", err
	}
	return mcpDeleted{ID: input.TagID, Deleted: true}, "Tag deleted.", nil
}

func (h *MCPHandler) setMCPTags(ctx context.Context, args map[string]any) (any, string, error) {
	input, err := mcpToolInput[struct {
		WorkspaceID string `json:"workspace_id"`
		mcpTagsSet
	}](args)
	if err != nil {
		return nil, "", err
	}
	if (input.PostID == "") == (input.ItemID == "") {
		return nil, "", huma.Error400BadRequest("Give either post_id or item_id.")
	}
	request := &SetTagsInput{ID: input.PostID + input.ItemID}
	request.Body.WorkspaceID, request.Body.TagIDs = input.WorkspaceID, input.TagIDs
	if input.PostID != "" {
		_, err = h.tagsHandler().setPublicationTags(ctx, request)
	} else {
		_, err = h.tagsHandler().setIdeaTags(ctx, request)
	}
	if err != nil {
		return nil, "", err
	}
	return input.mcpTagsSet, fmt.Sprintf("It carries %d tag(s) now.", len(input.TagIDs)), nil
}

type mcpTemplateList struct {
	Templates []models.PostTemplate `json:"templates"`
}

func mcpPostTemplateTools() []mcpPostMovoTool {
	return []mcpPostMovoTool{
		{
			name: mcpToolListTemplates, title: "List post templates", mode: mcpOperationQuery,
			description: "Read the workspace's saved post templates before writing a post that should follow a fixed structure. Returns each template's title and body; fill the body in and pass it to create_post.",
			status:      mcpToolStatus{Invoking: "Loading templates", Invoked: "Templates loaded"},
			properties:  map[string]any{},
			output:      mcpAuthoringSchema[mcpTemplateList],
			run:         (*MCPHandler).listMCPTemplates,
		},
		{
			name: mcpToolSaveTemplate, title: "Save post template", mode: mcpOperationExecute,
			description: "Save a post structure to use again, or replace one when template_id is given. Returns the saved template.",
			status:      mcpToolStatus{Invoking: "Saving template", Invoked: "Template saved"},
			properties: map[string]any{
				"template_id": mcpTextProperty("Template to replace. Leave out to create one."),
				"title":       map[string]any{"type": "string", "minLength": 1, "maxLength": 100},
				"body":        map[string]any{"type": "string", "minLength": 1, "maxLength": 5000},
			},
			required: []string{"title", "body"},
			output:   mcpAuthoringSchema[models.PostTemplate],
			run:      (*MCPHandler).saveMCPTemplate,
		},
		{
			name: mcpToolDeleteTemplate, title: "Delete post template", mode: mcpOperationExecute,
			description: "Delete a saved post template. Posts made from it stay. Returns the deleted ID. Needs confirm=true.",
			status:      mcpToolStatus{Invoking: "Deleting template", Invoked: "Template deleted"},
			properties:  map[string]any{"template_id": mcpTextProperty("Template ID from list_post_templates."), "confirm": mcpConfirmSchema("Must be true to delete the template.")},
			required:    []string{"template_id"},
			output:      mcpAuthoringSchema[mcpDeleted],
			run:         (*MCPHandler).deleteMCPTemplate,
		},
	}
}

func (h *MCPHandler) listMCPTemplates(ctx context.Context, args map[string]any) (any, string, error) {
	out, err := h.templatesHandler().listPostTemplates(ctx, &PostTemplatesWorkspaceInput{WorkspaceID: workspaceIDFromMCPArguments(args)})
	if err != nil {
		return nil, "", err
	}
	return mcpTemplateList{Templates: out.Body.Templates}, fmt.Sprintf("%d template(s).", len(out.Body.Templates)), nil
}

func (h *MCPHandler) saveMCPTemplate(ctx context.Context, args map[string]any) (any, string, error) {
	input, err := mcpToolInput[struct {
		TemplateID string `json:"template_id"`
		postTemplateFields
	}](args)
	if err != nil {
		return nil, "", err
	}
	var out *PostTemplateOutput
	if input.TemplateID == "" {
		out, err = h.templatesHandler().createPostTemplate(ctx, &CreatePostTemplateInput{Body: input.postTemplateFields})
	} else {
		out, err = h.templatesHandler().updatePostTemplate(ctx, &UpdatePostTemplateInput{ID: input.TemplateID, Body: input.postTemplateFields})
	}
	if err != nil {
		return nil, "", err
	}
	return out.Body, "Template saved: " + out.Body.Title, nil
}

func (h *MCPHandler) deleteMCPTemplate(ctx context.Context, args map[string]any) (any, string, error) {
	input, err := mcpToolInput[struct {
		WorkspaceID string `json:"workspace_id"`
		TemplateID  string `json:"template_id"`
		Confirm     bool   `json:"confirm"`
	}](args)
	if err != nil {
		return nil, "", err
	}
	if err := mcpRequireConfirmation(input.Confirm, "A deleted template cannot be brought back."); err != nil {
		return nil, "", err
	}
	if _, err := h.templatesHandler().deletePostTemplate(ctx, &DeletePostTemplateInput{ID: input.TemplateID, WorkspaceID: input.WorkspaceID}); err != nil {
		return nil, "", err
	}
	return mcpDeleted{ID: input.TemplateID, Deleted: true}, "Template deleted.", nil
}

func mcpIdeaBoardTools() []mcpPostMovoTool {
	return []mcpPostMovoTool{
		{
			name: mcpToolIdeaBoard, title: "Get ideas board", mode: mcpOperationQuery,
			description: "Read the columns of the ideas board and which ideas each holds, to see how far an idea is. Returns groups (the columns, in order) and placements; an idea without a placement is in Unassigned. The ideas themselves come from list_scratchpad. Needs edit access.",
			status:      mcpToolStatus{Invoking: "Loading ideas board", Invoked: "Ideas board loaded"},
			properties:  map[string]any{},
			output:      mcpAuthoringSchema[IdeaBoard],
			run:         (*MCPHandler).getMCPIdeaBoard,
		},
		{
			name: mcpToolPlaceIdeas, title: "Move ideas", mode: mcpOperationExecute,
			description: "Move ideas to a column of the ideas board, in the order given. Ideas the column already holds stay, after these. Returns the whole board.",
			status:      mcpToolStatus{Invoking: "Moving ideas", Invoked: "Ideas moved"},
			properties: map[string]any{
				"column_id": mcpTextProperty("Column ID (a group from get_idea_board). An empty string is Unassigned."),
				"item_ids":  mcpIDListProperty(500, "Idea IDs from list_scratchpad."),
			},
			required: []string{"column_id", "item_ids"},
			output:   mcpAuthoringSchema[IdeaBoard],
			run:      (*MCPHandler).placeMCPIdeas,
		},
		{
			name: mcpToolSaveColumn, title: "Save ideas column", mode: mcpOperationExecute,
			description: "Add a column at the end of the ideas board, or rename one when column_id is given. Returns the saved column.",
			status:      mcpToolStatus{Invoking: "Saving column", Invoked: "Column saved"},
			properties: map[string]any{
				"column_id": mcpTextProperty("Column to rename. Leave out to add one."),
				"name":      map[string]any{"type": "string", "minLength": 1, "maxLength": 100},
			},
			required: []string{"name"},
			output:   mcpAuthoringSchema[models.IdeaGroup],
			run:      (*MCPHandler).saveMCPColumn,
		},
		{
			name: mcpToolDeleteColumn, title: "Delete ideas column", mode: mcpOperationExecute,
			description: "Delete a column of the ideas board. Its ideas go to Unassigned. Returns the deleted ID. Needs confirm=true.",
			status:      mcpToolStatus{Invoking: "Deleting column", Invoked: "Column deleted"},
			properties:  map[string]any{"column_id": mcpTextProperty("Column ID from get_idea_board."), "confirm": mcpConfirmSchema("Must be true to delete the column.")},
			required:    []string{"column_id"},
			output:      mcpAuthoringSchema[mcpDeleted],
			run:         (*MCPHandler).deleteMCPColumn,
		},
	}
}

func (h *MCPHandler) getMCPIdeaBoard(ctx context.Context, args map[string]any) (any, string, error) {
	out, err := h.ideaBoardHandler().getIdeaBoard(ctx, &GetIdeaBoardInput{WorkspaceID: workspaceIDFromMCPArguments(args)})
	if err != nil {
		return nil, "", err
	}
	return out.Body, fmt.Sprintf("%d column(s).", len(out.Body.Groups)), nil
}

func (h *MCPHandler) placeMCPIdeas(ctx context.Context, args map[string]any) (any, string, error) {
	input, err := mcpToolInput[struct {
		WorkspaceID string   `json:"workspace_id"`
		ColumnID    string   `json:"column_id"`
		ItemIDs     []string `json:"item_ids"`
	}](args)
	if err != nil {
		return nil, "", err
	}
	request := &PlaceIdeasInput{}
	request.Body.WorkspaceID, request.Body.GroupID, request.Body.ItemIDs = input.WorkspaceID, input.ColumnID, input.ItemIDs
	out, err := h.ideaBoardHandler().placeIdeas(ctx, request)
	if err != nil {
		return nil, "", err
	}
	return out.Body, fmt.Sprintf("Moved %d idea(s).", len(input.ItemIDs)), nil
}

func (h *MCPHandler) saveMCPColumn(ctx context.Context, args map[string]any) (any, string, error) {
	input, err := mcpToolInput[struct {
		WorkspaceID string `json:"workspace_id"`
		ColumnID    string `json:"column_id"`
		Name        string `json:"name"`
	}](args)
	if err != nil {
		return nil, "", err
	}
	var out *IdeaGroupOutput
	if input.ColumnID == "" {
		request := &CreateIdeaGroupInput{}
		request.Body.WorkspaceID, request.Body.Name = input.WorkspaceID, input.Name
		out, err = h.ideaBoardHandler().createIdeaGroup(ctx, request)
	} else {
		request := &UpdateIdeaGroupInput{ID: input.ColumnID}
		request.Body.WorkspaceID, request.Body.Name = input.WorkspaceID, input.Name
		out, err = h.ideaBoardHandler().updateIdeaGroup(ctx, request)
	}
	if err != nil {
		return nil, "", err
	}
	return out.Body, "Column saved: " + out.Body.Name, nil
}

func (h *MCPHandler) deleteMCPColumn(ctx context.Context, args map[string]any) (any, string, error) {
	input, err := mcpToolInput[struct {
		WorkspaceID string `json:"workspace_id"`
		ColumnID    string `json:"column_id"`
		Confirm     bool   `json:"confirm"`
	}](args)
	if err != nil {
		return nil, "", err
	}
	if err := mcpRequireConfirmation(input.Confirm, "Deleting a column moves its ideas to Unassigned."); err != nil {
		return nil, "", err
	}
	if _, err := h.ideaBoardHandler().deleteIdeaGroup(ctx, &DeleteIdeaGroupInput{ID: input.ColumnID, WorkspaceID: input.WorkspaceID}); err != nil {
		return nil, "", err
	}
	return mcpDeleted{ID: input.ColumnID, Deleted: true}, "Column deleted.", nil
}
