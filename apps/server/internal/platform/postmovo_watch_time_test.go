package platform

import (
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMetaVideosReportTheirWatchTime(t *testing.T) {
	originalClient := httpClient
	defer func() { httpClient = originalClient }()
	var asked []string
	httpClient = &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		if !strings.HasSuffix(req.URL.Path, "insights") {
			return jsonResponse(req, `{}`), nil
		}
		asked = strings.Split(req.URL.Query().Get("metric"), ",")
		data := make([]string, 0, len(asked))
		for _, metric := range asked {
			switch {
			case strings.Contains(metric, "avg"):
				data = append(data, `{"name":"`+metric+`","values":[{"value":16350}]}`)
			case strings.Contains(metric, "time"):
				data = append(data, `{"name":"`+metric+`","values":[{"value":981000}]}`)
			}
		}
		return jsonResponse(req, `{"data":[`+strings.Join(data, ",")+`]}`), nil
	})}
	instagram, facebook := NewInstagramAdapter("", "", ""), NewFacebookAdapter("", "", "")
	for name, test := range map[string]struct {
		adapter AnalyticsAdapter
		request ContentAnalyticsRequest
	}{
		"Instagram reel":      {instagram, ContentAnalyticsRequest{ExternalIDs: []string{"1"}, OutputProfile: "instagram.reel"}},
		"Facebook reel":       {facebook, ContentAnalyticsRequest{ExternalIDs: []string{"1"}, OutputProfile: "facebook.reel"}},
		"Facebook long video": {facebook, ContentAnalyticsRequest{ExternalIDs: []string{"1"}, OutputProfile: "facebook.video"}},
	} {
		t.Run(name, func(t *testing.T) {
			values, err := test.adapter.FetchContentAnalytics(t.Context(), "token", test.request)
			require.NoError(t, err)
			require.Equal(t, int64(16_350), values[MetricAverageViewDuration])
			require.Equal(t, int64(981_000), values[MetricEstimatedWatchTime])
		})
	}

	_, err := instagram.FetchContentAnalytics(t.Context(), "token", ContentAnalyticsRequest{ExternalIDs: []string{"1"}, OutputProfile: "instagram.feed"})
	require.NoError(t, err)
	require.Equal(t, []string{"views", "reach", "saved", "shares"}, asked, "a picture has no watch time")

	meta, ok := LegacyAnalyticsMetricMetadata(AnalyticsMetricSubjectContent, MetricEstimatedWatchTime, "instagram")
	require.True(t, ok)
	require.Equal(t, AnalyticsMetricUnitMilliseconds, meta.Unit)
}
