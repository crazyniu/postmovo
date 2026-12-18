package handlers

import (
	"context"
	"testing"
	"time"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/lifecycle"
	"github.com/openpost/backend/internal/testdb"
	"github.com/stretchr/testify/require"
)

// The YouTube upload of #18: the worker stopped mid-upload, the job ran again
// and found the earlier upload. History shows one upload and one publish.
func TestPostHistoryShowsARecoveredDeliveryOnce(t *testing.T) {
	db := testdb.New(t)
	ctx := context.Background()
	start := time.Date(2026, time.December, 17, 10, 24, 55, 0, time.UTC)
	_, err := db.NewInsert().Model(&models.User{ID: "user-1", Email: "a@example.com", PasswordHash: "hash"}).Exec(ctx)
	require.NoError(t, err)
	_, err = db.NewInsert().Model(&models.Workspace{ID: "ws-1", Name: "History"}).Exec(ctx)
	require.NoError(t, err)
	publication := &models.Publication{
		ID: "publication-1", WorkspaceID: "ws-1", CreatedByID: "user-1", Title: "Level 27",
		ContentProfile: models.ContentProfileShortText, SourceText: "Level 27", SourceContent: "Level 27",
		Status: models.PublicationStatusPublished, Revision: 1, CreatedAt: start, UpdatedAt: start,
	}
	_, err = db.NewInsert().Model(publication).Exec(ctx)
	require.NoError(t, err)
	_, err = db.NewInsert().Model(&models.SocialAccount{
		ID: "account-1", WorkspaceID: "ws-1", Slug: "yt", Platform: "youtube", AccountID: "yt",
		AccessTokenEnc: []byte("encrypted"), IsActive: true, CreatedAt: start,
	}).Exec(ctx)
	require.NoError(t, err)
	_, err = db.NewInsert().Model(&models.Rendition{
		ID: "rendition-1", PublicationID: "publication-1", SocialAccountID: "account-1",
		Platform: "youtube", Status: models.RenditionStatusPublished, SettingsJSON: "{}",
		CreatedAt: start, UpdatedAt: start,
	}).Exec(ctx)
	require.NoError(t, err)

	segment := `"segment_id": "segment-1", "platform": "youtube"`
	upload := `{` + segment + `, "media_id": "video-1"}`
	events := []struct {
		id, kind, metadata string
		after              time.Duration
	}{
		{"e1", lifecycle.EventUploadStarted, upload, 0},
		{"e2", lifecycle.EventProviderProcessing, `{` + segment + `}`, 3 * time.Second},
		// The worker stopped here; the job ran again a minute later.
		{"e3", lifecycle.EventUploadStarted, upload, time.Minute},
		{"e4", lifecycle.EventProviderProcessing, `{` + segment + `}`, time.Minute + time.Second},
		{"e5", lifecycle.EventPublished, `{` + segment + `, "external_id": "v1"}`, time.Minute + 2*time.Second},
		{"e6", lifecycle.EventPublished, `{"platform": "youtube", "external_id": "v1"}`, time.Minute + 3*time.Second},
	}
	for _, event := range events {
		_, err = db.NewInsert().Model(&models.PublicationLifecycleEvent{
			ID: event.id, WorkspaceID: "ws-1", PublicationID: "publication-1", RenditionID: "rendition-1",
			Type: event.kind, Status: lifecycle.StatusSucceeded, MetadataJSON: event.metadata,
			CreatedAt: start.Add(event.after),
		}).Exec(ctx)
		require.NoError(t, err)
	}
	shown := func() []string {
		t.Helper()
		items, err := (&PublicationHandler{db: db}).loadLifecycleHistoryItems(ctx, publication, 50, nil)
		require.NoError(t, err)
		ids := make([]string, 0, len(items))
		for _, item := range items {
			ids = append(ids, item.response.ID)
		}
		return ids
	}

	require.Equal(t, []string{"e5", "e2", "e1"}, shown())

	// A failure in between makes the next upload a real second attempt.
	_, err = db.NewInsert().Model(&models.PublicationLifecycleEvent{
		ID: "e2-failed", WorkspaceID: "ws-1", PublicationID: "publication-1", RenditionID: "rendition-1",
		Type: lifecycle.EventFailed, Status: lifecycle.StatusFailed, MetadataJSON: `{"platform": "youtube"}`,
		CreatedAt: start.Add(30 * time.Second),
	}).Exec(ctx)
	require.NoError(t, err)

	require.Equal(t, []string{"e5", "e4", "e3", "e2-failed", "e2", "e1"}, shown())
}
