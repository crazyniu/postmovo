package capabilities

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/require"
)

// Without a language the networks refuse the captions after the video is already up.
func TestCaptionFileNeedsItsLanguage(t *testing.T) {
	t.Parallel()
	clip := []MediaItem{{ID: "clip", MimeType: "video/mp4", Size: 1 << 20, Width: 1280, Height: 720, DurationMS: 30_000, AnalysisStatus: "ready"}}
	for _, provider := range []string{ProviderYouTube, ProviderPeerTube} {
		asksForLanguage := func(captions map[string]any) bool {
			settings := map[string]any{"title": "Launch", "privacy": "public", "category_id": "22"}
			if provider == ProviderPeerTube {
				delete(settings, "category_id")
			}
			for key, value := range captions {
				settings[key] = value
			}
			resolved := Resolve(provider, ResolveInput{Settings: settings, Segments: []ResolveSegment{{ID: "a", Body: "Text", Media: clip}}})
			return slices.ContainsFunc(resolved.Issues, func(issue ValidationIssue) bool { return issue.Field == "caption_language" })
		}
		require.False(t, asksForLanguage(nil), provider)
		require.True(t, asksForLanguage(map[string]any{"caption_media_id": "captions"}), provider)
		require.False(t, asksForLanguage(map[string]any{"caption_media_id": "captions", "caption_language": "de"}), provider)
	}
}
