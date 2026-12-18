package workflows

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFeedExcerptKeepsShortPlainText(t *testing.T) {
	t.Parallel()
	require.Equal(t, "New levels and a hint system.", feedExcerpt("<p>New levels\n\n  and a <b>hint</b> system.</p><script>alert(1)</script>"))

	long := feedExcerpt("<p>" + strings.Repeat("é", 400) + "</p>")
	require.True(t, strings.HasSuffix(long, "…"))
	require.LessOrEqual(t, len(long), maxFeedExcerptBytes+len("…"))
	require.True(t, strings.ToValidUTF8(long, "") == long, "a cut never splits a character")
}
