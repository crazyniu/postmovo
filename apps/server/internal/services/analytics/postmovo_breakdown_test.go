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

func TestOverviewGroupsPostsForItsCharts(t *testing.T) {
	t.Parallel()
	db := testdb.New(t)
	// A Wednesday. In Taipei it is already 20:00.
	now := time.Date(2026, 10, 14, 12, 0, 0, 0, time.UTC)
	count := `{"unit":"count","aggregation":"lifetime_total","source":"provider"}`
	metadata := fmt.Sprintf(`{"views":%[1]s,"likes":%[1]s,"reactions":%[1]s,"reach":%[1]s}`, count)
	insert := func(row any) {
		_, err := db.NewInsert().Model(row).Exec(t.Context())
		require.NoError(t, err)
	}
	insert(&models.User{ID: "user", Email: "user@example.com", PasswordHash: "hash"})
	insert(&models.Organization{ID: "organization", Name: "Analytics"})
	insert(&models.Workspace{ID: "workspace", OrganizationID: "organization", Name: "Analytics", Timezone: "Asia/Taipei"})
	for _, network := range []string{"instagram", "facebook"} {
		insert(&models.SocialAccount{ID: network, WorkspaceID: "workspace", Platform: network, AccountUsername: "person", IsActive: true, AccessTokenEnc: []byte("fixture-token")})
	}
	post := func(id, network, profile, metrics string, at time.Time) {
		insert(&models.Publication{ID: id, WorkspaceID: "workspace", CreatedByID: "user", Status: models.PublicationStatusPublished, ActualRunAt: at, Title: id})
		insert(&models.Rendition{ID: id, PublicationID: id, SocialAccountID: network, Platform: network, Profile: profile, Status: models.RenditionStatusPublished, PublishedAt: at})
		insert(&models.AnalyticsSyncState{ID: stateID(subjectRendition, id), WorkspaceID: "workspace", SubjectType: subjectRendition, SubjectID: id, SocialAccountID: network, Platform: network, Status: "ready", MetricsJSON: metrics, MetricMetadataJSON: metadata, LastSuccessAt: now.Add(-time.Hour)})
	}
	// 17:00 on Monday in UTC is one o'clock on Tuesday in Taipei.
	late := time.Date(2026, 10, 5, 17, 0, 0, 0, time.UTC)
	post("reel", "instagram", "reel", `{"views":100,"likes":10,"reach":80}`, late)
	post("photo", "instagram", "image", `{"views":50,"likes":1,"reach":40}`, late.Add(10*time.Minute))
	post("page", "facebook", "image", `{"views":30,"reactions":3}`, late.Add(20*time.Minute))
	post("before", "instagram", "image", `{"views":7,"likes":2}`, now.AddDate(0, 0, -45))
	for hours, likes := range map[int]int{3: 4, 9: 6, 100: 10} {
		insert(&models.AnalyticsRenditionSnapshot{
			ID: fmt.Sprintf("read-%d", hours), WorkspaceID: "workspace", PublicationID: "reel", RenditionID: "reel", SocialAccountID: "instagram", Platform: "instagram",
			MetricsJSON: fmt.Sprintf(`{"views":100,"likes":%d,"reach":80}`, likes), MetricMetadataJSON: metadata,
			CaptureKey: fmt.Sprintf("read-%d", hours), CapturedAt: late.Add(time.Duration(hours) * time.Hour),
		})
	}
	service := NewService(db, nil)
	service.now = func() time.Time { return now }

	overview, err := service.OverviewWithOptions(t.Context(), "workspace", 30, OverviewOptions{Limit: 1})
	require.NoError(t, err)
	require.NotNil(t, overview.Breakdown)

	require.Len(t, overview.Breakdown.Channels, 2)
	require.Equal(t, "instagram", overview.Breakdown.Channels[0].AccountID)
	require.Equal(t, 2, overview.Breakdown.Channels[0].Published)

	require.Len(t, overview.Breakdown.Days, 2)
	page, channel := overview.Breakdown.Days[0], overview.Breakdown.Days[1]
	require.Equal(t, "2026-10-06", page.Date)
	require.Equal(t, "facebook", page.Platform)
	require.Equal(t, MetricSummary{Value: 3, Measured: 1}, page.Metrics[platform.MetricLikes])
	require.NotContains(t, page.Metrics, platform.MetricReach)
	require.Equal(t, 2, channel.Published)
	require.Equal(t, MetricSummary{Value: 11, Measured: 2}, channel.Metrics[platform.MetricLikes])
	require.Equal(t, MetricSummary{Value: 150, Measured: 2}, channel.Visibility)
	require.Equal(t, MetricSummary{Value: 120, Measured: 2}, channel.Metrics[platform.MetricReach])

	require.Len(t, overview.Breakdown.Formats, 2)
	require.Equal(t, "image", overview.Breakdown.Formats[0].Profile)
	require.Equal(t, 2, overview.Breakdown.Formats[0].Published)

	require.Len(t, overview.Breakdown.Hours, 1)
	require.Equal(t, 2, overview.Breakdown.Hours[0].Weekday)
	require.Equal(t, 1, overview.Breakdown.Hours[0].Hour)
	require.Equal(t, 3, overview.Breakdown.Hours[0].Published)

	// The reel had 5 of its 10 likes after six hours, halfway between two reads.
	require.Equal(t, 1, overview.Breakdown.PacePosts)
	require.Equal(t, 6, overview.Breakdown.Pace[0].Hours)
	require.InDelta(t, 0.5, overview.Breakdown.Pace[0].Share, 0.001)
	require.InDelta(t, 1, overview.Breakdown.Pace[len(overview.Breakdown.Pace)-1].Share, 0.001)

	require.NotNil(t, overview.Previous)
	require.Equal(t, 1, overview.Previous.Summary.Published)
	require.EqualValues(t, 7, overview.Previous.Summary.Visibility.Value)

	next, err := service.OverviewWithOptions(t.Context(), "workspace", 30, OverviewOptions{Limit: 1, Cursor: overview.ContentNextCursor})
	require.NoError(t, err)
	require.Nil(t, next.Breakdown)

	all, err := service.OverviewWithOptions(t.Context(), "workspace", 0, OverviewOptions{Limit: 1})
	require.NoError(t, err)
	require.Nil(t, all.Previous)
	require.Equal(t, 4, all.Breakdown.Formats[0].Published+all.Breakdown.Formats[1].Published)
}

func TestPaceLeavesOutPostsWithoutTheirFirstDay(t *testing.T) {
	t.Parallel()
	pace, posts := paceOf(map[string][]engagementRead{
		"late":  {{age: 50 * time.Hour, total: 4}, {age: 90 * time.Hour, total: 5}},
		"once":  {{age: time.Hour, total: 4}},
		"quiet": {{age: time.Hour, total: 0}, {age: 2 * time.Hour, total: 0}},
	})
	require.Zero(t, posts)
	require.Empty(t, pace)
}
