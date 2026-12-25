package capabilities

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// Mastodon refuses a video beside other files, so the composer says it before
// the post goes out.
func TestAVideoStandsAloneOnMastodon(t *testing.T) {
	t.Parallel()
	file := func(id, mimeType string) MediaItem {
		return MediaItem{ID: id, MimeType: mimeType, Size: 1 << 20, Width: 1080, Height: 1080, AnalysisStatus: "ready"}
	}
	photo, second, video := file("photo", "image/jpeg"), file("second", "image/png"), file("video", "video/mp4")
	video.DurationMS = 5000
	for name, test := range map[string]struct {
		segments []ResolveSegment
		want     bool
	}{
		"two pictures":        {[]ResolveSegment{{ID: "a", Body: "Text", Media: []MediaItem{photo, second}}}, true},
		"a video":             {[]ResolveSegment{{ID: "a", Body: "Text", Media: []MediaItem{video}}}, true},
		"a picture and video": {[]ResolveSegment{{ID: "a", Body: "Text", Media: []MediaItem{photo, video}}}, false},
		"both in a thread":    {[]ResolveSegment{{ID: "a", Body: "Text", Media: []MediaItem{photo, video}}, {ID: "b", Body: "Reply"}}, false},
	} {
		resolved := Resolve(ProviderMastodon, ResolveInput{Segments: test.segments})
		require.Equal(t, test.want, resolved.Compatible, "%s: %s %+v", name, resolved.OutputProfile, resolved.Issues)
	}
}
