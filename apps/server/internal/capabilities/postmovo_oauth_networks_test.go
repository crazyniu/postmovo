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

func TestDribbbleAsksForItsTitleInEveryDraft(t *testing.T) {
	t.Parallel()
	picture, video := MediaItem{ID: "m1", MimeType: "image/png"}, MediaItem{ID: "m2", MimeType: "video/mp4"}
	for name, input := range map[string]ResolveInput{
		"text":     {Segments: []ResolveSegment{{ID: "s1", Body: "Notes"}}},
		"link":     {Segments: []ResolveSegment{{ID: "s1", Body: "https://example.com"}}, SourceURL: "https://example.com"},
		"picture":  {Segments: []ResolveSegment{{ID: "s1", Media: []MediaItem{picture}}}},
		"pictures": {Segments: []ResolveSegment{{ID: "s1", Media: []MediaItem{picture, picture}}}},
		"video":    {Segments: []ResolveSegment{{ID: "s1", Media: []MediaItem{video}}}},
		"mixed":    {Segments: []ResolveSegment{{ID: "s1", Media: []MediaItem{picture, video}}}},
	} {
		required := []string{}
		for _, group := range Resolve(ProviderDribbble, input).SettingGroups {
			for _, setting := range group.Settings {
				if setting.Required {
					required = append(required, setting.Key)
				}
			}
		}
		require.Equal(t, []string{"title"}, required, name)
	}
}

func TestAnEmailAsksForItsSubject(t *testing.T) {
	t.Parallel()
	issues := Validate(ProviderListmonk, models.ContentProfileShortText, "Hello", "", "", nil, map[string]any{"list": "1"})
	messages := make([]string, 0, len(issues))
	for _, issue := range issues {
		messages = append(messages, issue.Message)
	}
	require.Contains(t, messages, "Subject is required")
	require.NotContains(t, messages, "Title is required")
}
