package analytics

import (
	"context"
	"testing"
	"time"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/platform"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"
)

const submissionID, videoID = "v_pub_url~v2-1.75", "7522222222222222222"

// submissionAdapter names the public video of a submission once it has one.
type submissionAdapter struct {
	fakeAnalyticsAdapter
	public string
	asked  []string
}

func (a *submissionAdapter) ResolvePublicID(_ context.Context, _, externalID string) (string, error) {
	if externalID == videoID || a.public != "" {
		return videoID, nil
	}
	return "", platform.NewAnalyticsError(platform.AnalyticsStatusPending, platform.AnalyticsCodeNotPublic)
}

func (a *submissionAdapter) FetchContentAnalytics(ctx context.Context, token string, request platform.ContentAnalyticsRequest) (platform.AnalyticsValues, error) {
	a.asked = append(a.asked, request.ExternalIDs...)
	return a.fakeAnalyticsAdapter.FetchContentAnalytics(ctx, token, request)
}

func seedTikTokVideo(t *testing.T, now time.Time, adapter platform.Adapter) (*Service, *bun.DB) {
	t.Helper()
	db := newAnalyticsTestDB(t)
	account := seedAnalyticsAccount(t, db, "")
	account.Platform = "tiktok"
	_, err := db.NewUpdate().Model(&account).Column("platform").WherePK().Exec(t.Context())
	require.NoError(t, err)
	publication := seedAnalyticsPublication(t, db, "workspace-1", "post", now)
	for _, row := range []any{
		&models.PublicationSegment{ID: "source", PublicationID: publication.ID},
		&models.Rendition{ID: "video", PublicationID: publication.ID, SocialAccountID: account.ID, Platform: "tiktok", OutputProfile: "tiktok.video", Status: models.RenditionStatusPublished, PublishedAt: now.Add(-time.Hour), ExternalID: submissionID},
		&models.RenditionSegment{ID: "segment", RenditionID: "video", PublicationSegmentID: "source", Status: models.RenditionStatusPublished, ExternalID: submissionID},
	} {
		_, err := db.NewInsert().Model(row).Exec(t.Context())
		require.NoError(t, err)
	}
	service := NewService(db, staticTokenSource{})
	service.now = func() time.Time { return now }
	service.SetFeatureGate(alwaysEnabledGate{})
	service.SetProvider("tiktok", adapter)
	return service, db
}

func TestAVideoThatBecomesPublicGetsItsLinkAndNumbers(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)
	adapter := &submissionAdapter{}
	adapter.support = platform.AnalyticsSupport{Account: true, Content: true}
	adapter.content = platform.AnalyticsValues{platform.MetricViews: 12}
	service, db := seedTikTokVideo(t, now, adapter)

	require.NoError(t, service.syncRendition(t.Context(), "video"))
	state, err := service.loadState(t.Context(), subjectRendition, "video")
	require.NoError(t, err)
	require.Equal(t, "pending", state.Status)
	require.Equal(t, "post_not_public", state.ErrorCode)
	require.Equal(t, now.AddDate(0, 0, 1), state.NextSyncAt.UTC(), "it can become public any day")
	require.Empty(t, adapter.asked, "a submission has no numbers to ask for")

	adapter.public = videoID
	require.NoError(t, service.syncRendition(t.Context(), "video"))
	require.Equal(t, []string{videoID}, adapter.asked)
	var rendition models.Rendition
	require.NoError(t, db.NewSelect().Model(&rendition).Where("id = 'video'").Scan(t.Context()))
	require.Equal(t, videoID, rendition.ExternalID)
	require.Equal(t, "https://www.tiktok.com/@person/video/"+videoID, rendition.ExternalURL)
	var segment models.RenditionSegment
	require.NoError(t, db.NewSelect().Model(&segment).Where("id = 'segment'").Scan(t.Context()))
	require.Equal(t, videoID, segment.ExternalID)
	state, err = service.loadState(t.Context(), subjectRendition, "video")
	require.NoError(t, err)
	require.Equal(t, "ok", state.Status)
	require.Empty(t, state.ErrorCode)
}

func TestANewPostTheNetworkCannotFindYetIsLookedForAgain(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)
	adapter := &submissionAdapter{public: videoID}
	adapter.support = platform.AnalyticsSupport{Account: true, Content: true}
	adapter.contentErr = platform.NewAnalyticsError(platform.AnalyticsStatusNotFound, "content_not_found")
	service, _ := seedTikTokVideo(t, now, adapter)

	next := func(at time.Time) time.Time {
		service.now = func() time.Time { return at }
		require.NoError(t, service.syncRendition(t.Context(), "video"))
		state, err := service.loadState(t.Context(), subjectRendition, "video")
		require.NoError(t, err)
		require.Equal(t, "not_found", state.Status)
		return state.NextSyncAt.UTC()
	}
	require.Equal(t, now.Add(3*time.Hour), next(now))
	require.True(t, next(now.AddDate(0, 0, 3)).IsZero(), "a post nobody finds for days is gone")
}
