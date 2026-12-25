package commands

import (
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strconv"

	"github.com/spf13/cobra"

	"github.com/openpost/cli/internal/api"
)

func newQueueCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "queue", Short: "See, pause and resume each channel's queue"}
	cmd.AddCommand(newQueueStatusCmd(), newQueueSwitchCmd("pause", "Stop a channel from publishing; its posts keep their order"), newQueueSwitchCmd("resume", "Start a paused channel again"))
	return cmd
}

type queueStatus struct {
	AccountID string `json:"social_account_id"`
	Slug      string `json:"slug"`
	Platform  string `json:"platform"`
	Queued    int    `json:"queued"`
	Paused    bool   `json:"paused"`
	PausedAt  string `json:"paused_at,omitempty"`
}

type queueItems[T any] struct {
	Items []T `json:"items"`
}

func newQueueStatusCmd() *cobra.Command {
	return &cobra.Command{
		Use: "status", Short: "List queued posts and pauses per channel", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, client, workspaceID, err := workspaceRuntime(cmd)
			if err != nil {
				return err
			}
			ctx, query := cmd.Context(), url.Values{"workspace_id": {workspaceID}}
			accounts, err := client.ListAccounts(ctx, workspaceID)
			if err != nil {
				return err
			}
			_, counts, err := api.Call[queueItems[struct {
				AccountID string `json:"social_account_id"`
				Queued    int    `json:"queued"`
			}]](ctx, client, http.MethodGet, "/posting-schedules/channel-queue-counts", query, nil)
			if err != nil {
				return err
			}
			_, pauses, err := api.Call[queueItems[struct {
				AccountID string `json:"social_account_id"`
				PausedAt  string `json:"paused_at"`
			}]](ctx, client, http.MethodGet, "/posting-schedules/queue-pauses", query, nil)
			if err != nil {
				return err
			}
			queued, paused := map[string]int{}, map[string]string{}
			for _, item := range counts.Items {
				queued[item.AccountID] = item.Queued
			}
			for _, item := range pauses.Items {
				paused[item.AccountID] = item.PausedAt
			}
			accounts = slices.DeleteFunc(accounts, func(account api.SocialAccount) bool { return !account.IsActive })
			rows := make([]queueStatus, len(accounts))
			for i, account := range accounts {
				pausedAt, isPaused := paused[account.ID]
				rows[i] = queueStatus{AccountID: account.ID, Slug: account.Slug, Platform: account.Platform, Queued: queued[account.ID], Paused: isPaused, PausedAt: pausedAt}
			}
			return printList(cfg, rows, []string{"ID", "SLUG", "PLATFORM", "QUEUED", "PAUSED"}, emptyAccountsMessage("", cfg.Instance), func(row queueStatus) []string {
				return []string{row.AccountID, emptyDash(row.Slug), row.Platform, strconv.Itoa(row.Queued), yesNo(row.Paused)}
			})
		},
	}
}

func newQueueSwitchCmd(action, short string) *cobra.Command {
	return &cobra.Command{
		Use: action + " <account>", Short: short, Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, client, workspaceID, err := workspaceRuntime(cmd)
			if err != nil {
				return err
			}
			accountID, err := resolveAccount(cmd, client, workspaceID, args[0])
			if err != nil {
				return err
			}
			raw, state, err := api.Call[struct {
				Paused   bool `json:"paused"`
				Moved    int  `json:"moved"`
				NotMoved int  `json:"not_moved"`
			}](cmd.Context(), client, http.MethodPost, "/accounts/"+url.PathEscape(accountID)+"/queue/"+action, nil, nil)
			if err != nil {
				return err
			}
			message := "The queue is running."
			if state.Paused {
				message = "The queue is paused."
			}
			if state.Moved > 0 {
				message += fmt.Sprintf(" %d post(s) got a new time.", state.Moved)
			}
			if state.NotMoved > 0 {
				message += fmt.Sprintf(" %d post(s) could not get a new time.", state.NotMoved)
			}
			return printerFrom(cfg).Resultf(raw, "%s", message)
		},
	}
}

func resolveAccount(cmd *cobra.Command, client *api.Client, workspaceID, selector string) (string, error) {
	ids, _, err := resolveAccounts(cmd, client, workspaceID, []string{selector})
	if err != nil {
		return "", err
	}
	if len(ids) == 0 {
		return "", fmt.Errorf("an account is required")
	}
	return ids[0], nil
}

type queuedPost struct {
	Destinations []struct {
		AccountID   string `json:"social_account_id"`
		ScheduledAt string `json:"scheduled_at"`
	} `json:"destinations"`
}

func newPostQueueCmd() *cobra.Command {
	return &cobra.Command{
		Use: "queue <post-id>", Short: "Give a post the next free time in each channel's queue", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, client, err := authenticatedRuntime(cmd)
			if err != nil {
				return err
			}
			current, err := client.GetPublication(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			raw, queued, err := queuePost(cmd, client, current)
			if err != nil {
				return err
			}
			rows := make([][]string, len(queued.Destinations))
			for i, destination := range queued.Destinations {
				rows[i] = []string{destination.AccountID, destination.ScheduledAt}
			}
			return printerFrom(cfg).ResultTable(raw, []string{"ACCOUNT", "SCHEDULED"}, rows)
		},
	}
}

func queuePost(cmd *cobra.Command, client *api.Client, post *api.Publication) (any, *queuedPost, error) {
	return api.Call[queuedPost](cmd.Context(), client, http.MethodPost, "/publications/"+url.PathEscape(post.ID)+"/queue", nil, map[string]int{"expected_revision": post.Revision})
}

func newPostUnpublishCmd() *cobra.Command {
	return &cobra.Command{
		Use: "unpublish <post-id> <account>", Short: "Delete a published post from its network", Args: cobra.ExactArgs(2),
		Long: "Delete a published post from one network. PostMovo keeps its record. Not every network allows this, and it cannot be undone.",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, client, workspaceID, err := workspaceRuntime(cmd)
			if err != nil {
				return err
			}
			accountID, err := resolveAccount(cmd, client, workspaceID, args[1])
			if err != nil {
				return err
			}
			ok, err := confirmMutation(cfg, fmt.Sprintf("Delete post %s from %s for good?", args[0], args[1]))
			if err != nil {
				return err
			}
			if !ok {
				printerFrom(cfg).Printf("Canceled.")
				return nil
			}
			raw, deletion, err := api.Call[api.NetworkDeletion](cmd.Context(), client, http.MethodPost,
				"/publications/"+url.PathEscape(args[0])+"/renditions/"+url.PathEscape(accountID)+"/network-deletion", nil, nil)
			if err != nil {
				return err
			}
			return printerFrom(cfg).Resultf(raw, "Deletion: %s. See the result with: postmovo post view %s --json", emptyDash(deletion.State), args[0])
		},
	}
}

func newPostPinCmd(pinned bool) *cobra.Command {
	cmd := &cobra.Command{
		Use: "pin <post-id> <account>", Short: "Pin a published post on its network", Args: cobra.ExactArgs(2),
		Long: "Pin a published post to the top of its profile, site or channel. Works on Mastodon, Bluesky, WordPress, Discord and Telegram. On Bluesky the new pin replaces the old one.",
	}
	done := "Pinned %s on %s."
	if !pinned {
		cmd.Use, cmd.Short, cmd.Long = "unpin <post-id> <account>", "Take the pin off a published post", "Take the pin off a published post. The post stays on the network."
		done = "%s is no longer pinned on %s."
	}
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		cfg, client, workspaceID, err := workspaceRuntime(cmd)
		if err != nil {
			return err
		}
		accountID, err := resolveAccount(cmd, client, workspaceID, args[1])
		if err != nil {
			return err
		}
		raw, _, err := api.Call[struct{}](cmd.Context(), client, http.MethodPut,
			"/publications/"+url.PathEscape(args[0])+"/renditions/"+url.PathEscape(accountID)+"/pin", nil, map[string]bool{"pinned": pinned})
		if err != nil {
			return err
		}
		return printerFrom(cfg).Resultf(raw, done, args[0], args[1])
	}
	return cmd
}
