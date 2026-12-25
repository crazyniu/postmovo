package capabilities_test

import (
	"slices"
	"testing"

	"github.com/openpost/backend/internal/capabilities"
	"github.com/stretchr/testify/require"
)

// A Story of Instagram or a Facebook Page has no public comments, so it offers
// no first comment. One written for another format must not block the Story.
func TestMetaStoriesOfferNoFirstComment(t *testing.T) {
	t.Parallel()
	for profile, wanted := range map[string]bool{
		"instagram.feed": true, "instagram.story": false,
		"facebook.photo": true, "facebook.story": false,
	} {
		t.Run(profile, func(t *testing.T) {
			t.Parallel()
			resolved := metaPicture(profile, map[string]any{"first_comment": "Link below"})
			require.Equal(t, profile, resolved.OutputProfile)
			require.Equal(t, wanted, slices.Contains(settingKeys(resolved.Settings), "first_comment"))
			for _, issue := range resolved.Issues {
				require.NotEqual(t, "first_comment", issue.Field, issue.Message)
			}
		})
	}
}

func TestFacebookStoryTakesNoVideoTitle(t *testing.T) {
	t.Parallel()
	for profile, wanted := range map[string]bool{"facebook.reel": true, "facebook.story": false} {
		resolved := capabilities.Resolve(capabilities.ProviderFacebook, capabilities.ResolveInput{
			Intent: capabilities.IntentPost, RequestedOutputProfile: profile,
			Settings: map[string]any{"video_title": "Morning steam"},
			Segments: []capabilities.ResolveSegment{{ID: "post", Media: []capabilities.MediaItem{{ID: "clip", MimeType: "video/mp4", URL: "https://example.test/clip.mp4", PublicURLReady: true, AnalysisStatus: "ready", DurationMS: 20_000}}}},
		})
		require.Equal(t, profile, resolved.OutputProfile)
		require.Equal(t, wanted, slices.Contains(settingKeys(resolved.Settings), "video_title"), profile)
		for _, issue := range resolved.Issues {
			require.NotEqual(t, "video_title", issue.Field, issue.Message)
		}
	}
}

func TestInstagramTagsPeopleAndLabelsAIInEveryFormat(t *testing.T) {
	t.Parallel()
	video := []capabilities.MediaItem{{ID: "clip", MimeType: "video/mp4", URL: "https://example.test/clip.mp4", PublicURLReady: true, AnalysisStatus: "ready", DurationMS: 20_000}}
	for name, resolved := range map[string]capabilities.ResolvedCapability{
		"feed":  metaPicture("instagram.feed", nil),
		"story": metaPicture("instagram.story", nil),
		"reel": capabilities.Resolve(capabilities.ProviderInstagram, capabilities.ResolveInput{
			Intent: capabilities.IntentPost, RequestedOutputProfile: "instagram.reel",
			Segments: []capabilities.ResolveSegment{{ID: "post", Media: video}},
		}),
	} {
		keys := settingKeys(resolved.Settings)
		require.Contains(t, keys, "user_tags", name)
		require.Contains(t, keys, "is_ai_generated", name)
	}
}

func metaPicture(profile string, settings map[string]any) capabilities.ResolvedCapability {
	provider := capabilities.ProviderInstagram
	if profile[:2] == "fa" {
		provider = capabilities.ProviderFacebook
	}
	return capabilities.Resolve(provider, capabilities.ResolveInput{
		Intent: capabilities.IntentPost, RequestedOutputProfile: profile,
		Segments: []capabilities.ResolveSegment{{
			ID: "post", Body: "hello", Settings: settings,
			Media: []capabilities.MediaItem{{ID: "image", MimeType: "image/jpeg", URL: "https://example.test/image.jpg", PublicURLReady: true}},
		}},
	})
}
