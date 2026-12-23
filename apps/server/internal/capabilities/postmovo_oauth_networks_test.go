package capabilities

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/models"
)

func TestDribbbleShotNeedsFourByThreeAndAShortTitle(t *testing.T) {
	t.Parallel()
	problems := func(width, height int, title string) []string {
		media := []MediaItem{{ID: "m1", MimeType: "image/png", Width: width, Height: height}}
		issues := Validate(ProviderDribbble, models.ContentProfileImagePost, "Notes", "", "", media, map[string]any{"title": title})
		out := make([]string, 0, len(issues))
		for _, issue := range issues {
			out = append(out, issue.Severity+": "+issue.Message)
		}
		return out
	}
	require.Empty(t, problems(800, 600, strings.Repeat("a", 64)))
	require.Equal(t, []string{"error: Use this aspect ratio: 4:3"}, problems(1000, 1000, "Planner"))
	require.Len(t, problems(800, 600, strings.Repeat("a", 65)), 1)
}

func TestDribbbleAsksForItsTitleBeforeThePictureIsAdded(t *testing.T) {
	t.Parallel()
	resolved := Resolve(ProviderDribbble, ResolveInput{Segments: []ResolveSegment{{ID: "s1", Body: "Notes"}}})
	required := []string{}
	for _, group := range resolved.SettingGroups {
		for _, setting := range group.Settings {
			if setting.Required {
				required = append(required, setting.Key)
			}
		}
	}
	require.Equal(t, []string{"title"}, required)
}
