package analytics

import "github.com/openpost/backend/internal/platform"

// PostMovo fork: shares and watch time on Insights' summary, summed over the
// same published outputs as views and reach. A network that reports shares as
// a lifetime count uses that; YouTube reports them, and watch time, as totals
// over its report period instead.
func addPostmovoSummary(
	summary *Summary,
	values platform.AnalyticsValues,
	metadata map[string]platform.AnalyticsMetricMetadata,
) {
	if value, ok := metricWith(values, metadata, platform.MetricShares,
		platform.AnalyticsMetricUnitCount, platform.AnalyticsMetricAggregationLifetimeTotal); ok {
		addSummaryValue(&summary.Shares, value)
	} else if value, ok := metricWith(values, metadata, platform.MetricReportShares,
		platform.AnalyticsMetricUnitCount, platform.AnalyticsMetricAggregationReportingPeriodTotal); ok {
		addSummaryValue(&summary.Shares, value)
	}
	if value, ok := metricWith(values, metadata, platform.MetricEstimatedWatchTime,
		platform.AnalyticsMetricUnitMilliseconds, platform.AnalyticsMetricAggregationReportingPeriodTotal); ok {
		addSummaryValue(&summary.WatchTime, value)
	}
}

func metricWith(
	values platform.AnalyticsValues,
	metadata map[string]platform.AnalyticsMetricMetadata,
	metric string,
	unit platform.AnalyticsMetricUnit,
	aggregation platform.AnalyticsMetricAggregation,
) (int64, bool) {
	value, ok := values[metric]
	if !ok {
		return 0, false
	}
	meta, ok := metadata[metric]
	if !ok || !platform.AnalyticsMetricCompatible(meta, unit, aggregation) {
		return 0, false
	}
	return value, true
}

func addSummaryValue(summary *MetricSummary, value int64) {
	summary.Value += value
	summary.Measured++
}
