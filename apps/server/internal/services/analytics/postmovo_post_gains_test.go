package analytics

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGainsBetweenDistantReadsAreSharedOverTheirDays(t *testing.T) {
	t.Parallel()
	gains := newPostGains("2026-11-03")
	first := DailyBreakdownItem{Key: "post-1", Label: "Launch", Platform: "youtube", AccountID: "account", PublicationID: "post-1"}
	second := DailyBreakdownItem{Key: "post-2", Label: "Update", Platform: "youtube", AccountID: "account", PublicationID: "post-2"}
	// Read on two days in a row: the day's gain belongs to the post.
	gains.add(first, "channel", 40, "2026-11-04", "2026-11-05")
	// Read on the 1st and again on the 5th; the 2nd lies before the range.
	gains.add(second, "channel", 10, "2026-11-01", "2026-11-05")
	gains.add(first, "channel", 9, "2026-11-02", "2026-11-05")

	points := gains.points()
	require.Len(t, points, 3)
	values := map[string]int64{}
	for _, point := range points {
		values[point.Date] = point.Value
	}
	require.Equal(t, map[string]int64{"2026-11-03": 3 + 3, "2026-11-04": 2 + 3, "2026-11-05": 3 + 3 + 40}, values)
	require.Equal(t, []DailyBreakdownItem{{Key: "account", Label: "channel", Platform: "youtube", AccountID: "account", Value: 6}}, points[0].Items)
	require.Len(t, points[2].Items, 2)
}
