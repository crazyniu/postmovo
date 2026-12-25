package analytics

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/platform"
	"github.com/uptrace/bun"
)

// PostMovo fork: the groupings the Analytics page draws its charts from. All
// of them cover the same published outputs as Summary.

// PostGroup is what a group of published outputs collected.
type PostGroup struct {
	Published       int                      `json:"published"`
	Metrics         map[string]MetricSummary `json:"metrics" doc:"Totals of likes, comments, shares, saves, clicks, views, impressions and reach, for those the networks report"`
	Engagement      MetricSummary            `json:"engagement"`
	RatedEngagement MetricSummary            `json:"rated_engagement"`
	RatedVisibility MetricSummary            `json:"rated_visibility"`
	Visibility      MetricSummary            `json:"visibility"`
}

type PostDay struct {
	Date     string `json:"date" doc:"The day the posts went out, in the Workspace timezone"`
	Platform string `json:"platform"`
	PostGroup
}

type PostFormat struct {
	Profile string `json:"profile"`
	PostGroup
}

type PostHour struct {
	Weekday int `json:"weekday" minimum:"0" maximum:"6" doc:"0 is Sunday"`
	Hour    int `json:"hour" minimum:"0" maximum:"23"`
	PostGroup
}

type PostChannel struct {
	AccountID string `json:"account_id"`
	PostGroup
}

type EngagementPace struct {
	Hours int     `json:"hours" doc:"Hours after publishing"`
	Share float64 `json:"share" doc:"Share of today's engagement reached by then, 0 to 1"`
}

type PostBreakdown struct {
	Days     []PostDay     `json:"days"`
	Formats  []PostFormat  `json:"formats"`
	Hours    []PostHour    `json:"hours"`
	Channels []PostChannel `json:"channels" doc:"Channels with posts, most posts first"`
	// Pace is empty until a post is a week old and was read more than once.
	Pace      []EngagementPace `json:"pace"`
	PacePosts int              `json:"pace_posts" doc:"How many posts Pace is measured on"`
}

// PreviousPeriod is the range of the same length just before the requested one.
type PreviousPeriod struct {
	RangeStart time.Time `json:"range_start"`
	RangeEnd   time.Time `json:"range_end"`
	Summary    Summary   `json:"summary"`
}

func (group *PostGroup) add(item ContentOverview) {
	group.Published++
	visibility := projectedVisibility(item)
	addVisibility(&group.Visibility, visibility)
	values := compatibleContentValues(item.Metrics, item.MetricMetadata)
	if platform.HasEngagementMetric(values) {
		addSummaryValue(&group.Engagement, platform.EngagementTotal(values))
		addRated(&group.RatedEngagement, &group.RatedVisibility, visibility, values)
	}
	if group.Metrics == nil {
		group.Metrics = map[string]MetricSummary{}
	}
	count := func(metric string, value int64, measured bool) {
		if !measured {
			return
		}
		total := group.Metrics[metric]
		addSummaryValue(&total, value)
		group.Metrics[metric] = total
	}
	likes, liked := values[platform.MetricLikes]
	if !liked {
		// Facebook videos and Discord have reactions instead.
		likes, liked = values[platform.MetricReactions]
	}
	count(platform.MetricLikes, likes, liked)
	shares, shared := timesShared(item.Metrics, item.MetricMetadata)
	count(platform.MetricShares, shares, shared)
	for _, metric := range []string{
		platform.MetricComments, platform.MetricSaves, platform.MetricClicks,
		platform.MetricViews, platform.MetricImpressions, platform.MetricReach,
	} {
		value, measured := values[metric]
		count(metric, value, measured)
	}
}

func buildPostBreakdown(content []ContentOverview, location *time.Location) PostBreakdown {
	type dayKey struct{ date, platform string }
	type hourKey struct{ weekday, hour int }
	days := map[dayKey]*PostDay{}
	formats := map[string]*PostFormat{}
	hours := map[hourKey]*PostHour{}
	channels := map[string]*PostChannel{}
	for _, item := range content {
		at := item.PublishedAt.In(location)

		day := dayKey{at.Format(time.DateOnly), item.Platform}
		if days[day] == nil {
			days[day] = &PostDay{Date: day.date, Platform: day.platform}
		}
		days[day].add(item)

		if formats[item.ContentProfile] == nil {
			formats[item.ContentProfile] = &PostFormat{Profile: item.ContentProfile}
		}
		formats[item.ContentProfile].add(item)

		hour := hourKey{int(at.Weekday()), at.Hour()}
		if hours[hour] == nil {
			hours[hour] = &PostHour{Weekday: hour.weekday, Hour: hour.hour}
		}
		hours[hour].add(item)

		if channels[item.AccountID] == nil {
			channels[item.AccountID] = &PostChannel{AccountID: item.AccountID}
		}
		channels[item.AccountID].add(item)
	}
	result := PostBreakdown{
		Days: make([]PostDay, 0, len(days)), Formats: make([]PostFormat, 0, len(formats)),
		Hours: make([]PostHour, 0, len(hours)), Channels: make([]PostChannel, 0, len(channels)), Pace: []EngagementPace{},
	}
	for _, day := range days {
		result.Days = append(result.Days, *day)
	}
	sort.Slice(result.Days, func(i, j int) bool {
		if result.Days[i].Date != result.Days[j].Date {
			return result.Days[i].Date < result.Days[j].Date
		}
		return result.Days[i].Platform < result.Days[j].Platform
	})
	for _, format := range formats {
		result.Formats = append(result.Formats, *format)
	}
	sort.Slice(result.Formats, func(i, j int) bool {
		if result.Formats[i].Published != result.Formats[j].Published {
			return result.Formats[i].Published > result.Formats[j].Published
		}
		return result.Formats[i].Profile < result.Formats[j].Profile
	})
	for _, hour := range hours {
		result.Hours = append(result.Hours, *hour)
	}
	sort.Slice(result.Hours, func(i, j int) bool {
		if result.Hours[i].Weekday != result.Hours[j].Weekday {
			return result.Hours[i].Weekday < result.Hours[j].Weekday
		}
		return result.Hours[i].Hour < result.Hours[j].Hour
	})
	for _, channel := range channels {
		result.Channels = append(result.Channels, *channel)
	}
	sort.Slice(result.Channels, func(i, j int) bool {
		if result.Channels[i].Published != result.Channels[j].Published {
			return result.Channels[i].Published > result.Channels[j].Published
		}
		return result.Channels[i].AccountID < result.Channels[j].AccountID
	})
	return result
}

// paceHours are the ages the engagement pace is reported at.
var paceHours = []int{6, 12, 24, 48, 7 * 24, 30 * 24}

// pacePostLimit bounds how many posts the pace is measured on, newest first.
const pacePostLimit = 200

type engagementRead struct {
	age   time.Duration
	total int64
}

// engagementPace reports how much of their engagement posts had some hours
// after they went out. Only posts older than a week count, because a young post
// is still collecting.
func (s *Service) engagementPace(ctx context.Context, workspaceID string, content []ContentOverview, now time.Time) ([]EngagementPace, int, error) {
	grown := make([]ContentOverview, 0, len(content))
	for _, item := range content {
		if item.Engagement > 0 && item.RenditionID != "" && now.Sub(item.PublishedAt) >= firstWeek {
			grown = append(grown, item)
		}
	}
	if len(grown) == 0 {
		return []EngagementPace{}, 0, nil
	}
	sort.SliceStable(grown, func(i, j int) bool { return grown[i].PublishedAt.After(grown[j].PublishedAt) })
	grown = grown[:min(len(grown), pacePostLimit)]
	publishedAt := make(map[string]time.Time, len(grown))
	ids := make([]string, 0, len(grown))
	for _, item := range grown {
		publishedAt[item.RenditionID] = item.PublishedAt
		ids = append(ids, item.RenditionID)
	}
	var snapshots []models.AnalyticsRenditionSnapshot
	if err := s.db.NewSelect().Model(&snapshots).
		Column("rendition_id", "platform", "metrics_json", "metric_metadata_json", "captured_at").
		Where("workspace_id = ?", workspaceID).
		Where("rendition_id IN (?)", bun.List(ids)).
		Order("rendition_id", "captured_at").
		Scan(ctx); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, 0, fmt.Errorf("list engagement pace snapshots: %w", err)
	}
	reads := map[string][]engagementRead{}
	for _, snapshot := range snapshots {
		values, metadata := decodeAnalyticsMetrics(snapshot.MetricsJSON, snapshot.MetricMetadataJSON, platform.AnalyticsMetricSubjectContent, snapshot.Platform)
		compatible := compatibleContentValues(values, metadata)
		age := snapshot.CapturedAt.Sub(publishedAt[snapshot.RenditionID])
		if age <= 0 || !platform.HasEngagementMetric(compatible) {
			continue
		}
		reads[snapshot.RenditionID] = append(reads[snapshot.RenditionID], engagementRead{age, platform.EngagementTotal(compatible)})
	}
	pace, posts := paceOf(reads)
	return pace, posts, nil
}

// paceOf averages the posts' own curves, so one big post does not decide the
// result. Between two reads a post is taken to have grown evenly.
func paceOf(reads map[string][]engagementRead) ([]EngagementPace, int) {
	sums := make([]float64, len(paceHours))
	posts := 0
	for _, post := range reads {
		// A post first read days later says nothing about its first hours.
		if len(post) < 2 || post[0].age > day || post[len(post)-1].total <= 0 {
			continue
		}
		posts++
		for index, hours := range paceHours {
			sums[index] += shareAt(post, time.Duration(hours)*time.Hour)
		}
	}
	if posts == 0 {
		return []EngagementPace{}, 0
	}
	pace := make([]EngagementPace, 0, len(paceHours))
	for index, hours := range paceHours {
		pace = append(pace, EngagementPace{Hours: hours, Share: sums[index] / float64(posts)})
	}
	return pace, posts
}

func shareAt(post []engagementRead, age time.Duration) float64 {
	final := float64(post[len(post)-1].total)
	before := engagementRead{}
	for _, read := range post {
		if read.age >= age {
			grown := float64(read.total-before.total) * float64(age-before.age) / float64(read.age-before.age)
			return min(1, max(0, (float64(before.total)+grown)/final))
		}
		before = read
	}
	return 1
}

// previousPeriod sums up the posts of the same number of days before the range.
// All time has nothing before it.
func (s *Service) previousPeriod(
	ctx context.Context,
	workspaceID string,
	days int,
	options OverviewOptions,
	start, end time.Time,
	accountByID map[string]models.SocialAccount,
	now time.Time,
) (*PreviousPeriod, error) {
	if days == 0 && options.From == "" {
		return nil, nil
	}
	before := start.Add(-end.Sub(start))
	content, err := s.loadManagedContent(ctx, workspaceID, before, start, options.AccountIDs, options.TagIDs, accountByID, now)
	if err != nil {
		return nil, err
	}
	summary := summarizeWholeAccountContent(content)
	summary.FollowerScope = "account_wide"
	return &PreviousPeriod{RangeStart: before, RangeEnd: start, Summary: summary}, nil
}

func (s *Service) addPostmovoBreakdown(
	ctx context.Context,
	workspaceID string,
	days int,
	options OverviewOptions,
	accountByID map[string]models.SocialAccount,
	content []ContentOverview,
	location *time.Location,
	result *Overview,
) error {
	// Further pages of posts and exports have no use for it.
	if options.Cursor != "" || options.Unpaged {
		return nil
	}
	breakdown := buildPostBreakdown(content, location)
	var err error
	if breakdown.Pace, breakdown.PacePosts, err = s.engagementPace(ctx, workspaceID, content, result.GeneratedAt); err != nil {
		return err
	}
	result.Breakdown = &breakdown
	result.Previous, err = s.previousPeriod(ctx, workspaceID, days, options, result.RangeStart, result.RangeEnd, accountByID, result.GeneratedAt)
	return err
}
