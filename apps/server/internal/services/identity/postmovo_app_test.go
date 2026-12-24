package identity

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAppReturnURLLeavesWebSignInsAlone(t *testing.T) {
	t.Parallel()
	require.Empty(t, AppReturnURL("web-state", "code", ""))
	require.Equal(t, "postmovo://signed-in?error=access_denied&state=app-1", AppReturnURL("app-1", "", "access_denied"))
}
