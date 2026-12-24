package lifecycle_test

import (
	"testing"
	"time"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/platform"
	"github.com/openpost/backend/internal/services/lifecycle"
	"github.com/openpost/backend/internal/services/providerwrite"
	"github.com/openpost/backend/internal/testdb"
	"github.com/stretchr/testify/require"
)

// A sign-in that ended, a channel the plan locks, a disabled owner, a network
// out of reach and a community nobody knows all stop a destination before
// anything is sent. Once that is put right, it can be retried.
func TestRetryOnceTheCauseIsGoneWhenNothingWasSent(t *testing.T) {
	t.Parallel()
	db := testdb.New(t)
	ctx := t.Context()
	_, err := db.NewInsert().Model(&models.User{ID: "user", Email: "user@example.test"}).Exec(ctx)
	require.NoError(t, err)
	_, err = db.NewInsert().Model(&models.Workspace{ID: "ws", Name: "Workspace"}).Exec(ctx)
	require.NoError(t, err)
	_, err = db.NewInsert().Model(&models.Publication{ID: "post", WorkspaceID: "ws", CreatedByID: "user", Title: "Post", SourceContent: "Post", MetadataJSON: "{}", ReleasePlanJSON: "{}"}).Exec(ctx)
	require.NoError(t, err)
	for _, id := range []string{"a", "b", "c", "d", "e", "f"} {
		_, err = db.NewInsert().Model(&models.SocialAccount{ID: id, WorkspaceID: "ws", Slug: id, Platform: "youtube", AccountID: "provider-" + id, AccountUsername: id, AccessTokenEnc: []byte("token"), IsActive: true, CapabilityState: "{}"}).Exec(ctx)
		require.NoError(t, err)
	}
	renditions := []models.Rendition{
		{ID: "signed-out", PublicationID: "post", SocialAccountID: "a", TargetKey: "youtube:a", Position: 0, Status: models.RenditionStatusFailed, ErrorKind: "reconnect_required", ErrorAction: "reconnect", SettingsJSON: "{}"},
		{ID: "out-of-reach", PublicationID: "post", SocialAccountID: "b", TargetKey: "youtube:b", Position: 1, Status: models.RenditionStatusFailed, ErrorKind: "network", ErrorAction: "retry", SettingsJSON: "{}"},
		{ID: "signed-out-after-send", PublicationID: "post", SocialAccountID: "c", TargetKey: "youtube:c", Position: 2, Status: models.RenditionStatusFailed, ErrorKind: "reconnect_required", ErrorAction: "reconnect", SettingsJSON: "{}"},
		{ID: "locked-by-plan", PublicationID: "post", SocialAccountID: "d", TargetKey: "youtube:d", Position: 3, Status: models.RenditionStatusFailed, ErrorKind: "billing_required", ErrorAction: "billing", SettingsJSON: "{}"},
		{ID: "owner-disabled", PublicationID: "post", SocialAccountID: "e", TargetKey: "youtube:e", Position: 4, Status: models.RenditionStatusFailed, ErrorKind: "validation", ErrorCode: "account_disabled", ErrorAction: "retry", SettingsJSON: "{}"},
		{ID: "unknown-community", PublicationID: "post", SocialAccountID: "f", TargetKey: "youtube:f", Position: 5, Status: models.RenditionStatusFailed, ErrorKind: "validation", ErrorCode: "community_unknown", ErrorAction: "edit", SettingsJSON: "{}"},
	}
	for index := range renditions {
		_, err := db.NewInsert().Model(&renditions[index]).Exec(ctx)
		require.NoError(t, err)
	}
	recordDelivery := func(renditionID, account, targetKey, attemptID, state string, safety platform.PublishRetrySafety) {
		t.Helper()
		_, err := db.NewInsert().Model(&models.ProviderWriteAttempt{
			ID: attemptID, OperationID: "operation-" + attemptID, AttemptNumber: 1, WorkspaceID: "ws",
			SocialAccountID: account, TargetKey: targetKey, Provider: "youtube", Operation: "publish",
			PayloadFingerprint: "sha256:" + attemptID, Status: "prepared", SubmissionState: "not_sent", RetrySafety: string(safety),
		}).Exec(ctx)
		require.NoError(t, err)
		_, err = db.NewInsert().Model(&models.ProviderDelivery{
			ID: "delivery-" + renditionID, WorkspaceID: "ws", PublicationID: "post", RenditionID: renditionID,
			SocialAccountID: account, TargetKey: targetKey, Provider: "youtube", State: state, RetrySafety: string(safety),
			CurrentAttemptID: attemptID, CurrentAttemptNumber: 1, CurrentAttemptCreatedAt: time.Now().UTC(),
		}).Exec(ctx)
		require.NoError(t, err)
	}
	// This one reached YouTube before its sign-in failed; the delivery rule decides.
	recordDelivery("signed-out-after-send", "c", "youtube:c", "attempt-c", providerwrite.DeliveryAmbiguous, platform.PublishRetryNever)

	retryable, err := lifecycle.RetryableFailedRenditions(ctx, db, "post")
	require.NoError(t, err)
	ids := make([]string, 0, len(retryable))
	for _, rendition := range retryable {
		ids = append(ids, rendition.ID)
	}
	require.Equal(t, []string{"signed-out", "out-of-reach", "locked-by-plan", "owner-disabled", "unknown-community"}, ids)

	inspected, err := lifecycle.RetryableDelivery(ctx, db, renditions[0])
	require.NoError(t, err)
	_, err = lifecycle.RetryableDelivery(ctx, db, renditions[2])
	require.ErrorIs(t, err, lifecycle.ErrRetryNeedsRecovery)

	// A send that starts after the retry was inspected changes the outcome.
	require.NoError(t, lifecycle.RequireUnchangedRetry(ctx, db, renditions[0], inspected))
	recordDelivery("signed-out", "a", "youtube:a", "attempt-a", providerwrite.DeliveryAmbiguous, platform.PublishRetryNever)
	require.ErrorIs(t, lifecycle.RequireUnchangedRetry(ctx, db, renditions[0], inspected), lifecycle.ErrRetryOutcomeChanged)
}
