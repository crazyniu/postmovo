package commands

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/spf13/cobra"

	"github.com/openpost/cli/internal/api"
)

type usageCount struct {
	Used  int64 `json:"used"`
	Limit int64 `json:"limit"`
}

func usageRow(name string, used int64, limit *int64) []string {
	if limit == nil {
		return []string{name, strconv.FormatInt(used, 10), "no limit"}
	}
	return []string{name, strconv.FormatInt(used, 10), strconv.FormatInt(*limit, 10)}
}

func newUsageCmd() *cobra.Command {
	return &cobra.Command{
		Use: "usage", Short: "Show API requests, channels and members against the plan", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, client, workspaceID, err := workspaceRuntime(cmd)
			if err != nil {
				return err
			}
			rawAPI, requests, err := api.Call[struct {
				Metered     bool       `json:"metered"`
				QuarterHour usageCount `json:"quarter_hour"`
				Day         usageCount `json:"day"`
				Month       usageCount `json:"month"`
			}](cmd.Context(), client, http.MethodGet, "/api-usage", nil, nil)
			if err != nil {
				return err
			}
			rawPlan, plan, err := api.Call[struct {
				Enabled   bool   `json:"enabled"`
				Plan      string `json:"plan"`
				Connected int64  `json:"connected_channels"`
				Members   int64  `json:"members"`
				Limits    struct {
					Channels *int64 `json:"channels"`
					Users    *int64 `json:"users"`
				} `json:"limits"`
			}](cmd.Context(), client, http.MethodGet, "/workspaces/"+url.PathEscape(workspaceID)+"/plan", nil, nil)
			if err != nil {
				return err
			}
			rows := [][]string{}
			for _, count := range []struct {
				name string
				usageCount
			}{{"API requests, last 15 minutes", requests.QuarterHour}, {"API requests, last 24 hours", requests.Day}, {"API requests, last 30 days", requests.Month}} {
				limit := &count.Limit
				if !requests.Metered {
					limit = nil
				}
				rows = append(rows, usageRow(count.name, count.Used, limit))
			}
			rows = append(rows, usageRow("channels", plan.Connected, plan.Limits.Channels), usageRow("members", plan.Members, plan.Limits.Users))
			p := printerFrom(cfg)
			if plan.Enabled && !cfg.AsJSON {
				p.Printf("Plan: %s", plan.Plan)
			}
			return p.ResultTable(map[string]json.RawMessage{"api": rawAPI, "plan": rawPlan}, []string{"WHAT", "USED", "LIMIT"}, rows)
		},
	}
}

func newAuthTokenCreateCmd() *cobra.Command {
	var scope, expires string
	var allWorkspaces bool
	cmd := &cobra.Command{
		Use: "create <name>", Short: "Create an API key and show it once", Args: cobra.ExactArgs(1),
		Long: "Create an API key for the active workspace and show it once. Choose the smallest access that does the job.",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, client, workspaceID, err := workspaceRuntime(cmd)
			if err != nil {
				return err
			}
			body := map[string]any{"name": args[0], "scope": scope}
			if !allWorkspaces {
				body["workspace_id"] = workspaceID
			}
			if expires == "never" {
				body["never_expires"] = true
			} else {
				days, err := strconv.Atoi(expires)
				if err != nil || days < 1 {
					return fmt.Errorf("--expires-in-days must be a number of days or never")
				}
				body["expires_at"] = time.Now().UTC().AddDate(0, 0, days).Format(time.RFC3339)
			}
			raw, created, err := api.Call[struct {
				Item  api.Token `json:"item"`
				Token string    `json:"token"`
			}](cmd.Context(), client, http.MethodPost, "/api-tokens", nil, body)
			if err != nil {
				return err
			}
			return printerFrom(cfg).Resultf(raw, "Created key %s, access %s, expires %s.\nThe key, shown only now: %s", created.Item.ID, created.Item.Scope, tokenTime(created.Item.ExpiresAt, "never"), created.Token)
		},
	}
	cmd.Flags().StringVar(&scope, "scope", "api:read", "api:read, api:write, mcp:read, mcp:full or cli:full")
	cmd.Flags().StringVar(&expires, "expires-in-days", "90", "days until it stops working, or never")
	cmd.Flags().BoolVar(&allWorkspaces, "all-workspaces", false, "let the key open every workspace you can")
	return cmd
}
