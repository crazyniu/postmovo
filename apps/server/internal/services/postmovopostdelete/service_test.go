package postmovopostdelete

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/jobregistry"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/platform"
	"github.com/openpost/backend/internal/services/providerwrite"
	"github.com/openpost/backend/internal/testdb"
)

type fakeDeleter struct {
	platform.Adapter
	calls []string
	err   error
}

func (f *fakeDeleter) DeletePublishedPost(_ context.Context, token, _ string, externalID string) error {
	f.calls = append(f.calls, token+"|"+externalID)
	return f.err
}

type staticTokens struct{}

func (staticTokens) GetValidAccessToken(context.Context, string) (string, error) { return "token", nil }
func (staticTokens) ForceRefreshAccessToken(context.Context, string) (string, error) {
	return "fresh", nil
}

type fixture struct {
	db          *bun.DB
	account     models.SocialAccount
	publication models.Publication
	rendition   models.Rendition
}

func seed(t *testing.T, platformName, scopes string) fixture {
	t.Helper()
	db := testdb.New(t)
	ctx := t.Context()
	now := time.Now().UTC()
	_, err := db.NewInsert().Model(&models.Organization{ID: "org-1", Name: "Org", CreatedByID: "user-1", CreatedAt: now, UpdatedAt: now}).Exec(ctx)
	require.NoError(t, err)
	_, err = db.NewInsert().Model(&models.Workspace{ID: "ws-1", OrganizationID: "org-1", Name: "Brand", CreatedAt: now}).Exec(ctx)
	require.NoError(t, err)
	account := models.SocialAccount{
		ID: "account-1", WorkspaceID: "ws-1", Slug: "page", Platform: platformName, AccountID: "page-1",
		AccountUsername: "page", AccessTokenEnc: []byte("encrypted"), GrantedScopes: scopes, IsActive: true, CreatedAt: now,
	}
	_, err = db.NewInsert().Model(&account).Exec(ctx)
	require.NoError(t, err)
	publication := models.Publication{
		ID: "pub-1", WorkspaceID: "ws-1", CreatedByID: "user-1", Title: "Launch", Intent: "post",
		ContentProfile: "short_text", SourceText: "Launch", SourceContent: "Launch",
		Status: models.PublicationStatusPublished, ActualRunAt: now.Add(-time.Hour), CreatedAt: now, UpdatedAt: now,
	}
	_, err = db.NewInsert().Model(&publication).Exec(ctx)
	require.NoError(t, err)
	rendition := models.Rendition{
		ID: "rendition-1", PublicationID: publication.ID, SocialAccountID: account.ID, Platform: platformName,
		TargetKey: platformName, Status: models.RenditionStatusPublished, ExternalID: "page-1_99", CreatedAt: now, UpdatedAt: now,
	}
	_, err = db.NewInsert().Model(&rendition).Exec(ctx)
	require.NoError(t, err)
	return fixture{db: db, account: account, publication: publication, rendition: rendition}
}

// runJob runs the queued delete the way the worker does: under the job's
// lease, with its execution in the context.
func runJob(t *testing.T, f fixture, service *Service, jobID string) {
	t.Helper()
	var job models.Job
	require.NoError(t, f.db.NewSelect().Model(&job).Where("id = ?", jobID).Scan(t.Context()))
	require.Equal(t, jobregistry.TypePostmovoPostDelete, job.Type)
	lockedAt := time.Now().UTC()
	_, err := f.db.NewUpdate().Model((*models.Job)(nil)).Set("status = 'processing', lease_generation = 1, locked_at = ?", lockedAt).Where("id = ?", jobID).Exec(t.Context())
	require.NoError(t, err)
	ctx := providerwrite.WithJobExecution(t.Context(), jobID, 1, lockedAt, 1)
	require.NoError(t, service.HandleJob(ctx, job.Payload))
}

func TestDeletingAPublishedPostRemovesItFromTheNetworkAndInsights(t *testing.T) {
	f := seed(t, "facebook", "pages_show_list pages_manage_posts")
	deleter := &fakeDeleter{}
	service := New(f.db, staticTokens{})
	service.SetProvider("facebook", deleter)

	deletion, err := service.Request(t.Context(), "ws-1", f.publication.ID, f.account.ID, "user-1")
	require.NoError(t, err)
	require.Equal(t, StateDeleting, deletion.State)
	again, err := service.Request(t.Context(), "ws-1", f.publication.ID, f.account.ID, "user-1")
	require.NoError(t, err)
	require.Equal(t, deletion.JobID, again.JobID, "asking again while a delete runs keeps the one job")

	runJob(t, f, service, deletion.JobID)

	require.Equal(t, []string{"token|page-1_99"}, deleter.calls)
	views, err := LoadViews(t.Context(), f.db, []string{f.publication.ID})
	require.NoError(t, err)
	require.Equal(t, StateDeleted, views[f.rendition.ID].State)
	require.False(t, views[f.rendition.ID].At.IsZero())
	var analyticsState models.AnalyticsSyncState
	require.NoError(t, f.db.NewSelect().Model(&analyticsState).Where("id = ?", "rendition:"+f.rendition.ID).Scan(t.Context()))
	require.Equal(t, string(platform.AnalyticsStatusNotFound), analyticsState.Status, "Insights leaves deleted posts out")
	require.True(t, analyticsState.NextSyncAt.IsZero(), "collection stops")

	var write models.ProviderWriteAttempt
	require.NoError(t, f.db.NewSelect().Model(&write).Where("job_id = ?", deletion.JobID).Scan(t.Context()))
	require.Equal(t, providerwrite.StatusAccepted, write.Status, "the delete records as one accepted provider write")
	require.Empty(t, write.RenditionID, "the delete must not replace the rendition's publish delivery")
}

func TestDeletingAThreadRemovesEveryPartAndItsFirstPostLast(t *testing.T) {
	f := seed(t, "bluesky", "")
	now := time.Now().UTC()
	for index, externalID := range []string{f.rendition.ExternalID, "page-1_100", "page-1_101", ""} {
		id := fmt.Sprintf("segment-%d", index)
		_, err := f.db.NewInsert().Model(&models.PublicationSegment{
			ID: id, PublicationID: f.publication.ID, Position: index, CreatedAt: now, UpdatedAt: now,
		}).Exec(t.Context())
		require.NoError(t, err)
		_, err = f.db.NewInsert().Model(&models.RenditionSegment{
			ID: "rendition-" + id, RenditionID: f.rendition.ID, PublicationSegmentID: id, Position: index,
			SourceOverridesJSON: "[]", SettingsJSON: "{}", ExternalID: externalID, CreatedAt: now, UpdatedAt: now,
		}).Exec(t.Context())
		require.NoError(t, err)
	}
	deleter := &fakeDeleter{}
	service := New(f.db, staticTokens{})
	service.SetProvider("bluesky", deleter)

	deletion, err := service.Request(t.Context(), "ws-1", f.publication.ID, f.account.ID, "user-1")
	require.NoError(t, err)
	runJob(t, f, service, deletion.JobID)
	require.Equal(t, []string{"token|page-1_101", "token|page-1_100", "token|page-1_99"}, deleter.calls)
}

func TestAFailedDeleteKeepsThePostAndCanBeRetried(t *testing.T) {
	f := seed(t, "facebook", "")
	deleter := &fakeDeleter{err: errors.Join(platform.ErrPostDeletePermission)}
	service := New(f.db, staticTokens{})
	service.SetProvider("facebook", deleter)

	deletion, err := service.Request(t.Context(), "ws-1", f.publication.ID, f.account.ID, "user-1")
	require.NoError(t, err)
	runJob(t, f, service, deletion.JobID)

	views, err := LoadViews(t.Context(), f.db, []string{f.publication.ID})
	require.NoError(t, err)
	require.Equal(t, StateFailed, views[f.rendition.ID].State)
	require.Equal(t, CodeReconnectRequired, views[f.rendition.ID].ErrorCode)
	require.Equal(t, "Facebook needs one more permission. Reconnect the account to allow PostMovo to delete posts, then try again.", views[f.rendition.ID].ErrorMessage)
	var rendition models.Rendition
	require.NoError(t, f.db.NewSelect().Model(&rendition).Where("id = ?", f.rendition.ID).Scan(t.Context()))
	require.Equal(t, models.RenditionStatusPublished, rendition.Status)

	deleter.err = nil
	retry, err := service.Request(t.Context(), "ws-1", f.publication.ID, f.account.ID, "user-1")
	require.NoError(t, err)
	require.NotEqual(t, deletion.JobID, retry.JobID)
	runJob(t, f, service, retry.JobID)
	views, err = LoadViews(t.Context(), f.db, []string{f.publication.ID})
	require.NoError(t, err)
	require.Equal(t, StateDeleted, views[f.rendition.ID].State)
	require.Empty(t, views[f.rendition.ID].ErrorCode)
}

func TestADeleteWhoseJobEndedWithoutAnOutcomeCanBeAskedForAgain(t *testing.T) {
	f := seed(t, "facebook", "pages_show_list pages_manage_posts")
	deleter := &fakeDeleter{}
	service := New(f.db, staticTokens{})
	service.SetProvider("facebook", deleter)
	first, err := service.Request(t.Context(), "ws-1", f.publication.ID, f.account.ID, "user-1")
	require.NoError(t, err)
	views, err := LoadViews(t.Context(), f.db, []string{f.publication.ID})
	require.NoError(t, err)
	require.Equal(t, StateDeleting, views[f.rendition.ID].State)

	_, err = f.db.NewUpdate().Model((*models.Job)(nil)).Set("status = 'failed'").Where("id = ?", first.JobID).Exec(t.Context())
	require.NoError(t, err)
	views, err = LoadViews(t.Context(), f.db, []string{f.publication.ID})
	require.NoError(t, err)
	require.Equal(t, StateFailed, views[f.rendition.ID].State)
	require.Contains(t, views[f.rendition.ID].ErrorMessage, "Try again")

	second, err := service.Request(t.Context(), "ws-1", f.publication.ID, f.account.ID, "user-1")
	require.NoError(t, err)
	require.NotEqual(t, first.JobID, second.JobID)
	runJob(t, f, service, second.JobID)
	views, err = LoadViews(t.Context(), f.db, []string{f.publication.ID})
	require.NoError(t, err)
	require.Equal(t, StateDeleted, views[f.rendition.ID].State)
}

func TestRequestRefusesWhatCannotBeDeleted(t *testing.T) {
	f := seed(t, "tiktok", "video.publish")
	service := New(f.db, staticTokens{})
	_, err := service.Request(t.Context(), "ws-1", f.publication.ID, f.account.ID, "user-1")
	var unsupported *UnsupportedError
	require.ErrorAs(t, err, &unsupported)
	require.Equal(t, "TikTok doesn't let apps delete posts. Delete it in the TikTok app.", unsupported.Reason)

	_, err = f.db.NewUpdate().Model((*models.SocialAccount)(nil)).Set("platform = 'instagram', granted_scopes = 'instagram_basic'").Where("id = ?", f.account.ID).Exec(t.Context())
	require.NoError(t, err)
	_, err = service.Request(t.Context(), "ws-1", f.publication.ID, f.account.ID, "user-1")
	var reconnect *ReconnectError
	require.ErrorAs(t, err, &reconnect)

	_, err = f.db.NewUpdate().Model((*models.Rendition)(nil)).Set("status = ?", models.RenditionStatusScheduled).Where("id = ?", f.rendition.ID).Exec(t.Context())
	require.NoError(t, err)
	_, err = service.Request(t.Context(), "ws-1", f.publication.ID, f.account.ID, "user-1")
	require.ErrorIs(t, err, ErrNotPublished)

	count, err := f.db.NewSelect().Table("jobs").Where("type = ?", jobregistry.TypePostmovoPostDelete).Count(t.Context())
	require.NoError(t, err)
	require.Zero(t, count)
}

func TestPostsGoneFromTheNetworkReadAsGone(t *testing.T) {
	f := seed(t, "facebook", "pages_manage_posts")
	noticed := time.Date(2026, time.December, 20, 8, 0, 0, 0, time.UTC)
	_, err := f.db.NewInsert().Model(&models.AnalyticsSyncState{
		ID: "rendition:" + f.rendition.ID, WorkspaceID: "ws-1", SubjectType: "rendition", SubjectID: f.rendition.ID,
		SocialAccountID: f.account.ID, Platform: "facebook", Status: string(platform.AnalyticsStatusNotFound),
		MetricsJSON: "{}", MetricMetadataJSON: "{}", CreatedAt: noticed, UpdatedAt: noticed,
	}).Exec(t.Context())
	require.NoError(t, err)

	views, err := LoadViews(t.Context(), f.db, []string{f.publication.ID})
	require.NoError(t, err)
	require.Len(t, views, 1)
	require.Equal(t, StateGone, views[f.rendition.ID].State)
	require.True(t, noticed.Equal(views[f.rendition.ID].At))
	require.True(t, views[f.rendition.ID].Support.Supported)
}

// botDeleter posts with PostMovo's own credential, as Telegram does.
type botDeleter struct{ fakeDeleter }

func (*botDeleter) UsesInstanceCredential() bool { return true }

func TestDeletingWithAnInstanceCredentialNeedsNoAccountToken(t *testing.T) {
	f := seed(t, "telegram", "")
	deleter := &botDeleter{}
	service := New(f.db, nil)
	service.SetProvider("telegram", deleter)
	deletion, err := service.Request(t.Context(), "ws-1", "pub-1", f.account.ID, "user-1")
	require.NoError(t, err)
	runJob(t, f, service, deletion.JobID)
	require.Equal(t, []string{"|page-1_99"}, deleter.calls)
	require.NoError(t, f.db.NewSelect().Model(deletion).WherePK().Scan(t.Context()))
	require.Equal(t, StateDeleted, deletion.State)

	code, message := failureFor("telegram", fmt.Errorf("telegram delete post: %w", platform.ErrPostDeleteUnsupported))
	require.Equal(t, "unsupported", code)
	require.Equal(t, "Telegram no longer lets PostMovo delete this post. Delete it in the Telegram app.", message)
}
