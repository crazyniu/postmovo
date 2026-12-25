package handlers

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/openpost/backend/internal/platform"
	analyticsservice "github.com/openpost/backend/internal/services/analytics"
)

const (
	mcpToolAnalytics         = "get_analytics"
	mcpToolDeleteFromNetwork = "delete_post_from_network"
	mcpBestTimes             = 5
)

// SetAnalytics gives the tools the REST analytics handler. Without it
// get_analytics reports that analytics are unavailable.
func (h *MCPHandler) SetAnalytics(handler *AnalyticsHandler) { h.analytics = handler }

// MCPAnalyticsNumbers is exported so that its fields enter the schemas that embed
// it. It leaves a number out when no network reported it, so a
// missing number is never read as zero.
type MCPAnalyticsNumbers struct {
	Published      int      `json:"published" doc:"Published variants: one post on three channels counts three"`
	Views          *int64   `json:"views,omitempty" doc:"Views, or impressions where the network reports those"`
	Engagement     *int64   `json:"engagement,omitempty" doc:"Likes, comments, shares, saves and clicks, as far as the network reports them"`
	EngagementRate *float64 `json:"engagement_rate,omitempty" doc:"Engagement per 100 views, over the posts whose network reports both"`
}

type mcpAnalyticsTotals struct {
	MCPAnalyticsNumbers
	Posts          int    `json:"posts" doc:"Distinct posts published in the range"`
	Followers      *int64 `json:"followers,omitempty" doc:"Followers of the channels now"`
	FollowerChange *int64 `json:"follower_change,omitempty" doc:"Followers won or lost in the range"`
}

type mcpAnalyticsChannel struct {
	MCPAnalyticsNumbers
	AccountID      string `json:"account_id"`
	Platform       string `json:"platform"`
	Username       string `json:"username"`
	Followers      *int64 `json:"followers,omitempty"`
	FollowerChange *int64 `json:"follower_change,omitempty"`
	Status         string `json:"status" doc:"State of the last collection of numbers"`
	Error          string `json:"error,omitempty" doc:"Why the numbers could not be collected"`
}

type mcpAnalyticsVariant struct {
	AccountID string                   `json:"account_id"`
	Platform  string                   `json:"platform"`
	Username  string                   `json:"username"`
	URL       string                   `json:"url,omitempty"`
	Metrics   platform.AnalyticsValues `json:"metrics"`
	Error     string                   `json:"error,omitempty"`
}

type mcpAnalyticsPost struct {
	PostID      string                `json:"post_id"`
	Title       string                `json:"title,omitempty"`
	Excerpt     string                `json:"excerpt,omitempty"`
	PublishedAt time.Time             `json:"published_at"`
	Views       *int64                `json:"views,omitempty"`
	Engagement  *int64                `json:"engagement,omitempty"`
	Variants    []mcpAnalyticsVariant `json:"variants"`
}

type mcpAnalyticsHour struct {
	Weekday           string  `json:"weekday"`
	Hour              int     `json:"hour" doc:"0 to 23 in the workspace time zone"`
	Published         int     `json:"published"`
	EngagementPerPost float64 `json:"engagement_per_post"`
}

type mcpAnalyticsReport struct {
	RangeStart   time.Time             `json:"range_start,omitempty,omitzero"`
	RangeEnd     time.Time             `json:"range_end,omitempty,omitzero"`
	LastSyncedAt time.Time             `json:"last_synced_at,omitempty,omitzero" doc:"When a network was last asked for numbers"`
	Totals       mcpAnalyticsTotals    `json:"totals"`
	Previous     *MCPAnalyticsNumbers  `json:"previous,omitempty" doc:"The period of the same length before the range"`
	Channels     []mcpAnalyticsChannel `json:"channels"`
	Posts        []mcpAnalyticsPost    `json:"posts" doc:"The posts in the chosen order"`
	NextCursor   string                `json:"next_cursor,omitempty"`
	BestTimes    []mcpAnalyticsHour    `json:"best_times" doc:"Hours whose posts had the most engagement, best first. Judge them by how many posts they rest on"`
}

func mcpAnalyticsTool() mcpPostMovoTool {
	return mcpPostMovoTool{
		name: mcpToolAnalytics, title: "Get analytics", mode: mcpOperationQuery,
		description: "Read how a workspace's posts did in a period: totals with the period before, each channel, the top posts and the best hours to post. Returns only what the networks reported; a missing number was not reported and is not zero. Reads stored numbers and calls no network. Use get_post_metrics for one post and get_link_report for link clicks.",
		status:      mcpToolStatus{Invoking: "Loading analytics", Invoked: "Analytics loaded"},
		properties: map[string]any{
			"days":        map[string]any{"type": "integer", "enum": []int{0, 7, 30, 90, 365}, "description": "Period up to today; 0 is all time. Defaults to 30. Leave out when from and to are given."},
			"from":        mcpTextProperty("First day, YYYY-MM-DD in the workspace time zone. Needs to."),
			"to":          mcpTextProperty("Last day, YYYY-MM-DD in the workspace time zone. Needs from."),
			"account_ids": mcpIDListProperty(100, "Only these channels, by the IDs from list_accounts."),
			"tag_ids":     mcpIDListProperty(50, "Only posts with any of these tags, by the IDs from list_tags."),
			"sort":        map[string]any{"type": "string", "enum": []string{"engagement", "views", "newest", "likes", "comments", "engagement_rate"}, "description": "Order of posts. Defaults to engagement."},
			"limit":       map[string]any{"type": "integer", "minimum": 1, "maximum": 50, "description": "Posts to return. Defaults to 10."},
			"cursor":      mcpTextProperty("next_cursor of the previous answer. Repeat the other arguments unchanged. best_times and previous come with the first page only."),
		},
		output: mcpAuthoringSchema[mcpAnalyticsReport],
		run:    (*MCPHandler).readMCPAnalytics,
	}
}

func (h *MCPHandler) readMCPAnalytics(ctx context.Context, args map[string]any) (any, string, error) {
	input, err := mcpToolInput[struct {
		WorkspaceID string   `json:"workspace_id"`
		Days        *int     `json:"days"`
		From        string   `json:"from"`
		To          string   `json:"to"`
		AccountIDs  []string `json:"account_ids"`
		TagIDs      []string `json:"tag_ids"`
		Sort        string   `json:"sort"`
		Limit       int      `json:"limit"`
		Cursor      string   `json:"cursor"`
	}](args)
	if err != nil {
		return nil, "", err
	}
	if h.analytics == nil {
		return nil, "", huma.Error503ServiceUnavailable("Analytics are unavailable.")
	}
	days := 30
	if input.Days != nil {
		days = *input.Days
	}
	out, err := h.analytics.getOverview(ctx, &GetAnalyticsOverviewInput{
		WorkspaceID: input.WorkspaceID, Days: days, From: input.From, To: input.To,
		AccountIDs: strings.Join(input.AccountIDs, ","), TagIDs: strings.Join(input.TagIDs, ","),
		Sort: cmp.Or(input.Sort, "engagement"), Limit: cmp.Or(input.Limit, 10), Cursor: input.Cursor,
	})
	if err != nil {
		return nil, "", err
	}
	report := mcpAnalyticsFromOverview(out.Body)
	return report, fmt.Sprintf("%d post(s) in the period.", report.Totals.Posts), nil
}

func mcpAnalyticsFromOverview(overview analyticsservice.Overview) mcpAnalyticsReport {
	summary := overview.Summary
	report := mcpAnalyticsReport{
		RangeStart: overview.RangeStart, RangeEnd: overview.RangeEnd, LastSyncedAt: overview.LastSyncedAt,
		Totals: mcpAnalyticsTotals{
			MCPAnalyticsNumbers: mcpAnalyticsSummary(summary), Posts: overview.PublicationTotal,
			Followers: mcpMeasured(summary.Followers), FollowerChange: summary.Followers.Delta,
		},
		Channels: []mcpAnalyticsChannel{}, Posts: []mcpAnalyticsPost{}, BestTimes: []mcpAnalyticsHour{},
		NextCursor: overview.PublicationNextCursor,
	}
	if overview.Previous != nil {
		previous := mcpAnalyticsSummary(overview.Previous.Summary)
		report.Previous = &previous
	}
	errorsByAccount := map[string]string{}
	for _, account := range overview.Accounts {
		errorsByAccount[account.ID] = account.ErrorMessage
	}
	for _, channel := range overview.Performance {
		report.Channels = append(report.Channels, mcpAnalyticsChannel{
			MCPAnalyticsNumbers: mcpNumbers(channel.Published, channel.Visibility, channel.Engagement, channel.RatedEngagement, channel.RatedVisibility),
			AccountID:           channel.AccountID, Platform: channel.Platform, Username: channel.Username,
			Followers: channel.Followers, FollowerChange: channel.FollowerDelta,
			Status: channel.Status, Error: errorsByAccount[channel.AccountID],
		})
	}
	for _, post := range overview.Publications {
		item := mcpAnalyticsPost{
			PostID: post.PublicationID, Title: post.Title, Excerpt: post.Excerpt, PublishedAt: post.PublishedAt,
			Views: mcpMeasured(post.Visibility), Variants: make([]mcpAnalyticsVariant, 0, len(post.Renditions)),
		}
		if post.EngagementMeasured > 0 {
			item.Engagement = &post.Engagement
		}
		for _, variant := range post.Renditions {
			metrics := variant.Metrics
			if metrics == nil {
				metrics = platform.AnalyticsValues{}
			}
			item.Variants = append(item.Variants, mcpAnalyticsVariant{
				AccountID: variant.AccountID, Platform: variant.Platform, Username: variant.Username,
				URL: variant.ExternalURL, Metrics: metrics, Error: variant.ErrorMessage,
			})
		}
		report.Posts = append(report.Posts, item)
	}
	if overview.Breakdown != nil {
		report.BestTimes = mcpBestHours(overview.Breakdown.Hours)
	}
	return report
}

func mcpBestHours(hours []analyticsservice.PostHour) []mcpAnalyticsHour {
	best := []mcpAnalyticsHour{}
	for _, hour := range hours {
		if hour.Engagement.Measured == 0 {
			continue
		}
		best = append(best, mcpAnalyticsHour{
			Weekday: time.Weekday(hour.Weekday).String(), Hour: hour.Hour, Published: hour.Published,
			EngagementPerPost: float64(hour.Engagement.Value) / float64(hour.Engagement.Measured),
		})
	}
	slices.SortStableFunc(best, func(a, b mcpAnalyticsHour) int {
		return cmp.Compare(b.EngagementPerPost, a.EngagementPerPost)
	})
	return best[:min(len(best), mcpBestTimes)]
}

func mcpAnalyticsSummary(summary analyticsservice.Summary) MCPAnalyticsNumbers {
	return mcpNumbers(summary.Published, summary.Visibility, summary.Engagement, summary.RatedEngagement, summary.RatedVisibility)
}

func mcpNumbers(published int, views, engagement, rated, ratedVisibility analyticsservice.MetricSummary) MCPAnalyticsNumbers {
	numbers := MCPAnalyticsNumbers{Published: published, Views: mcpMeasured(views), Engagement: mcpMeasured(engagement)}
	if rated.Measured > 0 && ratedVisibility.Value > 0 {
		rate := 100 * float64(rated.Value) / float64(ratedVisibility.Value)
		numbers.EngagementRate = &rate
	}
	return numbers
}

func mcpMeasured(metric analyticsservice.MetricSummary) *int64 {
	if metric.Measured == 0 {
		return nil
	}
	return &metric.Value
}
