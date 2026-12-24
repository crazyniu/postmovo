package account_saver

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/platform"
	"github.com/openpost/backend/internal/services/crypto"
	"github.com/openpost/backend/internal/services/postmovoplans"
)

func TestThePlanDecidesWhichChannelsConnect(t *testing.T) {
	ctx, db := t.Context(), createTestDB(t)
	seedWorkspaceMember(t, db, "ws", "user")
	plans := postmovoplans.NewService(db)
	saver := NewAccountSaver(db, crypto.NewTokenEncryptor("test-secret-key-for-testing-only"))
	saver.SetEntitlement(plans)
	connect := func(network string) error {
		_, err := saver.SaveAccountFromInput(ctx, SaveAccountInput{
			Actor: accountSaverActor("user"), UserID: "user", WorkspaceID: "ws", PlatformName: network,
			AccountID: "channel", AccountUsername: "@channel", Token: &platform.TokenResult{AccessToken: "token"},
		})
		return err
	}
	var limit SocialAccountLimitError
	require.ErrorAs(t, connect("x"), &limit, "Free leaves X out")
	require.Contains(t, string(limit), "X is part of the paid plans")
	require.NoError(t, connect("threads"))

	_, err := plans.SetPlan(ctx, "organization-ws", postmovoplans.Essentials, 0, "monthly")
	require.NoError(t, err)
	require.NoError(t, connect("x"))
	_, err = plans.SetPlan(ctx, "organization-ws", postmovoplans.Free, 0, "monthly")
	require.NoError(t, err)
	require.NoError(t, connect("x"), "a connected channel can always be connected again")
}
