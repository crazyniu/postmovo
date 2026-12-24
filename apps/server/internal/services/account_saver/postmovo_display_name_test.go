package account_saver

import (
	"testing"

	"github.com/openpost/backend/internal/platform"
	"github.com/openpost/backend/internal/services/crypto"
	"github.com/stretchr/testify/require"
)

func TestDisplayNameIsSavedAndKeptWhenANetworkLeavesItOut(t *testing.T) {
	ctx, db := t.Context(), createTestDB(t)
	seedWorkspaceMember(t, db, "ws", "user")
	saver := NewAccountSaver(db, crypto.NewTokenEncryptor("test-secret-key-for-testing-only"))
	input := SaveAccountInput{
		Actor: accountSaverActor("user"), UserID: "user", WorkspaceID: "ws", PlatformName: "threads",
		AccountID: "42", AccountUsername: "littlejoy", DisplayName: "Little Joy", Token: &platform.TokenResult{AccessToken: "one"},
	}
	for _, step := range []struct{ given, want string }{
		{"Little Joy", "Little Joy"}, {"", "Little Joy"}, {"Little Joy Games", "Little Joy Games"},
	} {
		input.DisplayName = step.given
		_, err := saver.SaveAccountFromInput(ctx, input)
		require.NoError(t, err)
		var stored string
		require.NoError(t, db.NewSelect().Table("social_accounts").Column("display_name").Where("account_id = '42'").Scan(ctx, &stored))
		require.Equal(t, step.want, stored)
	}

	input.AccountID, input.AccountUsername, input.DisplayName = "43", "nameless", ""
	account, err := saver.SaveAccountFromInput(ctx, input)
	require.NoError(t, err)
	require.Equal(t, "nameless", account.DisplayName, "the username stands in")
}
