package handlers

import (
	"testing"
	"time"

	"github.com/openpost/backend/internal/models"
	"github.com/stretchr/testify/require"
)

func TestAccountConnectionDetailsTellWhenAnyoneMustSignInAgain(t *testing.T) {
	expires := time.Date(2027, 1, 30, 0, 0, 0, 0, time.UTC)
	account := models.SocialAccount{ID: "account", IsActive: true, GrantedScopes: "pages_show_list,instagram_basic"}

	fixed := accountConnectionDetails(account, models.OAuthGrant{AccessTokenExpiresAt: expires, GrantedScopes: "instagram_basic business_management"})
	require.False(t, fixed.RenewsItself)
	require.Equal(t, expires, *fixed.ExpiresAt)
	require.Equal(t, []string{"business_management", "instagram_basic", "pages_show_list"}, fixed.Permissions)

	renewing := accountConnectionDetails(account, models.OAuthGrant{AccessTokenExpiresAt: expires, RefreshTokenEnc: []byte("r")})
	require.True(t, renewing.RenewsItself)
	require.Nil(t, renewing.ExpiresAt, "an hourly token that renews itself is no date to show")
	require.Nil(t, renewing.CheckedAt)

	bare := accountConnectionDetails(models.SocialAccount{ID: "bot"}, models.OAuthGrant{})
	require.NotNil(t, bare.Permissions)
	require.Empty(t, bare.Permissions)
}
