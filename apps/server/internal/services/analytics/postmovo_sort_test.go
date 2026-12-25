package analytics

import (
	"fmt"
	"testing"
	"time"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/platform"
	"github.com/openpost/backend/internal/testdb"
	"github.com/stretchr/testify/require"
)

// PostMovo fork: a channel's per-post table sorts by likes, comments and
// engagement rate.
func TestOverviewSortsPostsByLikesCommentsAndEngagementRate(t *testing.T) {
	t.Parallel()
	db := testdb.New(t)
	now := time.Date(2026, 10, 14, 12, 0, 0, 0, time.UTC)
	count := `{"unit":"count","aggregation":"lifetime_total","source":"provider"}`
	metadata := fmt.Sprintf(`{"views":%s,"likes":%s,"comments":%s}`, count, count, count)
	insert := func(row any) {
		_, err := db.NewInsert().Model(row).Exec(t.Context())
		require.NoError(t, err)
	}
	insert(&models.User{ID: "user", Email: "user@example.com", PasswordHash: "hash"})
	insert(&models.Organization{ID: "organization", Name: "Analytics"})
	insert(&models.Workspace{ID: "workspace", OrganizationID: "organization", Name: "Analytics"})
	insert(&models.SocialAccount{ID: "account", WorkspaceID: "workspace", Platform: "test", AccountUsername: "person", IsActive: true, AccessTokenEnc: []byte("fixture-token")})
	posts := map[string]string{
		"steady":  `{"views":100,"likes":5,"comments":9}`,
		"loved":   `{"views":10,"likes":8,"comments":1}`,
		"popular": `{"views":1000,"likes":20,"comments":0}`,
	}
	for id, metrics := range posts {
		insert(&models.Publication{ID: id, WorkspaceID: "workspace", CreatedByID: "user", Status: models.PublicationStatusPublished, ActualRunAt: now.Add(-24 * time.Hour), Title: id})
		insert(&models.Rendition{ID: id, PublicationID: id, SocialAccountID: "account", Platform: "test", Status: models.RenditionStatusPublished})
		insert(&models.AnalyticsSyncState{ID: stateID(subjectRendition, id), WorkspaceID: "workspace", SubjectType: subjectRendition, SubjectID: id, SocialAccountID: "account", Platform: "test", Status: "ready", MetricsJSON: metrics, MetricMetadataJSON: metadata, LastSuccessAt: now.Add(-time.Hour)})
	}
	service := NewService(db, nil)
	service.now = func() time.Time { return now }
	service.SetProvider("test", &fakeAnalyticsAdapter{support: platform.AnalyticsSupport{Account: true, Content: true}})

	order := func(sort string) []string {
		overview, err := service.OverviewWithOptions(t.Context(), "workspace", 7, OverviewOptions{AccountID: "account", Sort: sort, Limit: 10})
		require.NoError(t, err)
		require.Len(t, overview.Content, 3)
		ids := make([]string, 0, len(overview.Content))
		for _, item := range overview.Content {
			ids = append(ids, item.RenditionID)
		}
		return ids
	}
	require.Equal(t, []string{"popular", "loved", "steady"}, order("likes"))
	require.Equal(t, []string{"steady", "loved", "popular"}, order("comments"))
	require.Equal(t, []string{"loved", "steady", "popular"}, order("engagement_rate"))
}

func TestReactionsStandInForLikesWhenSorting(t *testing.T) {
	t.Parallel()
	value, ok := postmovoContentSortValue(ContentOverview{
		Metrics: platform.AnalyticsValues{platform.MetricReactions: 7},
		MetricMetadata: map[string]platform.AnalyticsMetricMetadata{
			platform.MetricReactions: {Unit: platform.AnalyticsMetricUnitCount, Aggregation: platform.AnalyticsMetricAggregationLifetimeTotal},
		},
	}, "likes")
	require.True(t, ok)
	require.InDelta(t, 7, value, 0)
}

// X and LinkedIn report impressions, never views, and Telegram reports neither.
func TestEngagementRateCoversOnlyPostsThatReportVisibility(t *testing.T) {
	t.Parallel()
	count := platform.AnalyticsMetricMetadata{Unit: platform.AnalyticsMetricUnitCount, Aggregation: platform.AnalyticsMetricAggregationLifetimeTotal}
	post := func(id, provider string, values platform.AnalyticsValues) ContentOverview {
		metadata := map[string]platform.AnalyticsMetricMetadata{}
		for metric := range values {
			metadata[metric] = count
		}
		return ContentOverview{
			AccountID: provider, Platform: provider, PublicationID: id, Reference: ContentReference{RenditionID: id},
			Metrics: values, MetricMetadata: metadata, Engagement: platform.EngagementTotal(values),
		}
	}
	content := []ContentOverview{
		post("seen", "x", platform.AnalyticsValues{platform.MetricImpressions: 1000, platform.MetricLikes: 10}),
		post("viewed", "threads", platform.AnalyticsValues{platform.MetricViews: 100, platform.MetricLikes: 5}),
		post("unseen", "telegram", platform.AnalyticsValues{platform.MetricLikes: 500}),
	}
	projectContentVisibility(content)

	summary := summarizeWholeAccountContent(content)
	require.Equal(t, MetricSummary{Value: 515, Measured: 3}, summary.Engagement)
	require.Equal(t, MetricSummary{Value: 1100, Measured: 2}, summary.Visibility)
	require.Equal(t, MetricSummary{Value: 15, Measured: 2}, summary.RatedEngagement)
	for _, row := range buildAccountPerformance(content, nil) {
		if row.Platform == "telegram" {
			require.Zero(t, row.RatedEngagement)
		} else {
			require.Equal(t, row.Engagement, row.RatedEngagement)
		}
	}

	orderContentOverviews(content, "engagement_rate")
	require.Equal(t, []string{"viewed", "seen", "unseen"}, []string{content[0].PublicationID, content[1].PublicationID, content[2].PublicationID})
}

func TestPairedVisibilityExcludesPostsWithoutEngagement(t *testing.T) {
	t.Parallel()
	count := platform.AnalyticsMetricMetadata{Unit: platform.AnalyticsMetricUnitCount, Aggregation: platform.AnalyticsMetricAggregationLifetimeTotal}
	post := func(id string, values platform.AnalyticsValues) ContentOverview {
		metadata := map[string]platform.AnalyticsMetricMetadata{}
		for metric := range values {
			metadata[metric] = count
		}
		return ContentOverview{AccountID: "account", Platform: "x", PublicationID: id,
			Reference: ContentReference{RenditionID: id}, Metrics: values, MetricMetadata: metadata}
	}
	content := []ContentOverview{
		post("both", platform.AnalyticsValues{platform.MetricImpressions: 100, platform.MetricLikes: 10}),
		post("visibility-only", platform.AnalyticsValues{platform.MetricImpressions: 900}),
		post("zero engagement", platform.AnalyticsValues{platform.MetricImpressions: 50, platform.MetricLikes: 0}),
		post("engagement-only", platform.AnalyticsValues{platform.MetricLikes: 200}),
	}
	projectContentVisibility(content)
	summary := summarizeWholeAccountContent(content)
	require.Equal(t, MetricSummary{Value: 1050, Measured: 3}, summary.Visibility)
	require.Equal(t, MetricSummary{Value: 150, Measured: 2}, summary.RatedVisibility)
	require.Equal(t, MetricSummary{Value: 10, Measured: 2}, summary.RatedEngagement)
	rows := buildAccountPerformance(content, nil)
	require.Len(t, rows, 1)
	require.Equal(t, summary.RatedVisibility, rows[0].RatedVisibility)
	require.Equal(t, summary.RatedEngagement, rows[0].RatedEngagement)
}
