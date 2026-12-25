package analytics

import (
	"fmt"
	"testing"
	"time"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/platform"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"
)

// seedPostOnThreeChannels stores a post that went out on "early" and, a day
// later, on "late", and failed on "failed". Only the first two were read.
func seedPostOnThreeChannels(t *testing.T, now time.Time) (*Service, *bun.DB) {
	t.Helper()
	db := newAnalyticsTestDB(t)
	metadata := `{"views":{"unit":"count","aggregation":"lifetime_total","source":"provider"}}`
	rows := make([]any, 0, 13)
	rows = append(rows, &models.Publication{ID: "post", WorkspaceID: "workspace-1", CreatedByID: "user-1", Status: models.PublicationStatusFailed, Title: "Launch", ActualRunAt: now.AddDate(0, 0, -4)})
	for id, published := range map[string]time.Time{"early": now.AddDate(0, 0, -4), "late": now.AddDate(0, 0, -3), "failed": {}} {
		rendition := models.Rendition{ID: id, PublicationID: "post", SocialAccountID: id + "-account", Platform: "test", Status: models.RenditionStatusPublished, PublishedAt: published, ExternalID: id}
		if published.IsZero() {
			rendition.Status, rendition.ExternalID = models.RenditionStatusFailed, ""
		}
		rows = append(rows, &models.SocialAccount{ID: id + "-account", WorkspaceID: "workspace-1", Slug: id, Platform: "test", AccountID: id, AccountUsername: id, AccessTokenEnc: []byte("encrypted"), IsActive: true}, &rendition)
	}
	for _, read := range []struct {
		rendition string
		daysAgo   int
		views     int
	}{{"early", 3, 10}, {"early", 2, 14}, {"late", 2, 5}, {"early", 1, 20}, {"late", 1, 30}} {
		rows = append(rows, &models.AnalyticsRenditionSnapshot{ID: fmt.Sprintf("%s-%d", read.rendition, read.daysAgo), WorkspaceID: "workspace-1", PublicationID: "post", RenditionID: read.rendition, SocialAccountID: read.rendition + "-account", Platform: "test", MetricsJSON: fmt.Sprintf(`{"views":%d}`, read.views), MetricMetadataJSON: metadata, CapturedAt: now.AddDate(0, 0, -read.daysAgo)})
	}
	rows = append(rows, &models.AnalyticsSyncState{ID: stateID(subjectRendition, "early"), WorkspaceID: "workspace-1", SubjectType: subjectRendition, SubjectID: "early", SocialAccountID: "early-account", Platform: "test", Status: string(platform.AnalyticsStatusOK), MetricsJSON: `{"views":20}`, MetricMetadataJSON: metadata, LastAttemptedAt: now.AddDate(0, 0, -1), LastSuccessAt: now.AddDate(0, 0, -1), NextSyncAt: now.Add(time.Hour)})
	for _, row := range rows {
		_, err := db.NewInsert().Model(row).Exec(t.Context())
		require.NoError(t, err)
	}
	service := NewService(db, staticTokenSource{})
	service.now = func() time.Time { return now }
	service.SetFeatureGate(alwaysEnabledGate{})
	service.SetProvider("test", &fakeAnalyticsAdapter{support: platform.AnalyticsSupport{Account: true, Content: true}, content: platform.AnalyticsValues{platform.MetricViews: 40}})
	return service, db
}

func TestAPostThatFailedOnOneChannelKeepsTheNumbersOfTheOthers(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 11, 20, 12, 0, 0, 0, time.UTC)
	service, _ := seedPostOnThreeChannels(t, now)

	overview, err := service.Overview(t.Context(), "workspace-1", 7)
	require.NoError(t, err)
	require.Equal(t, 2, overview.Summary.Published)
	require.Equal(t, 1, overview.PublicationTotal)
	require.Equal(t, int64(20), overview.Summary.Views.Value)
	published := map[string]time.Time{}
	for _, item := range overview.Content {
		published[item.RenditionID] = item.PublishedAt.UTC()
	}
	require.Equal(t, map[string]time.Time{"early": now.AddDate(0, 0, -4), "late": now.AddDate(0, 0, -3)}, published, "each channel keeps its own time")
	require.Equal(t, now.AddDate(0, 0, -4), overview.Publications[0].PublishedAt.UTC())
}

func TestPostNumbersListEveryDestinationAndItsGrowth(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 11, 20, 12, 0, 0, 0, time.UTC)
	service, db := seedPostOnThreeChannels(t, now)

	numbers, err := service.PostNumbers(t.Context(), "workspace-1", "post")
	require.NoError(t, err)
	require.Len(t, numbers.Renditions, 2)
	early, late := numbers.Renditions[0], numbers.Renditions[1]
	require.Equal(t, "early", early.RenditionID)
	require.Equal(t, int64(20), early.Visibility.Value)
	require.Equal(t, "pending", late.MetricAvailability, "a destination without numbers keeps its row")
	require.Equal(t, "late-account", late.AccountID)
	require.Equal(t, []SeriesPoint{{Date: "2026-11-17", Value: 10}, {Date: "2026-11-18", Value: 19}, {Date: "2026-11-19", Value: 50}}, numbers.Growth)
	require.False(t, numbers.Refreshing)

	queued, err := service.RefreshPost(t.Context(), "workspace-1", "post")
	require.NoError(t, err)
	require.Equal(t, 2, queued, "asking for a post does not wait for its next turn")
	numbers, err = service.PostNumbers(t.Context(), "workspace-1", "post")
	require.NoError(t, err)
	require.True(t, numbers.Refreshing)

	for _, id := range []string{"early", "late"} {
		require.NoError(t, service.syncRendition(t.Context(), id))
	}
	_, err = db.NewDelete().Model((*models.Job)(nil)).Where("type = ?", JobTypeRenditionSync).Exec(t.Context())
	require.NoError(t, err)
	queued, err = service.RefreshPost(t.Context(), "workspace-1", "post")
	require.NoError(t, err)
	require.Zero(t, queued, "both were asked just now")

	numbers, err = service.PostNumbers(t.Context(), "another-workspace", "post")
	require.NoError(t, err)
	require.Empty(t, numbers.Renditions)
}

func TestANetworkWithoutNumbersSaysSoBeforeItsFirstReading(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 11, 20, 12, 0, 0, 0, time.UTC)
	service, _ := seedPostOnThreeChannels(t, now)
	service.SetProvider("test", &fakeAnalyticsAdapter{support: platform.AnalyticsSupport{Account: true, ContentUnavailable: "No numbers for posts."}})

	numbers, err := service.PostNumbers(t.Context(), "workspace-1", "post")
	require.NoError(t, err)
	early, late := numbers.Renditions[0], numbers.Renditions[1]
	require.Equal(t, string(platform.AnalyticsStatusOK), early.Status, "what was read stays")
	require.Equal(t, string(platform.AnalyticsStatusUnsupported), late.Status)
	require.Equal(t, "content_analytics_not_supported", late.ErrorCode)
	require.Equal(t, "unavailable", late.MetricAvailability)
}

func TestANetworkIsNotAskedBeforeTheTimeItNamed(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 11, 20, 12, 0, 0, 0, time.UTC)
	asked := models.AnalyticsSyncState{ID: "state", Status: string(platform.AnalyticsStatusOK), LastAttemptedAt: now.Add(-time.Hour), NextSyncAt: now.Add(time.Hour)}
	limited := asked
	limited.Status = string(platform.AnalyticsStatusRateLimited)
	justNow := asked
	justNow.LastAttemptedAt = now.Add(-time.Minute)
	due := limited
	due.NextSyncAt = now

	require.True(t, canAskAgain(models.Rendition{Platform: "youtube"}, models.AnalyticsSyncState{}, now))
	require.True(t, canAskAgain(models.Rendition{Platform: "youtube"}, asked, now))
	require.False(t, canAskAgain(models.Rendition{Platform: "youtube"}, justNow, now))
	require.False(t, canAskAgain(models.Rendition{Platform: "youtube"}, limited, now))
	require.True(t, canAskAgain(models.Rendition{Platform: "youtube"}, due, now))
	require.False(t, canAskAgain(models.Rendition{Platform: "x"}, asked, now), "reads on X are paid for")
}

func TestGrowthStartsOnceEveryDestinationIsKnown(t *testing.T) {
	t.Parallel()
	published := time.Date(2026, 10, 1, 9, 0, 0, 0, time.UTC)
	destinations := []ContentOverview{
		{RenditionID: "from-the-start", PublishedAt: published},
		{RenditionID: "read-later", PublishedAt: published},
		{RenditionID: "without-numbers", PublishedAt: published},
	}
	growth := sumGrowth(destinations, map[string][]SeriesPoint{
		"from-the-start": {{Date: "2026-10-01", Value: 5}, {Date: "2026-10-20", Value: 50}, {Date: "2026-10-23", Value: 60}},
		"read-later":     {{Date: "2026-10-22", Value: 900}, {Date: "2026-10-23", Value: 910}},
	}, time.UTC)
	require.Equal(t, []SeriesPoint{{Date: "2026-10-22", Value: 950}, {Date: "2026-10-23", Value: 970}}, growth)
}
