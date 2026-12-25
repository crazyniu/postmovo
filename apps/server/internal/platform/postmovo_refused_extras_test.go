package platform

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// The video is on YouTube before its cover, playlist entry and captions are
// sent. What YouTube refuses for good must not fail the post, or people
// publish the video again.
func TestAYouTubeVideoStandsWithoutTheExtrasYouTubeRefuses(t *testing.T) {
	originalClient := httpClient
	t.Cleanup(func() { httpClient = originalClient })
	captionAnswer, uploads := http.StatusServiceUnavailable, 0
	httpClient = &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		switch req.Method + " " + req.URL.Path {
		case "POST /upload/youtube/v3/videos":
			uploads++
			resp := jsonResponse(req, `{}`)
			resp.Header.Set("Location", "https://www.googleapis.com/upload/youtube/v3/videos/session")
			return resp, nil
		case "PUT /upload/youtube/v3/videos/session":
			return jsonResponseWithStatus(req, http.StatusCreated, `{"id":"video-1"}`), nil
		case "POST /upload/youtube/v3/thumbnails/set":
			return jsonResponseWithStatus(req, http.StatusForbidden, `{"error":{"errors":[{"domain":"youtube.thumbnail","reason":"forbidden"}]}}`), nil
		case "POST /youtube/v3/playlistItems":
			return jsonResponseWithStatus(req, http.StatusNotFound, `{"error":{"code":404,"errors":[{"reason":"playlistNotFound"}]}}`), nil
		case "GET /youtube/v3/captions":
			return jsonResponse(req, `{"items":[]}`), nil
		case "POST /upload/youtube/v3/captions":
			return jsonResponseWithStatus(req, captionAnswer, `{"error":{"errors":[{"reason":"invalidMetadata"}]}}`), nil
		case "GET /youtube/v3/videos":
			return jsonResponse(req, `{"items":[{"id":"video-1","processingDetails":{"processingStatus":"succeeded"},"status":{"uploadStatus":"processed"}}]}`), nil
		}
		return nil, io.ErrUnexpectedEOF
	})}
	state := ResumableMediaUploadState{Status: MediaUploadPending, RetryClassification: MediaRetrySafeResume}
	upload := func() (string, error) {
		return NewYouTubeAdapter("client", "secret", "https://app.example/callback").UploadMediaResumable(t.Context(), "token", "channel-1", UploadMediaRequest{
			MimeType: "video/mp4", Size: 5, Title: "Launch",
			ThumbnailMimeType: "image/jpeg", ThumbnailSize: 5, ThumbnailReader: strings.NewReader("cover"),
			CaptionMimeType: "text/vtt", CaptionFilename: "en.vtt", CaptionSize: 6, CaptionReader: strings.NewReader("WEBVTT"),
			Settings: map[string]any{"privacy": "private", "category_id": "22", "playlist_id": "gone", "caption_language": "en"},
			OpenReaderAt: func(offset int64) (io.ReadCloser, error) {
				return io.NopCloser(bytes.NewReader([]byte("video")[offset:])), nil
			},
		}, state, func(next ResumableMediaUploadState) error { state = next; return nil })
	}

	_, err := upload()
	require.Error(t, err, "a busy YouTube gets the captions on the next attempt")
	require.Equal(t, "video-1", state.ProviderMediaID)

	captionAnswer = http.StatusBadRequest
	videoID, err := upload()
	require.NoError(t, err)
	require.Equal(t, "video-1", videoID)
	require.Equal(t, 1, uploads)
	require.Equal(t, []string{youtubeThumbnailNeedsVerification, "youtube:playlist_refused", "youtube:caption_refused"}, state.Refused)
}

func TestAPeerTubeVideoStandsWithoutCaptionsItRefuses(t *testing.T) {
	originalClient := httpClient
	t.Cleanup(func() { httpClient = originalClient })
	httpClient = &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		return jsonResponseWithStatus(req, http.StatusBadRequest, `{"code":"invalid_caption"}`), nil
	})}
	var state ResumableMediaUploadState
	videoID, err := NewPeerTubeAdapter("https://tube.example").UploadMediaResumable(t.Context(), "token", "demos", UploadMediaRequest{
		MimeType: "video/mp4", Size: 5, CaptionFilename: "en.vtt", CaptionReader: strings.NewReader("no captions"),
		OpenReaderAt: func(int64) (io.ReadCloser, error) { return nil, io.ErrUnexpectedEOF },
	}, ResumableMediaUploadState{ProviderMediaID: "video-1"}, func(next ResumableMediaUploadState) error { state = next; return nil })
	require.NoError(t, err)
	require.Equal(t, "video-1", videoID)
	require.Equal(t, []string{"peertube:caption_refused"}, state.Refused)
}

func TestAnExtraIsSentAgainWhenTheAnswerIsNotFinal(t *testing.T) {
	t.Parallel()
	for _, status := range []int{http.StatusTooManyRequests, http.StatusBadGateway} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			t.Parallel()
			var refused []string
			require.Error(t, settleExtra(&HTTPError{StatusCode: status}, "youtube:caption_refused", false, &refused))
			require.Empty(t, refused)
			require.NoError(t, settleExtra(&HTTPError{StatusCode: status}, "youtube:caption_refused", true, &refused))
			require.Equal(t, []string{"youtube:caption_refused"}, refused, "the video stands when no other try follows")
		})
	}
	for _, lastTry := range []bool{false, true} {
		var refused []string
		require.ErrorIs(t, settleExtra(io.ErrUnexpectedEOF, "youtube:caption_refused", lastTry, &refused), io.ErrUnexpectedEOF)
		require.Error(t, settleExtra(&HTTPError{StatusCode: http.StatusUnauthorized}, "youtube:caption_refused", lastTry, &refused))
		require.NoError(t, settleExtra(nil, "youtube:caption_refused", lastTry, &refused))
		require.Empty(t, refused)
	}
}

// Google answers 403 both when requests come too fast and when the quota of
// the day is used up. Only the first passes before the last try.
func TestYouTubeTellsAShortLimitFromTheQuotaOfTheDay(t *testing.T) {
	originalClient := httpClient
	t.Cleanup(func() { httpClient = originalClient })
	for _, tc := range []struct {
		status       int
		domain       string
		reason       string
		tooFast      bool
		verification bool
	}{
		{status: http.StatusForbidden, domain: "usageLimits", reason: "rateLimitExceeded", tooFast: true},
		{status: http.StatusForbidden, domain: "usageLimits", reason: "userRateLimitExceeded", tooFast: true},
		{status: http.StatusTooManyRequests, domain: "youtube.thumbnail", reason: "uploadRateLimitExceeded", tooFast: true},
		{status: http.StatusForbidden, domain: "youtube.quota", reason: "quotaExceeded"},
		{status: http.StatusForbidden, domain: "youtube.thumbnail", reason: "forbidden", verification: true},
	} {
		t.Run(tc.reason, func(t *testing.T) {
			httpClient = &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				return jsonResponseWithStatus(req, tc.status, fmt.Sprintf(`{"error":{"code":%d,"errors":[{"domain":%q,"reason":%q}]}}`, tc.status, tc.domain, tc.reason)), nil
			})}
			youtube := NewYouTubeAdapter("client", "secret", "https://app.example/callback")
			_, lookup := youtube.youtubePlaylistItemExists(t.Context(), "token", "list-1", "video-1")
			for name, err := range map[string]error{
				"thumbnail": youtube.setYouTubeThumbnail(t.Context(), "token", "video-1", UploadMediaRequest{ThumbnailReader: strings.NewReader("cover")}),
				"playlist":  youtube.insertYouTubePlaylistItem(t.Context(), "token", "list-1", "video-1"),
				"lookup":    lookup,
			} {
				var answer *HTTPError
				require.ErrorAs(t, err, &answer, name)
				require.Equal(t, tc.tooFast, answer.StatusCode == http.StatusTooManyRequests, name)
				require.Equal(t, tc.verification && name == "thumbnail", answer.Code == youtubeThumbnailNeedsVerification, name)
			}
		})
	}
}
