package commands

import (
	"cmp"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/spf13/cobra"

	"github.com/openpost/cli/internal/api"
)

type approval struct {
	ID              string `json:"id"`
	PostID          string `json:"publication_id"`
	ReviewerID      string `json:"reviewer_id"`
	RequestedByName string `json:"requested_by_name"`
	Decision        string `json:"decision"`
	Feedback        string `json:"feedback"`
	Current         bool   `json:"current"`
	Snapshot        struct {
		SourceText string `json:"source_text"`
	} `json:"snapshot"`
}

func newApprovalCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use: "approval", Short: "Ask for a post's approval and read the answer",
		Long: "Ask for a post's approval and read the answer. The reviewer decides in PostMovo.",
	}
	cmd.AddCommand(newApprovalListCmd(), newApprovalRequestCmd())
	return cmd
}

func newApprovalListCmd() *cobra.Command {
	var postID, cursor string
	cmd := &cobra.Command{
		Use: "list", Short: "List posts that wait for approval", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, client, workspaceID, err := workspaceRuntime(cmd)
			if err != nil {
				return err
			}
			var raw any
			var reviews []approval
			more := false
			var nextCursor string
			if postID != "" {
				answer, list, err := api.Call[[]approval](cmd.Context(), client, http.MethodGet, "/publications/"+url.PathEscape(postID)+"/reviews", nil, nil)
				if err != nil {
					return err
				}
				raw, reviews = answer, *list
			} else {
				ctx, _ := listPages(cmd, 0)
				query := url.Values{"workspace_id": {workspaceID}}
				if cursor != "" {
					query.Set("cursor", cursor)
				}
				answer, page, err := api.Call[struct {
					Items      []approval `json:"items"`
					HasMore    bool       `json:"has_more"`
					NextCursor string     `json:"next_cursor"`
				}](ctx, client, http.MethodGet, "/publication-reviews", query, nil)
				if err != nil {
					return err
				}
				raw, reviews, more, nextCursor = answer, page.Items, page.HasMore, page.NextCursor
			}
			rows := make([][]string, len(reviews))
			for i, review := range reviews {
				rows[i] = []string{review.PostID, cmp.Or(review.Decision, "pending"), yesNo(review.Current), emptyDash(review.RequestedByName), emptyDash(preview(review.Feedback, 40)), preview(review.Snapshot.SourceText, 50)}
			}
			if err := printerFrom(cfg).ResultTable(raw, []string{"POST", "STATE", "CURRENT", "FROM", "FEEDBACK", "TEXT"}, rows); err != nil {
				return err
			}
			if more && !cfg.AsJSON {
				printerFrom(cfg).Printf("More posts wait for approval than are shown.")
				if nextCursor != "" {
					printerFrom(cfg).Printf("Next page: --cursor %s", nextCursor)
				}
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&postID, "post", "", "show every request of this post with its decision")
	cmd.Flags().StringVar(&cursor, "cursor", "", "next_cursor from the previous inbox page")
	addAllPagesFlag(cmd)
	cmd.MarkFlagsMutuallyExclusive("post", "cursor")
	cmd.MarkFlagsMutuallyExclusive("post", allPagesFlag)
	return cmd
}

func newApprovalRequestCmd() *cobra.Command {
	var reviewer, note string
	cmd := &cobra.Command{
		Use: "request <post-id>", Short: "Send a draft to a member for approval", Args: cobra.ExactArgs(1),
		Long: "Send a draft to a member for approval. Give the draft its date first: once approved,\n" +
			"PostMovo schedules it at that time or in the next free queue slot.",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, client, workspaceID, err := workspaceRuntime(cmd)
			if err != nil {
				return err
			}
			reviewerID, err := resolveMember(cmd, client, workspaceID, reviewer)
			if err != nil {
				return err
			}
			current, err := client.GetPublication(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			raw, _, err := api.Call[approval](cmd.Context(), client, http.MethodPost, "/publications/"+url.PathEscape(args[0])+"/reviews", nil,
				map[string]any{"expected_revision": current.Revision, "reviewer_id": reviewerID, "note": note})
			if err != nil {
				return err
			}
			return printerFrom(cfg).Resultf(raw, "Sent post %s to %s for approval.", args[0], reviewer)
		},
	}
	cmd.Flags().StringVar(&reviewer, "reviewer", "", "member who decides, by email address or user ID")
	cmd.Flags().StringVar(&note, "note", "", "message to the reviewer")
	_ = cmd.MarkFlagRequired("reviewer")
	return cmd
}

func resolveMember(cmd *cobra.Command, client *api.Client, workspaceID, selector string) (string, error) {
	_, team, err := api.Call[struct {
		Members []struct {
			UserID string `json:"user_id"`
			Email  string `json:"email"`
		} `json:"members"`
	}](cmd.Context(), client, http.MethodGet, "/workspaces/"+url.PathEscape(workspaceID)+"/team", nil, nil)
	if err != nil {
		return "", err
	}
	for _, member := range team.Members {
		if member.UserID == selector || strings.EqualFold(member.Email, selector) {
			return member.UserID, nil
		}
	}
	return "", fmt.Errorf("no member %q in this workspace", selector)
}
