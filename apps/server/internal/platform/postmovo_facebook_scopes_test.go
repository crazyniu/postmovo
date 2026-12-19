package platform

import (
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// Meta's Page use case does not offer pages_messaging; requesting it makes
// the consent dialog reject the whole request as invalid scopes.
func TestFacebookAuthURLRequestsPagePermissionsWithoutMessenger(t *testing.T) {
	raw, _ := NewFacebookAdapter("app-id", "secret", "https://app.example.com/api/v1/accounts/facebook/callback").GenerateAuthURL("state-1")
	parsed, err := url.Parse(raw)
	require.NoError(t, err)

	scopes := strings.Split(parsed.Query().Get("scope"), ",")
	require.ElementsMatch(t, []string{
		"business_management",
		"pages_show_list",
		"pages_read_engagement",
		"pages_read_user_content",
		"pages_manage_engagement",
		"pages_manage_metadata",
		"pages_manage_posts",
	}, scopes)
}
