package capabilities

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// Pixelfed refuses a post without a picture; only replies may be text.
func TestPixelfedNeedsAPicture(t *testing.T) {
	t.Parallel()
	photo := []MediaItem{{ID: "photo", MimeType: "image/jpeg", Size: 1 << 20, Width: 1080, Height: 1080, AnalysisStatus: "ready"}}
	for name, tc := range map[string]struct {
		textCard string
		segments []ResolveSegment
		want     bool
		output   string
	}{
		"photo":                    {"off", []ResolveSegment{{ID: "a", Body: "Text", Media: photo}}, true, "pixelfed.post"},
		"text":                     {"off", []ResolveSegment{{ID: "a", Body: "Text"}}, false, "pixelfed.post"},
		"text as a picture":        {"text_only", []ResolveSegment{{ID: "a", Body: "Text"}}, true, "pixelfed.post"},
		"link":                     {"off", []ResolveSegment{{ID: "a", Body: "https://example.com"}}, false, "pixelfed.post"},
		"thread":                   {"off", []ResolveSegment{{ID: "a", Body: "Text", Media: photo}, {ID: "b", Body: "Reply"}}, true, "pixelfed.thread"},
		"thread without a picture": {"off", []ResolveSegment{{ID: "a", Body: "Text"}, {ID: "b", Body: "Reply"}}, false, "pixelfed.thread"},
	} {
		settings := map[string]any{"text_card": tc.textCard}
		resolved := Resolve(ProviderPixelfed, ResolveInput{Settings: settings, Segments: tc.segments})
		require.Equal(t, tc.want, resolved.Compatible, "%s: %s %+v", name, resolved.OutputProfile, resolved.Issues)
		require.Equal(t, tc.output, resolved.OutputProfile, name)
		ApplyAccountConstraints(&resolved, AccountConstraintInput{Settings: settings, Segments: tc.segments, Constraints: map[string]any{"text_limit": 1000}})
		require.Equal(t, tc.want, resolved.Compatible, "%s with the server's limits: %+v", name, resolved.Issues)
	}
}
