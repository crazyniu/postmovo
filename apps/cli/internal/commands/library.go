package commands

import (
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/openpost/cli/internal/api"
	"github.com/openpost/cli/internal/config"
)

// workspaceItemPath reads and writes one item that belongs to a workspace.
func workspaceItemPath(collection, id string) string {
	return "/" + collection + "/" + url.PathEscape(id)
}

// newWorkspaceDeleteCmd deletes one item whose address needs the workspace.
func newWorkspaceDeleteCmd(use, short, noun, collection string, resolve func(*cobra.Command, *api.Client, string, string) (string, error)) *cobra.Command {
	return &cobra.Command{
		Use: use, Short: short, Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, client, workspaceID, err := workspaceRuntime(cmd)
			if err != nil {
				return err
			}
			id := args[0]
			if resolve != nil {
				if id, err = resolve(cmd, client, workspaceID, id); err != nil {
					return err
				}
			}
			ok, err := confirmMutation(cfg, fmt.Sprintf("Delete %s %s?", noun, args[0]))
			if err != nil {
				return err
			}
			if !ok {
				printerFrom(cfg).Printf("Canceled.")
				return nil
			}
			path := "/api/v1" + workspaceItemPath(collection, id) + "?" + url.Values{"workspace_id": {workspaceID}}.Encode()
			if err := client.DeleteJSON(cmd.Context(), path, nil); err != nil {
				return err
			}
			return printerFrom(cfg).Resultf(map[string]string{"id": id, "status": "deleted"}, "Deleted %s %s.", noun, args[0])
		},
	}
}

type contentTag struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Color     string `json:"color"`
	PostCount int    `json:"post_count"`
	IdeaCount int    `json:"idea_count"`
}

type tagList struct {
	Tags []contentTag `json:"tags"`
}

func newTagCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "tag", Short: "Manage tags and put them on posts and ideas"}
	cmd.AddCommand(newTagListCmd(), newTagSaveCmd(false), newTagSaveCmd(true),
		newWorkspaceDeleteCmd("delete <tag>", "Delete a tag and take it off every post and idea", "tag", "tags", resolveTag), newTagSetCmd())
	return cmd
}

func newTagListCmd() *cobra.Command {
	return &cobra.Command{
		Use: "list", Short: "List tags", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, client, workspaceID, err := workspaceRuntime(cmd)
			if err != nil {
				return err
			}
			raw, list, err := api.Call[tagList](cmd.Context(), client, http.MethodGet, "/tags", url.Values{"workspace_id": {workspaceID}}, nil)
			if err != nil {
				return err
			}
			rows := make([][]string, len(list.Tags))
			for i, tag := range list.Tags {
				rows[i] = []string{tag.ID, tag.Name, tag.Color, strconv.Itoa(tag.PostCount), strconv.Itoa(tag.IdeaCount)}
			}
			return printerFrom(cfg).ResultTable(raw, []string{"ID", "NAME", "COLOR", "POSTS", "IDEAS"}, rows)
		},
	}
}

func newTagSaveCmd(update bool) *cobra.Command {
	var name, color string
	cmd := &cobra.Command{Use: "create <name>", Short: "Create a tag", Args: cobra.ExactArgs(1)}
	if update {
		cmd.Use, cmd.Short = "update <tag>", "Rename or recolor a tag"
		cmd.Flags().StringVar(&name, "name", "", "new name")
	}
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		cfg, client, workspaceID, err := workspaceRuntime(cmd)
		if err != nil {
			return err
		}
		method, path, tag := http.MethodPost, "/tags", contentTag{Name: args[0], Color: "blue"}
		if update {
			if !anyChanged(cmd, "name", "color") {
				return fmt.Errorf("pass --name or --color")
			}
			current, err := findTag(cmd, client, workspaceID, args[0])
			if err != nil {
				return err
			}
			method, path, tag = http.MethodPatch, workspaceItemPath("tags", current.ID), *current
			if cmd.Flags().Changed("name") {
				tag.Name = name
			}
		}
		if color != "" {
			tag.Color = color
		}
		raw, saved, err := api.Call[contentTag](cmd.Context(), client, method, path, nil, map[string]string{"workspace_id": workspaceID, "name": tag.Name, "color": tag.Color})
		if err != nil {
			return err
		}
		return printerFrom(cfg).ResultTable(raw, []string{"ID", "NAME", "COLOR"}, [][]string{{saved.ID, saved.Name, saved.Color}})
	}
	cmd.Flags().StringVar(&color, "color", "", "blue, green, pink, amber, violet, teal, red or gray")
	return cmd
}

func newTagSetCmd() *cobra.Command {
	var postID, ideaID string
	cmd := &cobra.Command{
		Use: "set [tag...]", Short: "Set every tag a post or an idea carries",
		Long: "Set every tag a post or an idea carries, by name or ID. Tags you leave out come off. Without any tag, all of them come off.",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, client, workspaceID, err := workspaceRuntime(cmd)
			if err != nil {
				return err
			}
			tagIDs, err := resolveTags(cmd, client, workspaceID, args)
			if err != nil {
				return err
			}
			owner, id := "publications", postID
			if ideaID != "" {
				owner, id = "ideas", ideaID
			}
			if err := setTags(cmd, client, workspaceID, owner, id, tagIDs); err != nil {
				return err
			}
			return printerFrom(cfg).Resultf(map[string]any{"id": id, "tag_ids": tagIDs}, "%s carries %d tag(s) now.", id, len(tagIDs))
		},
	}
	cmd.Flags().StringVar(&postID, "post-id", "", "post to tag")
	cmd.Flags().StringVar(&ideaID, "idea-id", "", "idea to tag")
	cmd.MarkFlagsOneRequired("post-id", "idea-id")
	cmd.MarkFlagsMutuallyExclusive("post-id", "idea-id")
	return cmd
}

func setTags(cmd *cobra.Command, client *api.Client, workspaceID, owner, id string, tagIDs []string) error {
	_, _, err := api.Call[struct{}](cmd.Context(), client, http.MethodPut, "/tags/"+owner+"/"+url.PathEscape(id), nil, map[string]any{"workspace_id": workspaceID, "tag_ids": tagIDs})
	return err
}

func listTags(cmd *cobra.Command, client *api.Client, workspaceID string) ([]contentTag, error) {
	_, list, err := api.Call[tagList](cmd.Context(), client, http.MethodGet, "/tags", url.Values{"workspace_id": {workspaceID}}, nil)
	if err != nil {
		return nil, err
	}
	return list.Tags, nil
}

func matchTag(tags []contentTag, selector string) (*contentTag, error) {
	i := slices.IndexFunc(tags, func(tag contentTag) bool { return tag.ID == selector })
	if i < 0 {
		i = slices.IndexFunc(tags, func(tag contentTag) bool { return strings.EqualFold(tag.Name, selector) })
	}
	if i < 0 {
		return nil, fmt.Errorf("tag %q not found; see `postmovo tag list`", selector)
	}
	return &tags[i], nil
}

func findTag(cmd *cobra.Command, client *api.Client, workspaceID, selector string) (*contentTag, error) {
	tags, err := listTags(cmd, client, workspaceID)
	if err != nil {
		return nil, err
	}
	return matchTag(tags, selector)
}

func resolveTag(cmd *cobra.Command, client *api.Client, workspaceID, selector string) (string, error) {
	tag, err := findTag(cmd, client, workspaceID, selector)
	if err != nil {
		return "", err
	}
	return tag.ID, nil
}

func resolveTags(cmd *cobra.Command, client *api.Client, workspaceID string, selectors []string) ([]string, error) {
	ids := []string{}
	if len(selectors) == 0 {
		return ids, nil
	}
	tags, err := listTags(cmd, client, workspaceID)
	if err != nil {
		return nil, err
	}
	for _, selector := range selectors {
		tag, err := matchTag(tags, selector)
		if err != nil {
			return nil, err
		}
		if !slices.Contains(ids, tag.ID) {
			ids = append(ids, tag.ID)
		}
	}
	return ids, nil
}

type postTemplate struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Body  string `json:"body"`
}

type templateList struct {
	Templates []postTemplate `json:"templates"`
}

func newTemplateCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "template", Short: "Manage saved post templates"}
	cmd.AddCommand(newTemplateListCmd(), newTemplateViewCmd(), newTemplateSaveCmd(false), newTemplateSaveCmd(true),
		newWorkspaceDeleteCmd("delete <template-id>", "Delete a template; posts made from it stay", "template", "post-templates", nil))
	return cmd
}

func newTemplateListCmd() *cobra.Command {
	return &cobra.Command{
		Use: "list", Short: "List templates", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, client, workspaceID, err := workspaceRuntime(cmd)
			if err != nil {
				return err
			}
			raw, list, err := api.Call[templateList](cmd.Context(), client, http.MethodGet, "/post-templates", url.Values{"workspace_id": {workspaceID}}, nil)
			if err != nil {
				return err
			}
			rows := make([][]string, len(list.Templates))
			for i, template := range list.Templates {
				rows[i] = []string{template.ID, template.Title, preview(template.Body, 60)}
			}
			return printerFrom(cfg).ResultTable(raw, []string{"ID", "TITLE", "TEXT"}, rows)
		},
	}
}

func findTemplate(cmd *cobra.Command, client *api.Client, workspaceID, id string) (*postTemplate, error) {
	_, list, err := api.Call[templateList](cmd.Context(), client, http.MethodGet, "/post-templates", url.Values{"workspace_id": {workspaceID}}, nil)
	if err != nil {
		return nil, err
	}
	for i := range list.Templates {
		if list.Templates[i].ID == id {
			return &list.Templates[i], nil
		}
	}
	return nil, fmt.Errorf("template %s not found", id)
}

func newTemplateViewCmd() *cobra.Command {
	return &cobra.Command{
		Use: "view <template-id>", Short: "Print a template's text", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, client, workspaceID, err := workspaceRuntime(cmd)
			if err != nil {
				return err
			}
			template, err := findTemplate(cmd, client, workspaceID, args[0])
			if err != nil {
				return err
			}
			return printerFrom(cfg).Resultf(template, "%s", template.Body)
		},
	}
}

func newTemplateSaveCmd(update bool) *cobra.Command {
	var title, content, file string
	cmd := &cobra.Command{Use: "create", Short: "Save a template", Args: cobra.NoArgs}
	if update {
		cmd.Use, cmd.Short, cmd.Args = "update <template-id>", "Change a template", cobra.ExactArgs(1)
	}
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		if update && !anyChanged(cmd, "title", "content", "file") {
			return fmt.Errorf("pass --title, --content or --file")
		}
		body, err := contentFromFlags(content, file)
		if err != nil {
			return err
		}
		cfg, client, workspaceID, err := workspaceRuntime(cmd)
		if err != nil {
			return err
		}
		method, path, template := http.MethodPost, "/post-templates", postTemplate{}
		if update {
			current, err := findTemplate(cmd, client, workspaceID, args[0])
			if err != nil {
				return err
			}
			method, path, template = http.MethodPatch, workspaceItemPath("post-templates", current.ID), *current
		}
		if cmd.Flags().Changed("title") {
			template.Title = title
		}
		if anyChanged(cmd, "content", "file") {
			template.Body = body
		}
		if strings.TrimSpace(template.Title) == "" || strings.TrimSpace(template.Body) == "" {
			return fmt.Errorf("--title and --content or --file are required")
		}
		raw, saved, err := api.Call[postTemplate](cmd.Context(), client, method, path, nil, map[string]string{"workspace_id": workspaceID, "title": template.Title, "body": template.Body})
		if err != nil {
			return err
		}
		return printerFrom(cfg).Resultf(raw, "%s\t%s", saved.ID, saved.Title)
	}
	cmd.Flags().StringVar(&title, "title", "", "template name")
	cmd.Flags().StringVar(&content, "content", "", "template text")
	cmd.Flags().StringVar(&file, "file", "", "read the text from a file or '-' for stdin")
	cmd.MarkFlagsMutuallyExclusive("content", "file")
	return cmd
}

type idea struct {
	ID            string   `json:"id"`
	Revision      int      `json:"revision"`
	Text          string   `json:"text"`
	DraftText     string   `json:"draft_text"`
	PublicationID string   `json:"publication_id"`
	MediaIDs      []string `json:"media_ids"`
}

type ideaBoard struct {
	Groups []struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	} `json:"groups"`
	Placements []struct {
		GroupID string `json:"group_id"`
		ItemID  string `json:"item_id"`
	} `json:"placements"`
}

const unassignedColumn = "Unassigned"

func readIdeaBoard(cmd *cobra.Command, client *api.Client, workspaceID string) (any, *ideaBoard, error) {
	return api.Call[ideaBoard](cmd.Context(), client, http.MethodGet, "/idea-board", url.Values{"workspace_id": {workspaceID}}, nil)
}

func (board *ideaBoard) column(selector string) (string, error) {
	if strings.EqualFold(selector, unassignedColumn) {
		return "", nil
	}
	for _, group := range board.Groups {
		if group.ID == selector || strings.EqualFold(group.Name, selector) {
			return group.ID, nil
		}
	}
	return "", fmt.Errorf("column %q not found; see `postmovo idea column list`", selector)
}

func resolveColumn(cmd *cobra.Command, client *api.Client, workspaceID, selector string) (string, error) {
	_, board, err := readIdeaBoard(cmd, client, workspaceID)
	if err != nil {
		return "", err
	}
	id, err := board.column(selector)
	if err == nil && id == "" {
		return "", fmt.Errorf("%s is not a column that can be changed", unassignedColumn)
	}
	return id, err
}

func placeIdeas(cmd *cobra.Command, client *api.Client, workspaceID, columnID string, ideaIDs []string) error {
	_, _, err := api.Call[struct{}](cmd.Context(), client, http.MethodPost, "/idea-board/place", nil, map[string]any{"workspace_id": workspaceID, "group_id": columnID, "item_ids": ideaIDs})
	return err
}

func newIdeaCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "idea", Short: "Collect ideas, move them on the board and turn them into drafts"}
	cmd.AddCommand(newIdeaListCmd(), newIdeaViewCmd(), newIdeaCreateCmd(), newIdeaUpdateCmd(), newIdeaMoveCmd(), newIdeaDraftCmd(), newIdeaDeleteCmd(), newIdeaColumnCmd())
	return cmd
}

func newIdeaListCmd() *cobra.Command {
	var search, column string
	var limit, offset int
	cmd := &cobra.Command{
		Use: "list", Short: "List ideas with their column", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if limit < 1 || limit > 200 || offset < 0 {
				return fmt.Errorf("--limit must be from 1 to 200 and --offset cannot be negative")
			}
			cfg, client, workspaceID, err := workspaceRuntime(cmd)
			if err != nil {
				return err
			}
			_, board, err := readIdeaBoard(cmd, client, workspaceID)
			if err != nil {
				return err
			}
			columnID := ""
			if column != "" {
				if columnID, err = board.column(column); err != nil {
					return err
				}
			}
			ctx, size := listPages(cmd, limit)
			query := url.Values{"workspace_id": {workspaceID}, "limit": {strconv.Itoa(size)}, "offset": {strconv.Itoa(offset)}}
			if search != "" {
				query.Set("search", search)
			}
			_, page, err := api.Call[struct {
				Items []map[string]any `json:"items"`
				Total int              `json:"total"`
			}](ctx, client, http.MethodGet, "/scratchpad", query, nil)
			if err != nil {
				return err
			}
			names, placed := map[string]string{"": unassignedColumn}, map[string]string{}
			for _, group := range board.Groups {
				names[group.ID] = group.Name
			}
			for _, placement := range board.Placements {
				placed[placement.ItemID] = placement.GroupID
			}
			items := []map[string]any{}
			for _, item := range page.Items {
				id, _ := item["id"].(string)
				if column != "" && placed[id] != columnID {
					continue
				}
				item["column_id"], item["column"] = placed[id], names[placed[id]]
				items = append(items, item)
			}
			if err := printList(cfg, items, []string{"ID", "COLUMN", "POST", "IDEA"}, "No ideas found.", func(item map[string]any) []string {
				text := func(name string) string { value, _ := item[name].(string); return value }
				return []string{text("id"), text("column"), emptyDash(text("publication_id")), preview(firstNonEmpty(text("text"), text("draft_text"), text("source_excerpt"), text("source_url")), 70)}
			}); err != nil {
				return err
			}
			if !cfg.AsJSON && offset+len(page.Items) < page.Total {
				printerFrom(cfg).Printf("%d ideas in all. Next page: --offset %d", page.Total, offset+len(page.Items))
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&search, "search", "", "match the text")
	cmd.Flags().StringVar(&column, "column", "", "only this column of the ideas read, by name or ID; Unassigned for none")
	cmd.Flags().IntVar(&limit, "limit", 50, "page size, from 1 to 200")
	cmd.Flags().IntVar(&offset, "offset", 0, "ideas to skip")
	addAllPagesFlag(cmd)
	return cmd
}

func newIdeaCreateCmd() *cobra.Command {
	var content, file, column, tags string
	cmd := &cobra.Command{
		Use: "create <title>", Short: "Save an idea", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			draft, err := contentFromFlags(content, file)
			if err != nil {
				return err
			}
			cfg, client, workspaceID, err := workspaceRuntime(cmd)
			if err != nil {
				return err
			}
			tagIDs, err := resolveTags(cmd, client, workspaceID, splitCSV(tags))
			if err != nil {
				return err
			}
			columnID := ""
			if column != "" {
				if columnID, err = resolveColumn(cmd, client, workspaceID, column); err != nil {
					return err
				}
			}
			raw, saved, err := api.Call[idea](cmd.Context(), client, http.MethodPost, "/scratchpad", nil, map[string]string{"workspace_id": workspaceID, "text": args[0], "draft_text": draft})
			if err != nil {
				return err
			}
			if columnID != "" {
				if err := placeIdeas(cmd, client, workspaceID, columnID, []string{saved.ID}); err != nil {
					return fmt.Errorf("idea %s was saved, but not moved to %s: %w", saved.ID, column, err)
				}
			}
			if len(tagIDs) > 0 {
				if err := setTags(cmd, client, workspaceID, "ideas", saved.ID, tagIDs); err != nil {
					return fmt.Errorf("idea %s was saved, but not tagged: %w", saved.ID, err)
				}
			}
			return printerFrom(cfg).Resultf(raw, "Saved idea %s.", saved.ID)
		},
	}
	cmd.Flags().StringVar(&content, "content", "", "text a draft post starts with")
	cmd.Flags().StringVar(&file, "file", "", "read that text from a file or '-' for stdin")
	cmd.Flags().StringVar(&column, "column", "", "column name or ID; Unassigned when omitted")
	cmd.Flags().StringVar(&tags, "tags", "", "comma-separated tag names or IDs")
	cmd.MarkFlagsMutuallyExclusive("content", "file")
	return cmd
}

func newIdeaMoveCmd() *cobra.Command {
	var column string
	cmd := &cobra.Command{
		Use: "move <idea-id>...", Short: "Move ideas to a column, in the order given", Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, client, workspaceID, err := workspaceRuntime(cmd)
			if err != nil {
				return err
			}
			_, board, err := readIdeaBoard(cmd, client, workspaceID)
			if err != nil {
				return err
			}
			columnID, err := board.column(column)
			if err != nil {
				return err
			}
			if err := placeIdeas(cmd, client, workspaceID, columnID, args); err != nil {
				return err
			}
			return printerFrom(cfg).Resultf(map[string]any{"column_id": columnID, "item_ids": args}, "Moved %d idea(s) to %s.", len(args), column)
		},
	}
	cmd.Flags().StringVar(&column, "column", "", "column name or ID; Unassigned takes them off the board")
	_ = cmd.MarkFlagRequired("column")
	return cmd
}

func readIdea(cmd *cobra.Command, client *api.Client, workspaceID, id string) (*idea, error) {
	_, item, err := api.Call[idea](cmd.Context(), client, http.MethodGet, workspaceItemPath("scratchpad", id), url.Values{"workspace_id": {workspaceID}}, nil)
	return item, err
}

func newIdeaViewCmd() *cobra.Command {
	return &cobra.Command{
		Use: "view <idea-id>", Short: "Show an idea with its draft text", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, client, workspaceID, err := workspaceRuntime(cmd)
			if err != nil {
				return err
			}
			raw, item, err := api.Call[idea](cmd.Context(), client, http.MethodGet, workspaceItemPath("scratchpad", args[0]), url.Values{"workspace_id": {workspaceID}}, nil)
			if err != nil {
				return err
			}
			rows := [][]string{
				{"id", item.ID}, {"idea", emptyDash(item.Text)}, {"draft_text", emptyDash(item.DraftText)},
				{"post", emptyDash(item.PublicationID)}, {"media", emptyDash(strings.Join(item.MediaIDs, ", "))},
			}
			return printerFrom(cfg).ResultTable(raw, []string{"FIELD", "VALUE"}, rows)
		},
	}
}

func newIdeaUpdateCmd() *cobra.Command {
	var title, content, file string
	cmd := &cobra.Command{
		Use: "update <idea-id>", Short: "Change an idea's title or draft text", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if !anyChanged(cmd, "title", "content", "file") {
				return fmt.Errorf("pass --title, --content or --file")
			}
			draft, err := contentFromFlags(content, file)
			if err != nil {
				return err
			}
			cfg, client, workspaceID, err := workspaceRuntime(cmd)
			if err != nil {
				return err
			}
			// The API replaces the whole idea, so every field it returned goes back.
			_, item, err := api.Call[map[string]any](cmd.Context(), client, http.MethodGet, workspaceItemPath("scratchpad", args[0]), url.Values{"workspace_id": {workspaceID}}, nil)
			if err != nil {
				return err
			}
			request := map[string]any{"workspace_id": workspaceID, "expected_revision": (*item)["revision"]}
			for _, field := range []string{"text", "draft_text", "media_ids", "planned_date", "reference_ids", "source_author", "source_excerpt", "source_url", "voice_profile_id"} {
				if value, known := (*item)[field]; known {
					request[field] = value
				}
			}
			if cmd.Flags().Changed("title") {
				request["text"] = title
			}
			if anyChanged(cmd, "content", "file") {
				request["draft_text"] = draft
			}
			raw, _, err := api.Call[idea](cmd.Context(), client, http.MethodPut, workspaceItemPath("scratchpad", args[0]), nil, request)
			if err != nil {
				return err
			}
			return printerFrom(cfg).Resultf(raw, "Updated idea %s.", args[0])
		},
	}
	cmd.Flags().StringVar(&title, "title", "", "new title")
	cmd.Flags().StringVar(&content, "content", "", "new text a draft post starts with")
	cmd.Flags().StringVar(&file, "file", "", "read that text from a file or '-' for stdin")
	cmd.MarkFlagsMutuallyExclusive("content", "file")
	return cmd
}

func newIdeaDraftCmd() *cobra.Command {
	return &cobra.Command{
		Use: "draft <idea-id>", Short: "Make a draft post from an idea's draft text", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, client, workspaceID, err := workspaceRuntime(cmd)
			if err != nil {
				return err
			}
			current, err := readIdea(cmd, client, workspaceID, args[0])
			if err != nil {
				return err
			}
			raw, linked, err := api.Call[idea](cmd.Context(), client, http.MethodPost, workspaceItemPath("scratchpad", args[0])+"/draft", nil, map[string]any{"workspace_id": workspaceID, "expected_revision": current.Revision})
			if err != nil {
				return err
			}
			return printerFrom(cfg).Resultf(raw, "The draft post is %s.", linked.PublicationID)
		},
	}
}

func newIdeaDeleteCmd() *cobra.Command {
	return &cobra.Command{
		Use: "delete <idea-id>", Short: "Delete an idea", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, client, workspaceID, err := workspaceRuntime(cmd)
			if err != nil {
				return err
			}
			current, err := readIdea(cmd, client, workspaceID, args[0])
			if err != nil {
				return err
			}
			ok, err := confirmMutation(cfg, fmt.Sprintf("Delete idea %q?", preview(firstNonEmpty(current.Text, current.DraftText, args[0]), 60)))
			if err != nil {
				return err
			}
			if !ok {
				printerFrom(cfg).Printf("Canceled.")
				return nil
			}
			query := url.Values{"workspace_id": {workspaceID}, "expected_revision": {strconv.Itoa(current.Revision)}}
			if err := client.DeleteJSON(cmd.Context(), "/api/v1"+workspaceItemPath("scratchpad", args[0])+"?"+query.Encode(), nil); err != nil {
				return err
			}
			return printerFrom(cfg).Resultf(map[string]string{"id": args[0], "status": "deleted"}, "Deleted idea %s.", args[0])
		},
	}
}

func newIdeaColumnCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "column", Short: "Manage the columns of the ideas board"}
	save := func(cmd *cobra.Command, cfg *config.Runtime, client *api.Client, method, path, workspaceID, name string) error {
		raw, column, err := api.Call[struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		}](cmd.Context(), client, method, path, nil, map[string]string{"workspace_id": workspaceID, "name": name})
		if err != nil {
			return err
		}
		return printerFrom(cfg).Resultf(raw, "%s\t%s", column.ID, column.Name)
	}
	cmd.AddCommand(&cobra.Command{
		Use: "list", Short: "List columns with how many ideas each holds", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, client, workspaceID, err := workspaceRuntime(cmd)
			if err != nil {
				return err
			}
			raw, board, err := readIdeaBoard(cmd, client, workspaceID)
			if err != nil {
				return err
			}
			counts := map[string]int{}
			for _, placement := range board.Placements {
				counts[placement.GroupID]++
			}
			rows := make([][]string, len(board.Groups))
			for i, group := range board.Groups {
				rows[i] = []string{group.ID, group.Name, strconv.Itoa(counts[group.ID])}
			}
			return printerFrom(cfg).ResultTable(raw, []string{"ID", "NAME", "IDEAS"}, rows)
		},
	}, &cobra.Command{
		Use: "create <name>", Short: "Add a column", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, client, workspaceID, err := workspaceRuntime(cmd)
			if err != nil {
				return err
			}
			return save(cmd, cfg, client, http.MethodPost, "/idea-board/groups", workspaceID, args[0])
		},
	}, &cobra.Command{
		Use: "rename <column> <new-name>", Short: "Rename a column", Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, client, workspaceID, err := workspaceRuntime(cmd)
			if err != nil {
				return err
			}
			id, err := resolveColumn(cmd, client, workspaceID, args[0])
			if err != nil {
				return err
			}
			return save(cmd, cfg, client, http.MethodPatch, workspaceItemPath("idea-board/groups", id), workspaceID, args[1])
		},
	}, newWorkspaceDeleteCmd("delete <column>", "Delete a column; its ideas go to Unassigned", "column", "idea-board/groups", resolveColumn))
	return cmd
}
