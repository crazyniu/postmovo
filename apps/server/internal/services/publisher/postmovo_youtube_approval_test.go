package publisher

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/notifications"
	"github.com/openpost/backend/internal/services/providerreadiness"
	"github.com/openpost/backend/internal/services/publicationauth"
	"github.com/openpost/backend/internal/youtubepolicy"
)

// An AI app sends one post to X and YouTube at once: X goes out, and the
// YouTube video waits until a person approved it.
func TestAProgramsYouTubeVideoWaitsWhileTheOtherNetworksGoOut(t *testing.T) {
	t.Parallel()
	adapter := &fakePublisherAdapter{externalID: "on-x"}
	srv := newPublisherLifecycleTestServer(t, adapter)
	srv.service.SetNotificationService(notifications.NewService(srv.db))
	ctx := t.Context()
	for _, row := range []any{
		&models.SocialAccount{
			ID: "account-yt", WorkspaceID: "ws-1", Platform: youtubepolicy.Platform, AccountID: "UC-1", Slug: "youtube",
			AccessTokenEnc: []byte("token"), IsActive: true,
		},
		&models.Rendition{
			ID: "rendition-yt", PublicationID: "publication-1", SocialAccountID: "account-yt", Position: 1,
			Platform: youtubepolicy.Platform, Profile: models.ContentProfileShortVideo, Title: "Launch", Body: "Launch update",
			Status: models.RenditionStatusScheduled,
		},
	} {
		_, err := srv.db.NewInsert().Model(row).Exec(ctx)
		require.NoError(t, err)
	}
	_, receipts, err := publicationauth.CreateBatch(ctx, srv.db, publicationauth.BatchInput{
		BatchID: srv.batchID, PublicationID: "publication-1",
		Actor:  publicationauth.Actor{Origin: publicationauth.OriginMCP, UserID: "user-1", TokenID: "token-1", ClientName: "Claude"},
		Action: publicationauth.ActionPublish, PolicyMode: publicationauth.PolicyImmediate,
		ExecutionIntent: string(providerreadiness.ExecutionIntentProduction),
		Targets:         []publicationauth.JobTarget{{JobID: srv.jobID, RunAt: srv.runAt}},
	})
	require.NoError(t, err)

	require.NoError(t, srv.publishPublication(t))

	require.Equal(t, 1, adapter.publishCalls)
	load := func(id string) models.Rendition {
		t.Helper()
		var rendition models.Rendition
		require.NoError(t, srv.db.NewSelect().Model(&rendition).Where("id = ?", id).Scan(ctx))
		return rendition
	}
	require.Equal(t, models.RenditionStatusPublished, load("rendition-1").Status)
	video := load("rendition-yt")
	require.Equal(t, models.RenditionStatusScheduled, video.Status)
	require.Empty(t, video.ErrorMessage)
	var publication models.Publication
	require.NoError(t, srv.db.NewSelect().Model(&publication).Where("id = 'publication-1'").Scan(ctx))
	require.Equal(t, models.PublicationStatusScheduled, publication.Status)
	var notes []models.UserNotification
	require.NoError(t, srv.db.NewSelect().Model(&notes).Scan(ctx))
	require.Len(t, notes, 1)
	require.Equal(t, "A YouTube video is waiting for your OK", notes[0].Title)
	require.Equal(t, notifications.VideoPath("ws-1", "publication-1"), notes[0].Href)

	var receipt *models.PublicationAuthorization
	for index := range receipts {
		if receipts[index].RenditionID == "rendition-yt" {
			receipt = &receipts[index]
		}
	}
	require.NotNil(t, receipt)
	require.NoError(t, publicationauth.ApproveUpload(ctx, srv.db, "publication-1", "account-yt", "user-1"))
	waits, err := srv.service.waitsForApproval(ctx, &publication, &video, receipt)
	require.NoError(t, err)
	require.False(t, waits, "an approved video goes out")
	other := *receipt
	other.ContentHash = "sha256:another-version"
	waits, err = srv.service.waitsForApproval(ctx, &publication, &video, &other)
	require.NoError(t, err)
	require.True(t, waits, "the approval covers one version")
	video.Status = models.RenditionStatusPublishing
	waits, err = srv.service.waitsForApproval(ctx, &publication, &video, &other)
	require.NoError(t, err)
	require.False(t, waits, "an upload that has begun is finished")
}
