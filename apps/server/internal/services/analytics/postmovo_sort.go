package analytics

import "github.com/openpost/backend/internal/platform"

// PostMovo fork: the per-post table on a channel's Insights sorts by likes,
// comments and engagement rate as well as by views and engagement.
func isPostmovoContentSort(order string) bool {
	return order == "likes" || order == "comments" || order == "engagement_rate"
}

// The value a PostMovo sort orders by, and whether the post has it.
func postmovoContentSortValue(item ContentOverview, order string) (float64, bool) {
	count := func(metric string) (int64, bool) {
		return compatibleCountMetricValue(item.Metrics, item.MetricMetadata, metric, platform.AnalyticsMetricAggregationLifetimeTotal)
	}
	switch order {
	case "likes":
		value, ok := count(platform.MetricLikes)
		if !ok {
			// Facebook videos and Discord have reactions instead.
			value, ok = count(platform.MetricReactions)
		}
		return float64(value), ok
	case "comments":
		value, ok := count(platform.MetricComments)
		return float64(value), ok
	case "engagement_rate":
		visibility := projectedVisibility(item)
		if visibility == nil || visibility.Value <= 0 {
			return 0, false
		}
		return float64(item.Engagement) / float64(visibility.Value), true
	}
	return 0, false
}
