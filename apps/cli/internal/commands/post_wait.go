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
			post, err := waitForPost(cmd.Context(), client, args[0], timeout)
			if err != nil {
				return err
			}
			if err := printPublicationSummary(cfg, post); err != nil {
				return err
			}
			return failedChannels(post)
		},
	}
	cmd.Flags().DurationVar(&timeout, "timeout", 10*time.Minute, "longest time to wait, such as 90s or 1h")
	return cmd
}

// waitForPost reads the post until every channel has its result. The time to
// wait also ends a read that hangs. When it is up, the error says what the last
// complete read told: the state of the post, or why it could not be read.
func waitForPost(ctx context.Context, client *api.Client, id string, timeout time.Duration) (*api.Publication, error) {
	waiting, stop := context.WithTimeout(ctx, timeout)
	defer stop()
	last := fmt.Errorf("post %s could not be read within %s", id, timeout)
	for {
		post, err := client.GetPublication(waiting, id)
		switch {
		case err == nil && (post.Status == "draft" || post.Status == "ready"):
			return nil, fmt.Errorf("post %s is a draft: schedule or publish it first", id)
		case err == nil && !postUnderway(post):
			return post, nil
		case err == nil:
			last = fmt.Errorf("post %s is still %s after %s", id, post.Status, timeout)
		case waiting.Err() != nil:
			// The time ended this read; what the one before told stands.
		case !api.Interrupted(err):
			return nil, err
		default:
			last = err
		}
		select {
		case <-waiting.Done():
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			return nil, last
		case <-time.After(postPollInterval):
		}
	}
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
