package capabilities

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/models"
)

func TestAPostWithADeletedFileAsksForAnotherOne(t *testing.T) {
	t.Parallel()
	for _, mimeType := range []string{"image/jpeg", "video/mp4"} {
		gone := MediaItem{ID: "gone", MimeType: mimeType, AnalysisStatus: models.MediaFileDeleted}
		resolved := Resolve(ProviderMastodon, ResolveInput{Segments: []ResolveSegment{{ID: "a", Body: "Text", Media: []MediaItem{gone}}}})
		require.False(t, resolved.Compatible, mimeType)
		require.Len(t, resolved.Issues, 1, mimeType)
		require.Equal(t, "media_file_deleted", resolved.Issues[0].Code)
		require.Equal(t, "gone", resolved.Issues[0].MediaID)
		require.Equal(t, models.MediaFileDeletedMessage, resolved.Issues[0].Message)
	}
}
