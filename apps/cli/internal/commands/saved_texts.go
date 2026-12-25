package commands

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/openpost/cli/internal/api"
)

// savedTextKind is a list of titled texts a workspace keeps for reuse.
type savedTextKind struct {
	use, short, noun, collection string
	// autoAdd marks a kind whose texts can go into every new post.
	autoAdd bool
}

type savedText struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Body    string `json:"body"`
	AutoAdd bool   `json:"auto_add"`
}

func newSnippetCmd() *cobra.Command {
	return newSavedTextCmd(savedTextKind{use: "snippet", short: "Manage texts to insert into posts, such as hashtags", noun: "snippet", collection: "snippets", autoAdd: true})
}

func newSavedReplyCmd() *cobra.Command {
	return newSavedTextCmd(savedTextKind{use: "saved-reply", short: "Manage answers to reuse on comments", noun: "saved reply", collection: "saved-replies"})
}

func newSavedTextCmd(kind savedTextKind) *cobra.Command {
	cmd := &cobra.Command{Use: kind.use, Short: kind.short}
	cmd.AddCommand(&cobra.Command{
		Use: "list", Short: "List them", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, client, workspaceID, err := workspaceRuntime(cmd)
			if err != nil {
				return err
			}
			raw, texts, err := listSavedTexts(cmd, client, workspaceID, kind)
			if err != nil {
				return err
			}
			header := []string{"ID", "TITLE", "TEXT"}
			if kind.autoAdd {
				header = append(header, "IN NEW POSTS")
			}
			rows := make([][]string, len(texts))
			for i, text := range texts {
				rows[i] = []string{text.ID, text.Title, preview(text.Body, 60)}
				if kind.autoAdd {
					rows[i] = append(rows[i], yesNo(text.AutoAdd))
				}
			}
			return printerFrom(cfg).ResultTable(raw, header, rows)
		},
	}, newSavedTextSaveCmd(kind, false), newSavedTextSaveCmd(kind, true),
		newWorkspaceDeleteCmd("delete <id>", "Delete a "+kind.noun, kind.noun, kind.collection, nil))
	return cmd
}

func listSavedTexts(cmd *cobra.Command, client *api.Client, workspaceID string, kind savedTextKind) (json.RawMessage, []savedText, error) {
	raw, list, err := api.Call[struct {
		Snippets []savedText `json:"snippets"`
		Replies  []savedText `json:"replies"`
	}](cmd.Context(), client, http.MethodGet, "/"+kind.collection, url.Values{"workspace_id": {workspaceID}}, nil)
	if err != nil {
		return nil, nil, err
	}
	return raw, append(list.Snippets, list.Replies...), nil
}

func newSavedTextSaveCmd(kind savedTextKind, update bool) *cobra.Command {
	var title, content, file string
	var autoAdd bool
	cmd := &cobra.Command{Use: "create", Short: "Save a " + kind.noun, Args: cobra.NoArgs}
	if update {
		cmd.Use, cmd.Short, cmd.Args = "update <id>", "Change a "+kind.noun, cobra.ExactArgs(1)
	}
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		if update && !anyChanged(cmd, "title", "content", "file", "in-new-posts") {
			return fmt.Errorf("pass a flag to change")
		}
		body, err := contentFromFlags(content, file)
		if err != nil {
			return err
		}
		cfg, client, workspaceID, err := workspaceRuntime(cmd)
		if err != nil {
			return err
		}
		method, path, text := http.MethodPost, "/"+kind.collection, savedText{}
		if update {
			current, err := findSavedText(cmd, client, workspaceID, kind, args[0])
			if err != nil {
				return err
			}
			method, path, text = http.MethodPatch, workspaceItemPath(kind.collection, current.ID), *current
		}
		if cmd.Flags().Changed("title") {
			text.Title = title
		}
		if anyChanged(cmd, "content", "file") {
			text.Body = body
		}
		if strings.TrimSpace(text.Title) == "" || strings.TrimSpace(text.Body) == "" {
			return fmt.Errorf("--title and --content or --file are required")
		}
		request := map[string]any{"workspace_id": workspaceID, "title": text.Title, "body": text.Body}
		if kind.autoAdd {
			if cmd.Flags().Changed("in-new-posts") {
				text.AutoAdd = autoAdd
			}
			request["auto_add"] = text.AutoAdd
		}
		raw, saved, err := api.Call[savedText](cmd.Context(), client, method, path, nil, request)
		if err != nil {
			return err
		}
		return printerFrom(cfg).Resultf(raw, "%s\t%s", saved.ID, saved.Title)
	}
	cmd.Flags().StringVar(&title, "title", "", "name to find it by")
	cmd.Flags().StringVar(&content, "content", "", "the text")
	cmd.Flags().StringVar(&file, "file", "", "read the text from a file or '-' for stdin")
	if kind.autoAdd {
		cmd.Flags().BoolVar(&autoAdd, "in-new-posts", false, "put it into every new post")
	}
	cmd.MarkFlagsMutuallyExclusive("content", "file")
	return cmd
}

func findSavedText(cmd *cobra.Command, client *api.Client, workspaceID string, kind savedTextKind, id string) (*savedText, error) {
	_, texts, err := listSavedTexts(cmd, client, workspaceID, kind)
	if err != nil {
		return nil, err
	}
	for i := range texts {
		if texts[i].ID == id {
			return &texts[i], nil
		}
	}
	return nil, fmt.Errorf("%s %s not found", kind.noun, id)
}

type feed struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	URL       string `json:"url"`
	LastError string `json:"last_error"`
	ItemCount int    `json:"item_count"`
}

func newFeedCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "feed", Short: "Follow websites and read their articles for post ideas"}
	cmd.AddCommand(newFeedListCmd(), newFeedItemsCmd(), newFeedAddCmd(), newFeedRefreshCmd(),
		newWorkspaceDeleteCmd("delete <feed-id>", "Stop following a feed", "feed", "feeds", nil))
	return cmd
}

func newFeedListCmd() *cobra.Command {
	return &cobra.Command{
		Use: "list", Short: "List followed feeds", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, client, workspaceID, err := workspaceRuntime(cmd)
			if err != nil {
				return err
			}
			raw, list, err := api.Call[struct {
				Feeds []feed `json:"feeds"`
			}](cmd.Context(), client, http.MethodGet, "/feeds", url.Values{"workspace_id": {workspaceID}}, nil)
			if err != nil {
				return err
			}
			rows := make([][]string, len(list.Feeds))
			for i, item := range list.Feeds {
				rows[i] = []string{item.ID, emptyDash(item.Title), item.URL, strconv.Itoa(item.ItemCount), emptyDash(item.LastError)}
			}
			return printerFrom(cfg).ResultTable(raw, []string{"ID", "TITLE", "URL", "ARTICLES", "PROBLEM"}, rows)
		},
	}
}

func newFeedItemsCmd() *cobra.Command {
	var offset int
	cmd := &cobra.Command{
		Use: "items [feed-id]", Short: "List the newest articles of one feed or of all", Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if offset < 0 {
				return fmt.Errorf("--offset cannot be negative")
			}
			cfg, client, workspaceID, err := workspaceRuntime(cmd)
			if err != nil {
				return err
			}
			ctx, _ := listPages(cmd, 0)
			query := url.Values{"workspace_id": {workspaceID}, "offset": {strconv.Itoa(offset)}}
			if len(args) == 1 {
				query.Set("feed_id", args[0])
			}
			raw, page, err := api.Call[struct {
				Items []struct {
					Title       string `json:"title"`
					URL         string `json:"url"`
					PublishedAt string `json:"published_at"`
				} `json:"items"`
			}](ctx, client, http.MethodGet, "/feeds/items", query, nil)
			if err != nil {
				return err
			}
			rows := make([][]string, len(page.Items))
			for i, item := range page.Items {
				rows[i] = []string{emptyDash(item.PublishedAt), preview(item.Title, 70), item.URL}
			}
			return printerFrom(cfg).ResultTable(raw, []string{"PUBLISHED", "TITLE", "URL"}, rows)
		},
	}
	cmd.Flags().IntVar(&offset, "offset", 0, "articles to skip")
	addAllPagesFlag(cmd)
	return cmd
}

func newFeedAddCmd() *cobra.Command {
	return &cobra.Command{
		Use: "add <url>", Short: "Follow a website or feed address", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return writeFeed(cmd, "/feeds", map[string]string{"url": args[0]}, "Following")
		},
	}
}

func newFeedRefreshCmd() *cobra.Command {
	return &cobra.Command{
		Use: "refresh <feed-id>", Short: "Look for new articles now", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return writeFeed(cmd, workspaceItemPath("feeds", args[0])+"/refresh", map[string]string{}, "Refreshed")
		},
	}
}

func writeFeed(cmd *cobra.Command, path string, body map[string]string, done string) error {
	cfg, client, workspaceID, err := workspaceRuntime(cmd)
	if err != nil {
		return err
	}
	body["workspace_id"] = workspaceID
	raw, saved, err := api.Call[feed](cmd.Context(), client, http.MethodPost, path, nil, body)
	if err != nil {
		return err
	}
	if saved.LastError != "" {
		return fmt.Errorf("feed %s could not be read: %s", saved.ID, saved.LastError)
	}
	return printerFrom(cfg).Resultf(raw, "%s %s (%s).", done, firstNonEmpty(saved.Title, saved.URL), saved.ID)
}
