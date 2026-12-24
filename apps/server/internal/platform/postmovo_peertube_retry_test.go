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

//nolint:paralleltest // Swaps the package HTTP client.
func TestPeerTubeUploadRecovers(t *testing.T) {
	channelStatus, initStatus, chunkStatus := http.StatusOK, http.StatusCreated, http.StatusOK
	sessions, thumbnails, thumbnailStatus := 0, 0, http.StatusNoContent
	base := networkServer(t, map[string]http.HandlerFunc{
		"GET /api/v1/video-channels/demos": func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(channelStatus)
			_, _ = w.Write([]byte(`{"id":7,"name":"demos","displayName":"Demos"}`))
		},
		"POST /api/v1/videos/upload-resumable": func(w http.ResponseWriter, _ *http.Request) {
			sessions++
			w.Header().Set("Location", fmt.Sprintf("/upload/%d", sessions))
			w.WriteHeader(initStatus)
		},
		"PUT /upload/{id}": func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(chunkStatus)
			_, _ = w.Write([]byte(`{"video":{"id":3,"uuid":"video-1"}}`))
		},
		"PUT /api/v1/videos/video-1": func(w http.ResponseWriter, _ *http.Request) {
			thumbnails++
			w.WriteHeader(thumbnailStatus)
		},
	})
	adapter := NewPeerTubeAdapter(base)
	size := int64(1024)
	var state ResumableMediaUploadState
	upload := func(title string) (string, error) {
		return adapter.UploadMediaResumable(t.Context(), "token", "demos", UploadMediaRequest{
			MimeType: "video/mp4", Size: size, Title: "Post title", Settings: map[string]any{"title": title, "privacy": "public"},
			OpenReaderAt: func(offset int64) (io.ReadCloser, error) {
				return io.NopCloser(io.LimitReader(strings.NewReader(strings.Repeat("v", int(size))[offset:]), size)), nil
			},
			ThumbnailReader: bytes.NewReader([]byte("jpeg")),
		}, state, func(next ResumableMediaUploadState) error {
			state = next
			return nil
		})
	}
	class := func(err error) MediaRetryClassification {
		require.Error(t, err)
		classification, ok := MediaRetryClassificationForError(err)
		require.True(t, ok, err)
		return classification
	}

	channelStatus = http.StatusBadGateway
	_, err := upload("Launch")
	require.Equal(t, MediaRetryNone, class(err), "the server was busy; the file is fine")
	channelStatus = http.StatusOK
	_, err = upload("ab")
	require.Equal(t, MediaRetryNone, class(err), "a new title repairs this, not a new file")

	for status, want := range map[int]MediaRetryClassification{
		http.StatusUnauthorized: MediaRetrySafeResume, http.StatusBadRequest: MediaRetrySafeResume, http.StatusBadGateway: MediaRetrySafeResume,
		http.StatusRequestEntityTooLarge: MediaRetryTerminal, http.StatusUnsupportedMediaType: MediaRetryTerminal,
	} {
		initStatus = status
		_, err = upload("Launch")
		require.Equal(t, want, class(err), status)
	}
	initStatus = http.StatusCreated

	// A session the server has dropped starts over on the next attempt.
	sessions, chunkStatus = 0, http.StatusNotFound
	_, err = upload("Launch")
	require.Equal(t, MediaRetrySafeResume, class(err))
	require.Empty(t, state.OpaqueState)
	chunkStatus, thumbnailStatus = http.StatusOK, http.StatusServiceUnavailable
	_, err = upload("Launch")
	require.Equal(t, MediaRetrySafeResume, class(err))
	require.Equal(t, 2, sessions)
	require.Equal(t, "video-1", state.ProviderMediaID)

	// The video is there, so only its cover is sent again.
	thumbnailStatus = http.StatusNoContent
	uuid, err := upload("Launch")
	require.NoError(t, err)
	require.Equal(t, "video-1", uuid)
	require.Equal(t, 2, sessions)
	require.Equal(t, 2, thumbnails)

	// The last part may have arrived in the interrupted run; a new session
	// could publish the video twice.
	state = ResumableMediaUploadState{OpaqueState: `{"upload_url":"` + base + `/upload/9"}`, Status: MediaUploadUploading}
	chunkStatus = http.StatusNotFound
	_, err = upload("Launch")
	require.Equal(t, MediaRetrySafeResume, class(err))
	require.NotEmpty(t, state.OpaqueState)
}
