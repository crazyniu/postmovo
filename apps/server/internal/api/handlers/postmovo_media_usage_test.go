package handlers

import (
	"context"
	"testing"

	"github.com/openpost/backend/internal/api/middleware"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/medialifecycle"
	"github.com/stretchr/testify/require"
)

// A picture that a post uses only as its cover stands in the post's settings,
// not among its attachments. The library counts it all the same.
func TestMediaLibraryCountsACoverAsUsed(t *testing.T) {
	t.Parallel()
	srv := newMCPTestServer(t)
	library := srv.handler.mediaHandler
	ctx := context.WithValue(t.Context(), middleware.UserIDKey, "user-1")
	for _, id := range []string{"cover", "spare"} {
		_, err := srv.db.NewInsert().Model(&models.MediaAttachment{
			ID: id, WorkspaceID: "ws-1", FileHash: id, FilePath: id + ".jpg", MimeType: "image/jpeg",
			AssetKind: "library", RetentionClass: medialifecycle.RetentionLibrary,
		}).Exec(ctx)
		require.NoError(t, err)
	}
	for id, settings := range map[string]string{
		"flat":   `{"cover_media_id":" cover "}`,
		"nested": `{"video":[{"thumbnail_media_id":"cover"}],"title":"spare"}`,
	} {
		_, err := srv.db.NewInsert().Model(&models.Publication{ID: id, WorkspaceID: "ws-1", CreatedByID: "user-1", Title: id, Status: models.PublicationStatusDraft}).Exec(ctx)
		require.NoError(t, err)
		_, err = srv.db.NewInsert().Model(&models.Rendition{ID: id + "-x", PublicationID: id, SocialAccountID: "account-1", Platform: "x", SettingsJSON: settings}).Exec(ctx)
		require.NoError(t, err)
	}

	counts := func(filter string) map[string]int {
		listed, err := library.listMedia(ctx, &ListMediaInput{WorkspaceID: "ws-1", Filter: filter})
		require.NoError(t, err)
		found := make(map[string]int, len(listed.Body.Media))
		for _, item := range listed.Body.Media {
			found[item.ID] = item.UsageCount
		}
		return found
	}
	require.Equal(t, map[string]int{"cover": 2, "spare": 0}, counts("all"))
	require.Equal(t, map[string]int{"cover": 2}, counts("used"))
	require.Equal(t, map[string]int{"spare": 0}, counts("unused"))

	usage, err := library.getMediaUsage(ctx, &GetMediaUsageInput{PathID: "cover"})
	require.NoError(t, err)
	require.Equal(t, 2, usage.Body.Count)

	_, err = library.deleteMedia(ctx, &DeleteMediaInput{PathID: "cover"})
	require.ErrorContains(t, err, "used in a draft")
	_, err = library.deleteMedia(ctx, &DeleteMediaInput{PathID: "spare"})
	require.NoError(t, err)
}
