package commands

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/openpost/cli/internal/api"
)

var postPollInterval = 5 * time.Second

func newPostWaitCmd() *cobra.Command {
	var timeout time.Duration
	cmd := &cobra.Command{
		Use: "wait <post-id>", Short: "Wait until a post is out on every channel", Args: cobra.ExactArgs(1),
		Long: "Wait until every channel of a post has published it or failed, then show the result.\n" +
			"The command fails when a channel failed, when the post is not scheduled or when the time is up.\n" +
			"A channel that waits for your approval, or that you post to yourself, does not hold it up.",
		Example: "postmovo post publish-now pub_1 && postmovo post wait pub_1",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, client, err := authenticatedRuntime(cmd)
			if err != nil {
				return err
			}
			waitCtx, cancel := context.WithTimeout(cmd.Context(), timeout)
			defer cancel()
			lastStatus := ""
			timedOut := func() error {
				if err := cmd.Context().Err(); err != nil {
					return err
				}
				if lastStatus != "" {
					return fmt.Errorf("post %s is still %s after %s", args[0], lastStatus, timeout)
				}
				return fmt.Errorf("post %s did not finish after %s", args[0], timeout)
			}
			for {
				post, err := client.GetPublication(waitCtx, args[0])
				// The deadline also bounds each HTTP read. A response that
				// arrives after it cannot turn a timed-out wait into success.
				if waitCtx.Err() != nil {
					return timedOut()
				}
				if err != nil && !api.Interrupted(err) {
					return err
				}
				if err == nil {
					lastStatus = post.Status
					if post.Status == "draft" || post.Status == "ready" {
						return fmt.Errorf("post %s is a draft: schedule or publish it first", args[0])
					}
					if !postUnderway(post) {
						if err := printPublicationSummary(cfg, post); err != nil {
							return err
						}
						return failedChannels(post)
					}
				}
				select {
				case <-waitCtx.Done():
					return timedOut()
				case <-time.After(postPollInterval):
				}
			}
		},
	}
	cmd.Flags().DurationVar(&timeout, "timeout", 10*time.Minute, "longest time to wait, such as 90s or 1h")
	return cmd
}

// postUnderway reports a channel that PostMovo still publishes by itself.
func postUnderway(post *api.Publication) bool {
	for _, variant := range post.Renditions {
		if variant.AwaitingApproval || variant.DeliveryMode == "reminder" {
			continue
		}
		// A failure with a time for its next try is not the result yet.
		if variant.Status == "scheduled" || variant.Status == "publishing" || variant.Status == "failed" && variant.ErrorRetryAt != "" {
			return true
		}
	}
	return false
}

func failedChannels(post *api.Publication) error {
	var failed []string
	for _, variant := range post.Renditions {
		if variant.Status == "failed" {
			failed = append(failed, variant.Platform)
		}
	}
	if len(failed) == 0 {
		return nil
	}
	return fmt.Errorf("the post failed on %s", strings.Join(failed, ", "))
}
