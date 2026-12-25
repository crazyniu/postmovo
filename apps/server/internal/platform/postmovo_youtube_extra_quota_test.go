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

// A quota response is a temporary refusal, not a permanently unsupported
// extra. The accepted video ID must survive and only the extra is retried.
func TestYouTubeExtrasRetryAQuotaResponseWithoutReuploadingVideo(t *testing.T) {
	for _, tc := range []struct{ name, endpoint, reason string }{
		{"thumbnail quota", "/upload/youtube/v3/thumbnails/set", "quotaExceeded"},
		{"playlist rate limit", "/youtube/v3/playlistItems", "rateLimitExceeded"},
		{"caption user rate limit", "/upload/youtube/v3/captions", "userRateLimitExceeded"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			original := httpClient
			t.Cleanup(func() { httpClient = original })
			uploads, extras := 0, 0
			httpClient = &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				if req.Method == http.MethodPost && req.URL.Path == tc.endpoint {
					extras++
					if extras == 1 {
						return jsonResponseWithStatus(req, http.StatusForbidden, fmt.Sprintf(`{"error":{"code":403,"errors":[{"domain":"usageLimits","reason":%q}]}}`, tc.reason)), nil
					}
					return jsonResponse(req, `{"id":"extra-1"}`), nil
				}
				switch req.Method + " " + req.URL.Path {
				case "POST /upload/youtube/v3/videos":
					uploads++
					resp := jsonResponse(req, `{}`)
					resp.Header.Set("Location", "https://www.googleapis.com/upload/youtube/v3/videos/session")
					return resp, nil
				case "PUT /upload/youtube/v3/videos/session":
					return jsonResponseWithStatus(req, http.StatusCreated, `{"id":"video-1"}`), nil
				case "GET /youtube/v3/playlistItems", "GET /youtube/v3/captions":
					return jsonResponse(req, `{"items":[]}`), nil
				case "GET /youtube/v3/videos":
					return jsonResponse(req, `{"items":[{"id":"video-1","processingDetails":{"processingStatus":"succeeded"},"status":{"uploadStatus":"processed"}}]}`), nil
				}
				return nil, io.ErrUnexpectedEOF
			})}
			state := ResumableMediaUploadState{Status: MediaUploadPending, RetryClassification: MediaRetrySafeResume}
			upload := func() (string, error) {
				req := UploadMediaRequest{MimeType: "video/mp4", Size: 5, Title: "Launch", Settings: map[string]any{"privacy": "private", "category_id": "22"}, OpenReaderAt: func(offset int64) (io.ReadCloser, error) {
					return io.NopCloser(bytes.NewReader([]byte("video")[offset:])), nil
				}}
				switch tc.name {
				case "thumbnail quota":
					req.ThumbnailMimeType, req.ThumbnailSize, req.ThumbnailReader = "image/jpeg", 5, strings.NewReader("cover")
				case "playlist rate limit":
					req.Settings["playlist_id"] = "playlist-1"
				case "caption user rate limit":
					req.CaptionMimeType, req.CaptionFilename, req.CaptionSize, req.CaptionReader = "text/vtt", "en.vtt", 6, strings.NewReader("WEBVTT")
					req.Settings["caption_language"] = "en"
				}
				return NewYouTubeAdapter("client", "secret", "https://app.example/callback").UploadMediaResumable(t.Context(), "token", "channel-1", req, state, func(next ResumableMediaUploadState) error { state = next; return nil })
			}
			_, err := upload()
			require.Error(t, err, "a quota response must not complete an extra permanently")
			var answer *HTTPError
			require.ErrorAs(t, err, &answer)
			require.Equal(t, http.StatusTooManyRequests, answer.StatusCode, "the existing job classifier must treat this as retryable")
			require.Equal(t, http.StatusForbidden, answer.providerHTTPStatus(), "keep the original provider status")
			require.Equal(t, "video-1", state.ProviderMediaID)
			require.Empty(t, state.Refused)
			id, err := upload()
			require.NoError(t, err)
			require.Equal(t, "video-1", id)
			require.Equal(t, 1, uploads, "never upload the accepted video again")
			require.Equal(t, 2, extras)
			require.Empty(t, state.Refused)
		})
	}
}

// A failed reconciliation read must not also turn an unknown extra into a
// permanent refusal. The next successful read can prove it already exists.
func TestYouTubeExtraQuotaWhileReconcilingDoesNotRepeatAcceptedWrite(t *testing.T) {
	original := httpClient
	t.Cleanup(func() { httpClient = original })
	uploads, writes, lookups := 0, 0, 0
	httpClient = &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		switch req.Method + " " + req.URL.Path {
		case "POST /upload/youtube/v3/videos":
			uploads++
			resp := jsonResponse(req, `{}`)
			resp.Header.Set("Location", "https://www.googleapis.com/upload/youtube/v3/videos/session")
			return resp, nil
		case "PUT /upload/youtube/v3/videos/session":
			return jsonResponseWithStatus(req, http.StatusCreated, `{"id":"video-1"}`), nil
		case "POST /youtube/v3/playlistItems":
			writes++
			return jsonResponseWithStatus(req, http.StatusServiceUnavailable, `{}`), nil
		case "GET /youtube/v3/playlistItems":
			lookups++
			if lookups == 1 {
				return jsonResponseWithStatus(req, http.StatusForbidden, `{"error":{"code":403,"errors":[{"domain":"usageLimits","reason":"rateLimitExceeded"}]}}`), nil
			}
			return jsonResponse(req, `{"items":[{"id":"playlist-item-1"}]}`), nil
		case "GET /youtube/v3/videos":
			return jsonResponse(req, `{"items":[{"id":"video-1","processingDetails":{"processingStatus":"succeeded"},"status":{"uploadStatus":"processed"}}]}`), nil
		}
		return nil, io.ErrUnexpectedEOF
	})}
	state := ResumableMediaUploadState{Status: MediaUploadPending, RetryClassification: MediaRetrySafeResume}
	upload := func() (string, error) {
		return NewYouTubeAdapter("client", "secret", "https://app.example/callback").UploadMediaResumable(t.Context(), "token", "channel-1", UploadMediaRequest{
			MimeType: "video/mp4", Size: 5, Title: "Launch",
			Settings: map[string]any{"privacy": "private", "category_id": "22", "playlist_id": "playlist-1"},
			OpenReaderAt: func(offset int64) (io.ReadCloser, error) {
				return io.NopCloser(bytes.NewReader([]byte("video")[offset:])), nil
			},
		}, state, func(next ResumableMediaUploadState) error { state = next; return nil })
	}
	_, err := upload()
	require.Error(t, err)
	require.Equal(t, "video-1", state.ProviderMediaID)
	_, err = upload()
	require.Error(t, err, "the reconciliation lookup itself is temporarily limited")
	var answer *HTTPError
	require.ErrorAs(t, err, &answer)
	require.Equal(t, http.StatusTooManyRequests, answer.StatusCode)
	require.Equal(t, http.StatusForbidden, answer.providerHTTPStatus())
	require.Empty(t, state.Refused)
	id, err := upload()
	require.NoError(t, err)
	require.Equal(t, "video-1", id)
	require.Equal(t, 1, uploads)
	require.Equal(t, 1, writes, "the acknowledged playlist entry is never created twice")
	require.Equal(t, 2, lookups)
	require.Empty(t, state.Refused)
}
