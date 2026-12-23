package account_saver

import (
	"testing"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/platform"
	"github.com/openpost/backend/internal/services/crypto"
	"github.com/openpost/backend/internal/services/notifications"
	"github.com/stretchr/testify/require"
)

// The channel list reads the stored failure for its "Requires refreshing" mark,
// so a refreshed channel must lose it without waiting for the next check.
func TestReconnectClearsTheStoredCredentialFailure(t *testing.T) {
	ctx, db := t.Context(), createTestDB(t)
	seedWorkspaceMember(t, db, "ws", "user")
	saver := NewAccountSaver(db, crypto.NewTokenEncryptor("test-secret-key-for-testing-only"))
	input := SaveAccountInput{
		Actor: accountSaverActor("user"), UserID: "user", WorkspaceID: "ws", PlatformName: "youtube",
		AccountID: "channel", AccountUsername: "@channel", Token: &platform.TokenResult{AccessToken: "old"},
	}
	broken, err := saver.SaveAccountFromInput(ctx, input)
	require.NoError(t, err)
	input.AccountID = "other"
	untouched, err := saver.SaveAccountFromInput(ctx, input)
	require.NoError(t, err)
	_, err = db.NewUpdate().Model((*models.SocialAccount)(nil)).
		Set("preflight_failure = 'auth_expired'").Set("credential_failure_generation = 1").
		Where("workspace_id = 'ws'").Exec(ctx)
	require.NoError(t, err)
	reminders := []models.UserNotification{
		{ID: "broken", UserID: "user", WorkspaceID: "ws", Type: notifications.TypeAccountNeedsAttention, Title: "t", DedupKey: "1", PayloadJSON: `{"account_id":"` + broken.ID + `"}`},
		{ID: "other", UserID: "user", WorkspaceID: "ws", Type: notifications.TypeAccountNeedsAttention, Title: "t", DedupKey: "2", PayloadJSON: `{"account_id":"` + untouched.ID + `"}`},
	}
	_, err = db.NewInsert().Model(&reminders).Exec(ctx)
	require.NoError(t, err)

	input.AccountID = "channel"
	input.Token = &platform.TokenResult{AccessToken: "new"}
	refreshed, err := saver.SaveAccountFromInput(ctx, input)
	require.NoError(t, err)
	require.Equal(t, broken.ID, refreshed.ID)

	var stored models.SocialAccount
	require.NoError(t, db.NewSelect().Model(&stored).Where("id = ?", broken.ID).Scan(ctx))
	require.Empty(t, stored.PreflightFailure)
	require.Equal(t, int64(1), stored.CredentialFailureGeneration, "a later break still claims a fresh generation")
	var other models.SocialAccount
	require.NoError(t, db.NewSelect().Model(&other).Where("id = ?", untouched.ID).Scan(ctx))
	require.Equal(t, "auth_expired", other.PreflightFailure, "only the refreshed channel heals")

	var unread []string
	require.NoError(t, db.NewSelect().Model((*models.UserNotification)(nil)).Column("id").Where("read_at IS NULL").Scan(ctx, &unread))
	require.Equal(t, []string{"other"}, unread, "only the refreshed channel's reminder is read")
}
