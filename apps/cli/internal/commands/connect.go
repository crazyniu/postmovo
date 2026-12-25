package commands

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/openpost/cli/internal/api"
	"github.com/openpost/cli/internal/config"
)

var connectPollInterval = 3 * time.Second

type connectLink struct {
	ID         string   `json:"id"`
	URL        string   `json:"url"`
	Status     string   `json:"status"`
	Platform   string   `json:"platform"`
	Error      string   `json:"error"`
	ExpiresAt  string   `json:"expires_at"`
	AccountIDs []string `json:"account_ids"`
}

func (l *connectLink) finished() bool {
	return l.Status != "open" && l.Status != "selecting"
}

func newAccountConnectCmd() *cobra.Command {
	var platforms, returnURL string
	var wait bool
	cmd := &cobra.Command{
		Use: "connect", Short: "Make a link that connects a new channel or reconnects one", Args: cobra.NoArgs,
		Long: "Make a link for the person who owns the channel. They open it in a browser, choose a network and sign in there. The link works once and is shown once, so treat it as a secret. To reconnect a channel, connect the same one again. Networks that connect with a key, a server address or a bot, such as Bluesky, Mastodon and Discord, are connected in the app.",
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, client, workspaceID, err := workspaceRuntime(cmd)
			if err != nil {
				return err
			}
			if returnURL == "" {
				returnURL = accountSettingsURL(cfg.Instance)
			}
			raw, link, err := api.Call[connectLink](cmd.Context(), client, http.MethodPost, "/connect-links", nil, map[string]any{
				"workspace_id": workspaceID, "platforms": append([]string{}, splitCSV(platforms)...), "return_url": returnURL,
			})
			if err != nil {
				return err
			}
			p := printerFrom(cfg)
			if !wait {
				return p.Resultf(raw, "Open this link to connect the channel:\n%s\nIt works until %s. Check it with: postmovo account connection %s", link.URL, link.ExpiresAt, link.ID)
			}
			// Standard output keeps the result; the person needs the link first.
			_, _ = fmt.Fprintf(cmd.ErrOrStderr(), "Open this link to connect the channel:\n%s\nWaiting…\n", link.URL)
			return waitForConnection(cmd.Context(), cfg, client, workspaceID, link.ID)
		},
	}
	cmd.Flags().StringVar(&platforms, "platforms", "", "comma-separated networks to offer, for example youtube,tiktok; every open one when omitted")
	cmd.Flags().StringVar(&returnURL, "return-url", "", "https page to return to; the channels page when omitted")
	cmd.Flags().BoolVar(&wait, "wait", false, "wait until the channel is connected or the link expires")
	return cmd
}

func readConnectLink(ctx context.Context, client *api.Client, workspaceID, id string) (any, *connectLink, error) {
	return api.Call[connectLink](ctx, client, http.MethodGet, "/connect-links/"+url.PathEscape(id), url.Values{"workspace_id": {workspaceID}}, nil)
}

func waitForConnection(ctx context.Context, cfg *config.Runtime, client *api.Client, workspaceID, id string) error {
	for {
		raw, link, err := readConnectLink(ctx, client, workspaceID, id)
		if err != nil && !api.Interrupted(err) {
			return err
		}
		if err == nil && link.finished() {
			if link.Status != "connected" {
				return fmt.Errorf("the channel was not connected: %s", firstNonEmpty(link.Error, "the link "+link.Status))
			}
			return printConnectLink(cfg, raw, link)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(connectPollInterval):
		}
	}
}

func printConnectLink(cfg *config.Runtime, raw any, link *connectLink) error {
	return printerFrom(cfg).ResultTable(raw, []string{"ID", "STATUS", "PLATFORM", "ACCOUNTS", "ERROR"}, [][]string{{
		link.ID, link.Status, emptyDash(link.Platform), emptyDash(strings.Join(link.AccountIDs, ",")), emptyDash(link.Error),
	}})
}

func newAccountConnectionCmd() *cobra.Command {
	return &cobra.Command{
		Use: "connection <connect-link-id>", Short: "Check whether a connect link was used", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, client, workspaceID, err := workspaceRuntime(cmd)
			if err != nil {
				return err
			}
			raw, link, err := readConnectLink(cmd.Context(), client, workspaceID, args[0])
			if err != nil {
				return err
			}
			return printConnectLink(cfg, raw, link)
		},
	}
}
