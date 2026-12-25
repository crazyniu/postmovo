// Package commands wires the Cobra command tree for the PostMovo CLI.
package commands

import (
	"github.com/spf13/cobra"

	"github.com/openpost/cli/internal/api"
	"github.com/openpost/cli/internal/config"
)

// createsProfile marks a command that may name a profile that does not exist yet.
const createsProfile = "creates-profile"

// NewRoot exposes version in `postmovo version` and `--help`.
func NewRoot(version string) *cobra.Command {
	api.SetVersion(version)

	var flags config.FlagOverrides

	root := &cobra.Command{
		Use:           "postmovo",
		Short:         "PostMovo CLI — work with your PostMovo workspace from the terminal",
		Long:          "postmovo is the command-line client for PostMovo, the social media scheduler.\n\nIt talks to https://app.postmovo.com over HTTPS, authenticates with a revocable API key, and exposes the most common posting, scheduling, account, and media workflows for use from scripts, CI, and power-user shells.",
		SilenceUsage:  true,
		SilenceErrors: true,
		Version:       version,
		PersistentPreRunE: func(cmd *cobra.Command, _ []string) error {
			// Signing in is how a named profile comes into being.
			flags.NewProfile = cmd.Annotations[createsProfile] != ""
			cfg, err := config.Load(flags)
			if err != nil {
				return err
			}
			config.AttachTo(cmd, cfg)
			return nil
		},
	}
	root.SetVersionTemplate("postmovo {{.Version}}\n")

	pf := root.PersistentFlags()
	pf.StringVar(&flags.Profile, "profile", "", "profile name from config (default: $POSTMOVO_PROFILE or 'default')")
	pf.StringVar(&flags.Instance, "instance", "", "PostMovo address (default: $POSTMOVO_INSTANCE, the profile, or "+config.DefaultInstance+")")
	pf.StringVar(&flags.Workspace, "workspace", "", "workspace name or ID (default: profile or $POSTMOVO_WORKSPACE)")
	pf.StringVar(&flags.Token, "token", "", "API token override (default: keyring or $POSTMOVO_TOKEN)")
	pf.BoolVar(&flags.AsJSON, "json", false, "emit machine-readable JSON instead of tables/prose")
	pf.BoolVar(&flags.Quiet, "quiet", false, "suppress non-error output")
	pf.BoolVar(&flags.Yes, "yes", false, "skip interactive confirmations")
	pf.BoolVar(&flags.NoColor, "no-color", false, "disable ANSI colors")

	root.AddCommand(newAuthCmd())
	root.AddCommand(newInstanceCmd())
	root.AddCommand(newWorkspaceCmd())
	root.AddCommand(newAccountCmd())
	root.AddCommand(newProviderCmd())
	root.AddCommand(newMediaCmd())
	root.AddCommand(newScheduleCmd())
	root.AddCommand(newPostCmd())
	root.AddCommand(newThreadCmd())
	root.AddCommand(newQueueCmd())
	root.AddCommand(newTagCmd())
	root.AddCommand(newTemplateCmd())
	root.AddCommand(newSnippetCmd())
	root.AddCommand(newSavedReplyCmd())
	root.AddCommand(newIdeaCmd())
	root.AddCommand(newFeedCmd())
	root.AddCommand(newApprovalCmd())
	root.AddCommand(newAnalyticsCmd())
	root.AddCommand(newJobsCmd())
	root.AddCommand(newInboxCmd())
	root.AddCommand(newDiscordCmd())
	root.AddCommand(newLinkCmd())
	root.AddCommand(newWebhookCmd())
	root.AddCommand(newUsageCmd())
	root.AddCommand(newAPICmd())
	root.AddCommand(newCompletionCmd())
	root.AddCommand(newDoctorCmd())
	root.AddCommand(newVersionCmd(version))

	return root
}
