package providerreadiness

import (
	"testing"

	"github.com/openpost/backend/internal/platform"
	"github.com/stretchr/testify/require"
)

// Evidence gathered in Pinterest's API Sandbox must not certify the same app
// in production.
func TestPinterestSandboxHasItsOwnFingerprint(t *testing.T) {
	t.Parallel()
	app := platform.AppConfig{Provider: "pinterest", ClientID: "pin-client", RedirectURI: "https://app.test/callback"}
	production, err := AppFingerprint(app)
	require.NoError(t, err)
	app.Sandbox = true
	sandbox, err := AppFingerprint(app)
	require.NoError(t, err)
	require.NotEqual(t, production, sandbox)
}
