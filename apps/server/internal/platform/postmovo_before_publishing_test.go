package platform_test

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/openpost/backend/internal/deliveryfailure"
	"github.com/openpost/backend/internal/platform"
	"github.com/openpost/backend/internal/services/providerwrite"
	"github.com/stretchr/testify/require"
)

// Opening an upload, sending its file, an unpublished photo and a container
// make nothing public. When such a step fails, nobody is asked to look for the
// post on the network, and PostMovo sends it again by itself.
func TestMetaFailureBeforePublishingIsSentAgain(t *testing.T) {
	reel := platform.PublishRequest{
		Profile: "short_video", OutputProfile: "facebook.reel", Content: "Launch reel",
		PlatformMediaIDs: []string{"https://media.example/reel.mp4"},
		Media:            []platform.MediaItem{{ID: "media", MimeType: "video/mp4"}},
	}
	photo := platform.PublishRequest{
		Content:          "Launch update",
		PlatformMediaIDs: []string{"https://media.example/photo.jpg"},
		Media:            []platform.MediaItem{{ID: "media", MimeType: "image/jpeg"}},
	}
	story := photo
	story.Profile = "story"
	for _, tc := range []struct {
		name, provider, account, failingPath string
		request                              platform.PublishRequest
	}{
		{"facebook reel opens its upload", "facebook", "page-1", "/page-1/video_reels", reel},
		{"facebook reel sends its file", "facebook", "page-1", "/video-1", reel},
		{"facebook photos", "facebook", "page-1", "/page-1/photos", facebookPhotoRequest(2)},
		{"facebook photo story", "facebook", "page-1", "/page-1/photos", story},
		{"instagram photo", "instagram", "ig-1", "/ig-1/media", photo},
	} {
		t.Run(tc.name, func(t *testing.T) {
			run := runMetaWrite(t, metaWriteScenario{
				provider: tc.provider, account: tc.account, request: tc.request,
				answers: func(t *testing.T, status int) func(*http.Request, url.Values) (int, string) {
					return func(r *http.Request, form url.Values) (int, string) {
						if strings.HasSuffix(r.URL.Path, tc.failingPath) {
							return status, unknownErrorBody
						}
						require.Equal(t, "start", form.Get("upload_phase"), "nothing after the failed step may be sent: %s", r.URL.Path)
						return http.StatusOK, `{"video_id":"video-1","upload_url":"https://rupload.facebook.com/video-1"}`
					}
				},
			}, http.StatusServiceUnavailable)

			require.Error(t, run.err)
			require.False(t, providerwrite.IsAmbiguous(run.err), "%v", run.err)
			_, pending := providerwrite.IsPending(run.err)
			require.False(t, pending, "%v", run.err)
			require.True(t, deliveryfailure.Classify(run.err).Retryable)
			require.Equal(t, providerwrite.DeliveryRejected, run.delivery(t).State)
			require.NoError(t, run.manualRetry(t))

			require.Error(t, run.executeAgain(t))
			require.Equal(t, 2, run.sends, "the next try sends the post afresh")
			require.Zero(t, run.resumes)
		})
	}
}

// TikTok is asked who may see the post before anything is submitted.
func TestTikTokFailureBeforeSubmittingIsSafeToRepeat(t *testing.T) {
	graph := &fakeGraph{t: t, writes: map[string]int{}, respond: func(r *http.Request, _ url.Values) (int, string) {
		require.True(t, strings.HasSuffix(r.URL.Path, "/creator_info/query/"), r.URL.Path)
		return http.StatusServiceUnavailable, `{}`
	}}
	platform.ReplaceHTTPClientForTest(t, &http.Client{Transport: graph})

	result, err := platform.NewTikTokAdapter("key", "secret", "").Publish(t.Context(), "access", "", &platform.PublishRequest{
		Profile: "short_video", Content: "Launch video",
		PlatformMediaIDs: []string{"https://media.example/video.mp4"},
		Media:            []platform.MediaItem{{ID: "media", MimeType: "video/mp4"}},
		Settings:         map[string]any{"content_posting_method": "DIRECT_POST", "privacy_level": "PUBLIC_TO_EVERYONE"},
	})
	require.Error(t, err)
	require.NotEmpty(t, graph.writes)
	require.Equal(t, platform.PublishSubmissionRejected, result.SubmissionState)
	require.Equal(t, platform.PublishRetrySafe, result.RetrySafety)
}
