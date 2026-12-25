package commands

import (
	"cmp"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/openpost/cli/internal/api"
)

func newAnalyticsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "analytics",
		Short: "Read post and channel numbers, and export them",
		Long:  "Read the numbers PostMovo has collected from each network. A number a network does not report stays empty; it never counts as zero.",
	}
	cmd.AddCommand(newAnalyticsOverviewCmd(), newAnalyticsPostCmd(), newAnalyticsRepliesCmd(), newAnalyticsAudienceCmd(), newAnalyticsExportCmd(), newAnalyticsRefreshCmd())
	return cmd
}

// analyticsRange holds the period and filters every analytics command shares.
type analyticsRange struct {
	days           int
	from, to       string
	accounts, tags string
}

func (r *analyticsRange) register(cmd *cobra.Command, withTags bool) {
	cmd.Flags().IntVar(&r.days, "days", 30, "period in days: 7, 30, 90, 180, 365, or 0 for all time")
	cmd.Flags().StringVar(&r.from, "from", "", "first day as YYYY-MM-DD, together with --to; replaces --days")
	cmd.Flags().StringVar(&r.to, "to", "", "last day as YYYY-MM-DD")
	cmd.Flags().StringVar(&r.accounts, "accounts", "", "comma-separated account selectors; all accounts when omitted")
	if withTags {
		cmd.Flags().StringVar(&r.tags, "tags", "", "comma-separated tag names or IDs; keeps posts with any of them")
	}
	cmd.MarkFlagsRequiredTogether("from", "to")
	cmd.MarkFlagsMutuallyExclusive("days", "from")
}

func (r *analyticsRange) query(cmd *cobra.Command, client *api.Client, workspaceID string) (url.Values, error) {
	query := url.Values{"workspace_id": {workspaceID}}
	if r.from != "" {
		query.Set("from", r.from)
		query.Set("to", r.to)
	} else {
		query.Set("days", strconv.Itoa(r.days))
	}
	accountIDs, _, err := resolveAccounts(cmd, client, workspaceID, splitCSV(r.accounts))
	if err != nil {
		return nil, err
	}
	if len(accountIDs) > 0 {
		query.Set("account_ids", strings.Join(accountIDs, ","))
	}
	tagIDs, err := resolveTags(cmd, client, workspaceID, splitCSV(r.tags))
	if err != nil {
		return nil, err
	}
	if len(tagIDs) > 0 {
		query.Set("tag_ids", strings.Join(tagIDs, ","))
	}
	return query, nil
}

// measuredValue is a total and how many posts or accounts reported it.
type measuredValue struct {
	Value    int64  `json:"value"`
	Measured int    `json:"measured"`
	Delta    *int64 `json:"delta"`
}

func (v measuredValue) String() string {
	if v.Measured == 0 {
		return "-"
	}
	return strconv.FormatInt(v.Value, 10)
}

type analyticsOverview struct {
	Summary struct {
		Published   int           `json:"published"`
		Views       measuredValue `json:"views"`
		Impressions measuredValue `json:"impressions"`
		Reach       measuredValue `json:"reach"`
		Engagement  measuredValue `json:"engagement"`
		Shares      measuredValue `json:"shares"`
		Followers   measuredValue `json:"followers"`
	} `json:"summary"`
	Performance []struct {
		AccountID  string        `json:"account_id"`
		Platform   string        `json:"platform"`
		Username   string        `json:"username"`
		Status     string        `json:"status"`
		Published  int           `json:"published"`
		Followers  *int64        `json:"followers"`
		Visibility measuredValue `json:"visibility"`
		Engagement measuredValue `json:"engagement"`
	} `json:"performance"`
	Publications []struct {
		PublicationID      string        `json:"publication_id"`
		PublishedAt        string        `json:"published_at"`
		Title              string        `json:"title"`
		Excerpt            string        `json:"excerpt"`
		Engagement         int64         `json:"engagement"`
		EngagementMeasured int           `json:"engagement_measured"`
		Visibility         measuredValue `json:"visibility"`
	} `json:"publications"`
	PublicationTotal      int    `json:"publication_total"`
	PublicationNextCursor string `json:"publication_next_cursor"`
	LastSyncedAt          string `json:"last_synced_at"`
}

func newAnalyticsOverviewCmd() *cobra.Command {
	var filters analyticsRange
	var sort, cursor string
	var limit int
	cmd := &cobra.Command{
		Use: "overview", Short: "Read totals, channels and the best posts of a period", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, client, workspaceID, err := workspaceRuntime(cmd)
			if err != nil {
				return err
			}
			query, err := filters.query(cmd, client, workspaceID)
			if err != nil {
				return err
			}
			query.Set("sort", sort)
			ctx, size := listPages(cmd, limit)
			query.Set("limit", strconv.Itoa(size))
			if cursor != "" {
				query.Set("cursor", cursor)
			}
			raw, report, err := api.Call[analyticsOverview](ctx, client, http.MethodGet, "/analytics", query, nil)
			if err != nil {
				return err
			}
			p := printerFrom(cfg)
			if cfg.AsJSON {
				return p.PrintJSON(raw)
			}
			summary := report.Summary
			p.Table([]string{"POSTS", "VIEWS", "IMPRESSIONS", "REACH", "ENGAGEMENT", "SHARES", "FOLLOWERS"}, [][]string{{
				strconv.Itoa(summary.Published), summary.Views.String(), summary.Impressions.String(), summary.Reach.String(),
				summary.Engagement.String(), summary.Shares.String(), summary.Followers.String(),
			}})
			channels := make([][]string, len(report.Performance))
			for i, row := range report.Performance {
				followers := "-"
				if row.Followers != nil {
					followers = strconv.FormatInt(*row.Followers, 10)
				}
				channels[i] = []string{row.Platform, emptyDash(row.Username), strconv.Itoa(row.Published), row.Visibility.String(), row.Engagement.String(), followers, row.Status}
			}
			p.Printf("")
			p.Table([]string{"CHANNEL", "USERNAME", "POSTS", "SEEN", "ENGAGEMENT", "FOLLOWERS", "STATUS"}, channels)
			posts := make([][]string, len(report.Publications))
			for i, row := range report.Publications {
				engagement := measuredValue{Value: row.Engagement, Measured: row.EngagementMeasured}
				posts[i] = []string{row.PublicationID, row.PublishedAt, row.Visibility.String(), engagement.String(), preview(cmp.Or(row.Title, row.Excerpt), 60)}
			}
			p.Printf("")
			p.Table([]string{"POST", "PUBLISHED", "SEEN", "ENGAGEMENT", "TEXT"}, posts)
			if report.PublicationNextCursor != "" {
				p.Printf("%d posts in all. Next page: --cursor %s", report.PublicationTotal, report.PublicationNextCursor)
			}
			p.Printf("Collected: %s", emptyDash(report.LastSyncedAt))
			return nil
		},
	}
	filters.register(cmd, true)
	cmd.Flags().StringVar(&sort, "sort", "engagement", "order of the posts: engagement, views, visibility, newest, likes, comments or engagement_rate")
	cmd.Flags().IntVar(&limit, "limit", 10, "posts to list, from 1 to 100")
	cmd.Flags().StringVar(&cursor, "cursor", "", "continue a list with the previous publication_next_cursor")
	addAllPagesFlag(cmd)
	return cmd
}

func newAnalyticsPostCmd() *cobra.Command {
	return &cobra.Command{
		Use: "post <post-id>", Short: "Read one post's numbers on each channel", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, client, workspaceID, err := workspaceRuntime(cmd)
			if err != nil {
				return err
			}
			raw, post, err := api.Call[struct {
				Refreshing bool `json:"refreshing"`
				Renditions []struct {
					Platform     string             `json:"platform"`
					Username     string             `json:"username"`
					Metrics      map[string]float64 `json:"metrics"`
					ErrorMessage string             `json:"error_message"`
					LastSyncedAt string             `json:"last_synced_at"`
				} `json:"renditions"`
			}](cmd.Context(), client, http.MethodGet, "/analytics/publications/"+url.PathEscape(args[0]), url.Values{"workspace_id": {workspaceID}}, nil)
			if err != nil {
				return err
			}
			p := printerFrom(cfg)
			if cfg.AsJSON {
				return p.PrintJSON(raw)
			}
			rows := [][]string{}
			for _, variant := range post.Renditions {
				if len(variant.Metrics) == 0 {
					rows = append(rows, []string{variant.Platform, emptyDash(variant.Username), "-", cmp.Or(variant.ErrorMessage, "nothing collected yet"), emptyDash(variant.LastSyncedAt)})
				}
				for _, metric := range slices.Sorted(maps.Keys(variant.Metrics)) {
					rows = append(rows, []string{variant.Platform, emptyDash(variant.Username), metric, strconv.FormatFloat(variant.Metrics[metric], 'f', -1, 64), emptyDash(variant.LastSyncedAt)})
				}
			}
			p.Table([]string{"CHANNEL", "USERNAME", "METRIC", "VALUE", "COLLECTED"}, rows)
			if post.Refreshing {
				p.Printf("New numbers are being collected.")
			}
			return nil
		},
	}
}

type replyNumbers struct {
	Received int  `json:"received"`
	Answered int  `json:"answered"`
	Replied  int  `json:"replied"`
	Median   *int `json:"median_response_minutes"`
}

func (n replyNumbers) row(name string) []string {
	median := "-"
	if n.Median != nil {
		median = strconv.Itoa(*n.Median) + " min"
	}
	return []string{name, strconv.Itoa(n.Received), strconv.Itoa(n.Answered), strconv.Itoa(n.Replied), median}
}

func newAnalyticsRepliesCmd() *cobra.Command {
	var filters analyticsRange
	cmd := &cobra.Command{
		Use: "replies", Short: "Read how many comments came in and how fast they were answered", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, client, workspaceID, err := workspaceRuntime(cmd)
			if err != nil {
				return err
			}
			query, err := filters.query(cmd, client, workspaceID)
			if err != nil {
				return err
			}
			raw, report, err := api.Call[struct {
				Total     replyNumbers `json:"total"`
				Platforms []struct {
					Platform string `json:"platform"`
					replyNumbers
				} `json:"platforms"`
			}](cmd.Context(), client, http.MethodGet, "/analytics/inbox", query, nil)
			if err != nil {
				return err
			}
			rows := [][]string{report.Total.row("total")}
			for _, platform := range report.Platforms {
				rows = append(rows, platform.row(platform.Platform))
			}
			return printerFrom(cfg).ResultTable(raw, []string{"CHANNEL", "RECEIVED", "ANSWERED", "REPLIES SENT", "MEDIAN TIME"}, rows)
		},
	}
	filters.register(cmd, false)
	return cmd
}

func newAnalyticsExportCmd() *cobra.Command {
	var filters analyticsRange
	var format, path, groupBy, dataset, metrics, platforms, timezone string
	cmd := &cobra.Command{
		Use: "export", Short: "Save analytics as CSV, Excel or JSON", Args: cobra.NoArgs,
		Long: "Save the collected numbers to a file. Without --output, CSV and JSON go to standard output. An xlsx file holds every table and its charts.",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if path == "" && format == "xlsx" {
				return fmt.Errorf("--output is required for xlsx")
			}
			cfg, client, workspaceID, err := workspaceRuntime(cmd)
			if err != nil {
				return err
			}
			query, err := filters.query(cmd, client, workspaceID)
			if err != nil {
				return err
			}
			for name, value := range map[string]string{"format": format, "group_by": groupBy, "dataset": dataset, "metrics": metrics, "platforms": platforms, "timezone": timezone} {
				if value != "" {
					query.Set(name, value)
				}
			}
			file, err := client.Download(cmd.Context(), "/api/v1/analytics/export?"+query.Encode())
			if err != nil {
				return err
			}
			if path == "" {
				_, err := cfg.Stdout.Write(file)
				return err
			}
			if err := os.WriteFile(path, file, 0o600); err != nil {
				return err
			}
			return printerFrom(cfg).Resultf(map[string]any{"path": path, "format": format, "size": len(file)}, "Saved %s", path)
		},
	}
	filters.register(cmd, true)
	cmd.Flags().StringVar(&format, "format", "csv", "csv, xlsx or json")
	cmd.Flags().StringVarP(&path, "output", "o", "", "file to write")
	cmd.Flags().StringVar(&dataset, "dataset", "", "report, posts, daily or accounts; report follows --group-by")
	cmd.Flags().StringVar(&groupBy, "group-by", "", "post, day, week, month, platform or account")
	cmd.Flags().StringVar(&metrics, "metrics", "", "comma-separated metric columns; every measured one when omitted")
	cmd.Flags().StringVar(&platforms, "platforms", "", "comma-separated networks, for example youtube,tiktok")
	cmd.Flags().StringVar(&timezone, "timezone", "", "IANA time zone for dates; UTC when omitted")
	return cmd
}

func newAnalyticsRefreshCmd() *cobra.Command {
	return &cobra.Command{
		Use: "refresh [post-id]", Short: "Ask the networks for new numbers", Args: cobra.MaximumNArgs(1),
		Long: "Ask the networks for new numbers of the workspace, or of one post. They arrive over the next minutes. Networks asked in the last minutes are left out.",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, client, workspaceID, err := workspaceRuntime(cmd)
			if err != nil {
				return err
			}
			body := map[string]string{"workspace_id": workspaceID}
			if len(args) == 1 {
				body["publication_id"] = args[0]
			}
			raw, result, err := api.Call[struct {
				Message string `json:"message"`
			}](cmd.Context(), client, http.MethodPost, "/analytics/refresh", nil, body)
			if err != nil {
				return err
			}
			return printerFrom(cfg).Resultf(raw, "%s", result.Message)
		},
	}
}

func newAnalyticsAudienceCmd() *cobra.Command {
	return &cobra.Command{
		Use: "audience <account>", Short: "Show who follows an Instagram or Threads account", Args: cobra.ExactArgs(1),
		Long: "Show the age, gender, country and city of the followers of an Instagram or Threads account. The network gives no numbers below 100 followers.",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, client, workspaceID, err := workspaceRuntime(cmd)
			if err != nil {
				return err
			}
			accountID, err := resolveAccount(cmd, client, workspaceID, args[0])
			if err != nil {
				return err
			}
			raw, audience, err := api.Call[struct {
				Breakdowns []struct {
					By     string `json:"by"`
					Shares []struct {
						Value     string  `json:"value"`
						Followers int64   `json:"followers"`
						Percent   float64 `json:"percent"`
					} `json:"shares"`
				} `json:"breakdowns"`
			}](cmd.Context(), client, http.MethodGet, "/accounts/"+url.PathEscape(accountID)+"/audience", nil, nil)
			if err != nil {
				return err
			}
			if len(audience.Breakdowns) == 0 {
				return printerFrom(cfg).Resultf(raw, "The network gives no audience numbers for %s. It needs at least 100 followers.", args[0])
			}
			rows := [][]string{}
			for _, breakdown := range audience.Breakdowns {
				for _, share := range breakdown.Shares {
					rows = append(rows, []string{breakdown.By, share.Value, strconv.FormatInt(share.Followers, 10), strconv.FormatFloat(share.Percent, 'f', 1, 64) + "%"})
				}
			}
			return printerFrom(cfg).ResultTable(raw, []string{"BY", "VALUE", "FOLLOWERS", "SHARE"}, rows)
		},
	}
}
