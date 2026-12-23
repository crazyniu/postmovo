package publisher

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/platform"
	"github.com/openpost/backend/internal/services/crypto"
	"github.com/openpost/backend/internal/services/lifecycle"
)

// twoChannelAdapter refuses one account's sign-in and publishes every other one.
type twoChannelAdapter struct {
	*fakePublisherAdapter
	expired string
	calls   []string
}

func (a *twoChannelAdapter) Publish(ctx context.Context, credential, accountID string, req *platform.PublishRequest) (platform.PublishResult, error) {
	a.calls = append(a.calls, accountID)
	a.publishErr = nil
	if accountID == a.expired {
		a.publishErr = &platform.HTTPError{StatusCode: 401, Code: "token_expired"}
	}
	a.externalID = accountID + "-post"
	return a.fakePublisherAdapter.Publish(ctx, credential, accountID, req)
}

// One channel's expired sign-in must not hold back the other channel, and
// trying again after reconnecting must not post to the working one twice.
func TestAnExpiredChannelFailsAloneAndIsTheOnlyOneSentAgain(t *testing.T) {
	t.Parallel()
	adapter := &twoChannelAdapter{fakePublisherAdapter: &fakePublisherAdapter{}, expired: "x-expired"}
	srv := newPublisherLifecycleTestServer(t, adapter)
	ctx := t.Context()
	credential, err := crypto.NewTokenEncryptor("test-secret-key").Encrypt("expired-token")
	require.NoError(t, err)
	now := time.Now().UTC()
	for _, model := range []any{
		&models.OAuthGrant{
			ID: "grant-2", WorkspaceID: "ws-1", Provider: "x", AccessTokenEnc: credential,
			ValidationStatus: "valid", ValidatedAt: now.Add(-time.Minute),
		},
		&models.SocialAccount{
			ID: "account-2", WorkspaceID: "ws-1", Platform: "x", AccountID: "x-expired", Slug: "x-expired",
			AccessTokenEnc: credential, OAuthGrantID: "grant-2", IsActive: true, CreatedAt: now,
		},
		&models.Rendition{
			ID: "rendition-2", PublicationID: "publication-1", SocialAccountID: "account-2", TargetKey: "x:account-2",
			Position: 1, Platform: "x", Profile: models.ContentProfileShortText, Body: "Launch update",
			Status: models.RenditionStatusReady,
		},
	} {
		_, err := srv.db.NewInsert().Model(model).Exec(ctx)
		require.NoError(t, err)
	}
	load := func(id string) models.Rendition {
		t.Helper()
		var rendition models.Rendition
		require.NoError(t, srv.db.NewSelect().Model(&rendition).Where("id = ?", id).Scan(ctx))
		return rendition
	}

	require.NoError(t, srv.publishPublication(t))
	require.ElementsMatch(t, []string{"x-account", "x-expired"}, adapter.calls)
	working, failed := load("rendition-1"), load("rendition-2")
	require.Equal(t, models.RenditionStatusPublished, working.Status)
	require.Equal(t, "x-account-post", working.ExternalID)
	require.Equal(t, models.RenditionStatusFailed, failed.Status)
	// The server first tried to renew the sign-in, which this network cannot.
	require.Equal(t, FailureReconnectRequired, failed.ErrorKind)
	require.Equal(t, FailureActionReconnect, failed.ErrorAction)

	// The person reconnects the channel and tries the failed part again.
	adapter.expired, adapter.calls = "", nil
	retryable, err := lifecycle.RetryableFailedRenditions(ctx, srv.db, "publication-1")
	require.NoError(t, err)
	require.Len(t, retryable, 1)
	require.Equal(t, "rendition-2", retryable[0].ID)
	_, err = srv.db.NewUpdate().Model((*models.Rendition)(nil)).
		Set("status = ?", models.RenditionStatusScheduled).Where("id = ?", "rendition-2").Exec(ctx)
	require.NoError(t, err)
	srv.jobID, srv.batchID = uuid.NewString(), uuid.NewString()
	require.NoError(t, srv.publishPublication(t))
	require.Equal(t, []string{"x-expired"}, adapter.calls)
	require.Equal(t, models.RenditionStatusPublished, load("rendition-2").Status)
	require.Equal(t, working.PublishedAt, load("rendition-1").PublishedAt)
	var publication models.Publication
	require.NoError(t, srv.db.NewSelect().Model(&publication).Where("id = ?", "publication-1").Scan(ctx))
	require.Equal(t, models.PublicationStatusPublished, publication.Status)
}
