package publicationauth_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/publicationauth"
	"github.com/openpost/backend/internal/youtubepolicy"
)

const (
	videoPost       = "video-post"
	videoOnYouTube  = "video-on-youtube"
	videoOnTikTok   = "video-on-tiktok"
	videoByReminder = "video-by-reminder"
)

var (
	signedIn = publicationauth.Actor{Origin: publicationauth.OriginBrowser, UserID: "user-1", SessionID: "session-1"}
	apiKey   = publicationauth.Actor{Origin: publicationauth.OriginAPI, UserID: "user-1", TokenID: "token-1"}
)

func seedVideoPost(t *testing.T) *bun.DB {
	t.Helper()
	db := seedSnapshotFixture(t)
	insert := func(model any) {
		t.Helper()
		_, err := db.NewInsert().Model(model).Exec(t.Context())
		require.NoError(t, err)
	}
	insert(&models.Publication{
		ID: videoPost, WorkspaceID: "workspace-1", CreatedByID: "user-1", Title: "Winter scarf",
		Revision: 1, Status: models.PublicationStatusDraft, MetadataJSON: "{}", ReleasePlanJSON: "{}",
	})
	insert(&[]models.SocialAccount{
		{ID: "channel", WorkspaceID: "workspace-1", Slug: "channel", Platform: "youtube", AccountID: "UC1", AccessTokenEnc: []byte("c"), IsActive: true},
		{ID: "channel-2", WorkspaceID: "workspace-1", Slug: "channel-2", Platform: "youtube", AccountID: "UC2", AccessTokenEnc: []byte("c"), IsActive: true},
		{ID: "tiktok", WorkspaceID: "workspace-1", Slug: "tiktok", Platform: "tiktok", AccountID: "tt1", AccessTokenEnc: []byte("c"), IsActive: true},
	})
	rendition := func(id, account, platform, mode string) models.Rendition {
		return models.Rendition{
			ID: id, PublicationID: videoPost, SocialAccountID: account, Platform: platform, Title: "Winter scarf",
			Profile: models.ContentProfileShortVideo, SettingsJSON: "{}", Status: models.RenditionStatusDraft, DeliveryMode: mode,
		}
	}
	insert(&[]models.Rendition{
		rendition(videoOnYouTube, "channel", "youtube", models.DeliveryAutomatic),
		rendition(videoOnTikTok, "tiktok", "tiktok", models.DeliveryAutomatic),
		rendition(videoByReminder, "channel-2", "youtube", models.DeliveryReminder),
	})
	return db
}

func authorizeVideo(actor publicationauth.Actor, renditionIDs ...string) publicationauth.BatchInput {
	input := publicationauth.BatchInput{
		PublicationID: videoPost, Actor: actor, Action: publicationauth.ActionPublish,
		PolicyMode: publicationauth.PolicyScheduled, ConfirmedAt: time.Now().UTC(),
	}
	for _, id := range renditionIDs {
		input.Targets = append(input.Targets, publicationauth.JobTarget{JobID: "job-" + id, RenditionID: id, RunAt: time.Now().UTC().Add(time.Hour)})
	}
	return input
}

func TestOnlyThePersonSendsAVideoToYouTube(t *testing.T) {
	t.Parallel()
	db := seedVideoPost(t)
	ctx := t.Context()
	programs := []publicationauth.Actor{
		apiKey,
		{Origin: publicationauth.OriginSDK, UserID: "user-1", TokenID: "token-1"},
		{Origin: publicationauth.OriginCLI, UserID: "user-1", TokenID: "token-1"},
		{Origin: publicationauth.OriginMCP, UserID: "user-1", TokenID: "token-1"},
		{Origin: publicationauth.OriginMCP, UserID: "user-1", SessionID: "session-1"},
		{Origin: publicationauth.OriginWorker, UserID: "user-1"},
	}
	for _, program := range programs {
		_, _, err := publicationauth.CreateBatch(ctx, db, authorizeVideo(program, videoOnYouTube))
		require.ErrorIs(t, err, youtubepolicy.ErrPersonRequired, program.Origin)
		_, _, err = publicationauth.CreateBatch(ctx, db, authorizeVideo(program, videoOnTikTok, videoOnYouTube))
		require.ErrorIs(t, err, youtubepolicy.ErrPersonRequired, "%s: YouTube beside another network", program.Origin)
		_, _, err = publicationauth.CreateBatch(ctx, db, authorizeVideo(program, videoOnTikTok, videoByReminder))
		require.NoError(t, err, "%s: other networks, and a video the person posts themselves", program.Origin)
	}
	count, err := db.NewSelect().Model((*models.PublicationAuthorization)(nil)).Where("rendition_id = ?", videoOnYouTube).Count(ctx)
	require.NoError(t, err)
	require.Zero(t, count, "a refusal leaves no approval behind")

	_, receipts, err := publicationauth.CreateBatch(ctx, db, authorizeVideo(signedIn, videoOnTikTok, videoOnYouTube))
	require.NoError(t, err)
	require.Len(t, receipts, 2)

	// The sign-in does not help a program that acts with it.
	_, _, err = publicationauth.CreateBatch(youtubepolicy.WithOutside(ctx), db, authorizeVideo(signedIn, videoOnYouTube))
	require.ErrorIs(t, err, youtubepolicy.ErrPersonRequired)
}

func TestOnlyThePersonAnswersYouTubeComments(t *testing.T) {
	t.Parallel()
	db := seedVideoPost(t)
	ctx := t.Context()
	_, err := db.NewUpdate().Model((*models.Rendition)(nil)).Set("status = ?", models.RenditionStatusPublished).
		Where("publication_id = ?", videoPost).Exec(ctx)
	require.NoError(t, err)
	reply := func(actor publicationauth.Actor, renditionID string) error {
		input := authorizeVideo(actor)
		input.Action = publicationauth.ActionReply
		_, _, err := publicationauth.CreateExplicit(ctx, db, publicationauth.ExplicitInput{
			BatchInput: input, RenditionID: renditionID, JobID: "reply-" + actor.Origin + renditionID,
			RunAt: time.Now().UTC(), Content: "Thank you",
		})
		return err
	}
	require.ErrorIs(t, reply(apiKey, videoOnYouTube), youtubepolicy.ErrPersonRequired)
	require.NoError(t, reply(apiKey, videoOnTikTok))
	require.NoError(t, reply(signedIn, videoOnYouTube))
}

// A video that a program had queued before the rule is not sent either.
func TestAQueuedVideoStillNeedsThePerson(t *testing.T) {
	t.Parallel()
	db := seedVideoPost(t)
	ctx := t.Context()
	batchID, receipts, err := publicationauth.CreateBatch(ctx, db, authorizeVideo(signedIn, videoOnYouTube))
	require.NoError(t, err)
	require.Len(t, receipts, 1)
	check := func(batchID string) error {
		_, err := publicationauth.ValidateBatch(ctx, db, publicationauth.ValidateInput{
			BatchID: batchID, PublicationID: videoPost, RenditionID: videoOnYouTube,
			JobID: "job-" + videoOnYouTube, Action: publicationauth.ActionPublish,
		})
		return err
	}
	require.NoError(t, check(batchID))
	byProgram := receipts[0]
	byProgram.ID, byProgram.BatchID = "receipt-from-before", "batch-from-before"
	byProgram.ActorOrigin, byProgram.ActorSessionID, byProgram.ActorTokenID = publicationauth.OriginAPI, "", "token-1"
	_, err = db.NewInsert().Model(&byProgram).Exec(ctx)
	require.NoError(t, err)
	require.ErrorIs(t, check(byProgram.BatchID), youtubepolicy.ErrPersonRequired)
}
