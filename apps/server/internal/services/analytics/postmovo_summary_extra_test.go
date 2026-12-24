package analytics

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/platform"
)

func TestPostmovoSummaryAddsSharesAndWatchTime(t *testing.T) {
	lifetime := platform.AnalyticsMetricMetadata{Unit: platform.AnalyticsMetricUnitCount, Aggregation: platform.AnalyticsMetricAggregationLifetimeTotal}
	periodCount := platform.AnalyticsMetricMetadata{Unit: platform.AnalyticsMetricUnitCount, Aggregation: platform.AnalyticsMetricAggregationReportingPeriodTotal}
	periodMillis := platform.AnalyticsMetricMetadata{Unit: platform.AnalyticsMetricUnitMilliseconds, Aggregation: platform.AnalyticsMetricAggregationReportingPeriodTotal}

	var summary Summary
	// A Facebook post: lifetime shares, no watch time.
	addPostmovoSummary(&summary,
		platform.AnalyticsValues{platform.MetricShares: 4},
		map[string]platform.AnalyticsMetricMetadata{platform.MetricShares: lifetime})
	// A Threads post: shared, reposted and quoted, still one post.
	addPostmovoSummary(&summary,
		platform.AnalyticsValues{platform.MetricShares: 1, platform.MetricReposts: 5, platform.MetricQuotes: 2},
		map[string]platform.AnalyticsMetricMetadata{
			platform.MetricShares:  lifetime,
			platform.MetricReposts: lifetime,
			platform.MetricQuotes:  lifetime,
		})
	// A YouTube video: report-period shares and watch time.
	addPostmovoSummary(&summary,
		platform.AnalyticsValues{platform.MetricReportShares: 3, platform.MetricEstimatedWatchTime: 120_000},
		map[string]platform.AnalyticsMetricMetadata{
			platform.MetricReportShares:       periodCount,
			platform.MetricEstimatedWatchTime: periodMillis,
		})
	// An Instagram reel: lifetime watch time.
	addPostmovoSummary(&summary,
		platform.AnalyticsValues{platform.MetricEstimatedWatchTime: 30_000},
		map[string]platform.AnalyticsMetricMetadata{platform.MetricEstimatedWatchTime: {Unit: platform.AnalyticsMetricUnitMilliseconds, Aggregation: platform.AnalyticsMetricAggregationLifetimeTotal}})
	// Watch time in an unexpected unit is not mixed in.
	addPostmovoSummary(&summary,
		platform.AnalyticsValues{platform.MetricEstimatedWatchTime: 9},
		map[string]platform.AnalyticsMetricMetadata{platform.MetricEstimatedWatchTime: periodCount})

	require.Equal(t, MetricSummary{Value: 15, Measured: 3}, summary.Shares)
	require.Equal(t, MetricSummary{Value: 150_000, Measured: 2}, summary.WatchTime)
}
