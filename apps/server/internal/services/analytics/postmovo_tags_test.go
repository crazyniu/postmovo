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

// PostMovo fork: Insights filters by tag (#80).
func TestOverviewTagFilterKeepsTaggedPostsAndBindsCursor(t *testing.T) {
	t.Parallel()
	db := testdb.New(t)
	now := time.Date(2026, 10, 14, 12, 0, 0, 0, time.UTC)
	metadata := `{"views":{"unit":"count","aggregation":"lifetime_total","source":"provider"}}`
	insert := func(row any) {
		_, err := db.NewInsert().Model(row).Exec(t.Context())
		require.NoError(t, err)
	}
	insert(&models.User{ID: "user", Email: "user@example.com", PasswordHash: "hash"})
	insert(&models.Organization{ID: "organization", Name: "Analytics"})
	insert(&models.Workspace{ID: "workspace", OrganizationID: "organization", Name: "Analytics"})
	insert(&models.SocialAccount{ID: "account", WorkspaceID: "workspace", Platform: "test", AccountUsername: "person", IsActive: true, AccessTokenEnc: []byte("fixture-token")})
	insert(&models.ContentTag{ID: "launch", WorkspaceID: "workspace", Name: "Launch", NormalizedName: "launch", Color: "blue"})
	insert(&models.ContentTag{ID: "unused", WorkspaceID: "workspace", Name: "Unused", NormalizedName: "unused", Color: "gray"})
	for i := range 3 {
		id := fmt.Sprintf("post-%d", i)
		insert(&models.Publication{ID: id, WorkspaceID: "workspace", CreatedByID: "user", Status: models.PublicationStatusPublished, ActualRunAt: now.Add(-24 * time.Hour), Title: id})
		insert(&models.Rendition{ID: id, PublicationID: id, SocialAccountID: "account", Platform: "test", Status: models.RenditionStatusPublished})
		insert(&models.AnalyticsRenditionSnapshot{ID: id, WorkspaceID: "workspace", PublicationID: id, RenditionID: id, SocialAccountID: "account", Platform: "test", MetricsJSON: fmt.Sprintf(`{"views":%d}`, 10*(i+1)), MetricMetadataJSON: metadata, CapturedAt: now.Add(-time.Hour)})
		if i < 2 {
			insert(&models.PublicationTag{PublicationID: id, TagID: "launch", WorkspaceID: "workspace"})
		}
	}
	service := NewService(db, nil)
	service.now = func() time.Time { return now }
	service.SetProvider("test", &fakeAnalyticsAdapter{support: platform.AnalyticsSupport{Account: true, Content: true}})

	all, err := service.OverviewWithOptions(t.Context(), "workspace", 7, OverviewOptions{Limit: 1})
	require.NoError(t, err)
	require.Equal(t, 3, all.ContentTotal)
	require.Len(t, all.Trends.Views, 1)
	require.Equal(t, int64(60), all.Trends.Views[0].Value)

	tagged, err := service.OverviewWithOptions(t.Context(), "workspace", 7, OverviewOptions{Limit: 1, TagIDs: []string{" launch ", "", "launch"}})
	require.NoError(t, err)
	require.Equal(t, 2, tagged.ContentTotal)
	require.Len(t, tagged.Trends.Views, 1)
	require.Equal(t, int64(30), tagged.Trends.Views[0].Value)
	require.NotEmpty(t, tagged.ContentNextCursor)

	next, err := service.OverviewWithOptions(t.Context(), "workspace", 7, OverviewOptions{Limit: 1, TagIDs: []string{"launch"}, Cursor: tagged.ContentNextCursor})
	require.NoError(t, err)
	require.Len(t, next.Content, 1)
	require.NotEqual(t, tagged.Content[0].RenditionID, next.Content[0].RenditionID)

	_, err = service.OverviewWithOptions(t.Context(), "workspace", 7, OverviewOptions{Limit: 1, Cursor: tagged.ContentNextCursor})
	require.ErrorIs(t, err, ErrInvalidOverviewCursor)

	export, err := service.BuildExport(t.Context(), "workspace", ExportOptions{Days: 7, TagIDs: []string{"launch"}, Location: time.UTC})
	require.NoError(t, err)
	require.Len(t, export.Posts.Rows, 2, "the file holds what the page shows")

	none, err := service.OverviewWithOptions(t.Context(), "workspace", 7, OverviewOptions{Limit: 1, TagIDs: []string{"unused"}})
	require.NoError(t, err)
	require.Zero(t, none.ContentTotal)
	require.Empty(t, none.Trends.Views)
}
