package publisher

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/deliveryfailure"
	"github.com/openpost/backend/internal/models"
)

// A post is never sent without the file that was deleted after a plan ended.
func TestAPostWithADeletedFileIsNotSent(t *testing.T) {
	t.Parallel()
	for name, settings := range map[string]string{
		"its picture": `{}`,
		"its cover":   `{"cover_media_id":"gone"}`,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			adapter := &fakePublisherAdapter{externalID: "sent"}
			srv := newPublisherLifecycleTestServer(t, adapter)
			_, err := srv.db.NewInsert().Model(&models.MediaAttachment{
				ID: "gone", WorkspaceID: "ws-1", MimeType: "image/jpeg", FileHash: "deleted:gone",
				AnalysisStatus: models.MediaFileDeleted, ProcessingStatus: "failed",
			}).Exec(t.Context())
			require.NoError(t, err)
			if name == "its picture" {
				_, err := srv.db.NewInsert().Model(&models.RenditionMedia{RenditionID: "rendition-1", MediaID: "gone"}).Exec(t.Context())
				require.NoError(t, err)
			}
			_, err = srv.db.NewUpdate().Model((*models.Rendition)(nil)).Set("settings_json = ?", settings).Where("id = 'rendition-1'").Exec(t.Context())
			require.NoError(t, err)

			require.NoError(t, srv.publishPublication(t))
			require.Zero(t, adapter.publishCalls)
			var rendition models.Rendition
			require.NoError(t, srv.db.NewSelect().Model(&rendition).Where("id = 'rendition-1'").Scan(t.Context()))
			require.Equal(t, models.RenditionStatusFailed, rendition.Status)
			require.Equal(t, deliveryfailure.KindValidation, rendition.ErrorKind)
			require.Equal(t, models.MediaFileDeletedMessage, rendition.ErrorMessage)
		})
	}
}
