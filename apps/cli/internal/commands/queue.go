package commands

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/openpost/cli/internal/api"
	"github.com/openpost/cli/internal/config"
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
	Destinations []queuedDestination `json:"destinations"`
}

type queuedDestination struct {
	AccountID   string `json:"social_account_id"`
	ScheduledAt string `json:"scheduled_at"`
}

var errQueueNeedsAccount = errors.New("a post in the queue needs an account")

// postTime is when a post goes out: at one moment on all its channels, or at
// the next free time in each channel's own queue.
type postTime struct {
	at    *time.Time
	queue bool
}

func isQueueSchedule(raw string) bool {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "next-slot", "next slot", "slot", "queue":
		return true
	default:
		return false
	}
}

func readPostTime(cmd *cobra.Command, cfg *config.Runtime, raw, timezone string) (postTime, error) {
	if isQueueSchedule(raw) {
		return postTime{queue: true}, nil
	}
	at, label, err := parseScheduleFlag(cmd, raw, timezone)
	if err != nil {
		return postTime{}, err
	}
	return postTime{at: at}, confirmNaturalSchedule(cfg.Yes, at, label)
}

// plan schedules or queues a post that was just created and reads it back.
func (when postTime) plan(createCtx context.Context, cmd *cobra.Command, client *api.Client, post *api.Publication) (*api.Publication, error) {
	switch {
	case when.queue:
		if err := queueNewPost(cmd, client, post.ID); err != nil {
			return nil, fmt.Errorf("draft created (post %s), but adding it to the queue failed: %w\nTry again: postmovo post queue %s\nDo not create the post again; that makes another draft", post.ID, err, post.ID)
		}
	case when.at != nil:
		if _, err := client.SchedulePublication(createCtx, post.ID, post.Revision); err != nil {
			return nil, fmt.Errorf("draft created (post %s), but scheduling failed: %w\nRetry scheduling the existing post: postmovo post schedule %s --at %s\nDo not create the post again; that makes another draft", post.ID, err, post.ID, when.at.Format(time.RFC3339Nano))
		}
	default:
		return post, nil
	}
	planned, err := client.GetPublication(cmd.Context(), post.ID)
	if err != nil {
		return nil, fmt.Errorf("post %s created and scheduling accepted, but fetching its status failed: %w\nCheck it with: postmovo post view %s", post.ID, err, post.ID)
	}
	return planned, nil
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
			return printQueueTimes(cfg, raw, queued)
		},
	}
}

func printQueueTimes(cfg *config.Runtime, raw any, queued *queuedPost) error {
	rows := make([][]string, len(queued.Destinations))
	for i, destination := range queued.Destinations {
		rows[i] = []string{destination.AccountID, destination.ScheduledAt}
	}
	return printerFrom(cfg).ResultTable(raw, []string{"ACCOUNT", "SCHEDULED"}, rows)
}

// queueNewPost adds a post that was just created to the queue. Adding takes no
// request key, so the post is read first: a request that is sent again leaves
// one that already has its times alone.
func queueNewPost(cmd *cobra.Command, client *api.Client, postID string) error {
	post, err := client.GetPublication(cmd.Context(), postID)
	if err != nil || post.Status != "draft" {
		return err
	}
	_, _, err = queuePost(cmd, client, post)
	return err
}

// giveQueueTimes gives every channel of a post the next free time in its own
// queue: a draft joins the queue, a scheduled post moves.
func giveQueueTimes(cmd *cobra.Command, client *api.Client, workspaceID string, post *api.Publication) (any, *queuedPost, error) {
	if post.Status != "scheduled" {
		return queuePost(cmd, client, post)
	}
	accountIDs := make([]string, 0, len(post.Renditions))
	for _, rendition := range post.Renditions {
		if rendition.Status != "published" {
			accountIDs = append(accountIDs, rendition.SocialAccountID)
		}
	}
	if len(accountIDs) == 0 {
		return nil, nil, errQueueNeedsAccount
	}
	moved, err := moveToQueueTimes(cmd, client, workspaceID, post, accountIDs)
	return moved, moved, err
}

// moveToQueueTimes moves the named channels of a post to the next free time in
// each one's own queue. Its other channels keep their times.
func moveToQueueTimes(cmd *cobra.Command, client *api.Client, workspaceID string, post *api.Publication, accountIDs []string) (*queuedPost, error) {
	variantIDs, err := variantsOf(post, accountIDs)
	if err != nil {
		return nil, err
	}
	from := time.Now().UTC()
	_, free, err := api.Call[queueItems[struct {
		AccountID string `json:"social_account_id"`
		At        string `json:"at"`
	}]](cmd.Context(), client, http.MethodGet, "/posting-schedules/channel-free-slots", url.Values{
		"workspace_id": {workspaceID}, "account_ids": {strings.Join(accountIDs, ",")}, "publication_id": {post.ID}, "per_channel": {"1"},
		"from": {from.Format(time.RFC3339)}, "to": {from.AddDate(0, 0, 42).Format(time.RFC3339)},
	}, nil)
	if err != nil {
		return nil, err
	}
	next := make(map[string]string, len(free.Items))
	for _, slot := range free.Items {
		next[slot.AccountID] = slot.At
	}
	moved := &queuedPost{}
	together := map[string][]string{}
	for i, accountID := range accountIDs {
		at := next[accountID]
		if at == "" {
			return nil, fmt.Errorf("account %s has no free time in its queue; add posting times to it first", accountID)
		}
		moved.Destinations = append(moved.Destinations, queuedDestination{AccountID: accountID, ScheduledAt: at})
		together[at] = append(together[at], variantIDs[i])
	}
	revision := post.Revision
	for _, at := range slices.Sorted(maps.Keys(together)) {
		_, answer, err := reschedule(cmd, client, post.ID, revision, together[at], at)
		if err != nil {
			return nil, err
		}
		revision = answer.Revision
	}
	return moved, nil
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
