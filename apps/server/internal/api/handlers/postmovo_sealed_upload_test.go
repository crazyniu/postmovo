package handlers

import (
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/jobregistry"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/entitlements"
	"github.com/openpost/backend/internal/services/mediauploadverify"
)

func requireNoFileOf(t *testing.T, storage *fakeDirectUploadStorage, mediaID string) {
	t.Helper()
	for key := range storage.objects {
		require.NotContains(t, key, mediaID)
	}
}

func TestAFinishedUploadCanNotBeReplacedThroughItsAddress(t *testing.T) {
	t.Parallel()
	storage := newFakeDirectUploadStorage()
	srv := newMediaDirectUploadTestServer(t, storage, entitlements.NewSelfHostedService())
	mediaID := srv.createUploadSession(t, "copy.txt", "text/plain", 12)
	address := storage.lastInput.Key
	storage.objects[address] = []byte("what is seen")

	complete := func() {
		response := srv.postJSON(t, "/api/v1/media/upload-session/"+mediaID+"/complete", map[string]any{"workspace_id": "ws-1"})
		require.Equal(t, http.StatusOK, response.Code, response.Body.String())
	}
	complete()
	require.NotContains(t, storage.objects, address)

	// Whoever still holds the address sends another file, and finishes again.
	storage.objects[address] = []byte("not approved")
	complete()
	stored := loadUploadRow(t, srv, mediaID)
	key := filepath.Base(stored.FilePath)
	require.NotEqual(t, address, key)
	require.True(t, strings.HasSuffix(key, ".txt"), key)
	require.Equal(t, "what is seen", string(storage.objects[key]))

	// What was sent too late goes once the address is no longer valid.
	var jobs []models.Job
	require.NoError(t, srv.db.NewSelect().Model(&jobs).Where("type = ?", jobregistry.TypeStorageDelete).Scan(t.Context()))
	require.Len(t, jobs, 1)
	require.JSONEq(t, `{"keys":["`+address+`"]}`, jobs[0].Payload)
	require.Greater(t, time.Until(jobs[0].RunAt), maxMediaUploadSessionTTL)
}

func TestTwoRequestsThatFinishAnUploadKeepOneFile(t *testing.T) {
	t.Parallel()
	storage := newFakeDirectUploadStorage()
	srv := newMediaDirectUploadTestServer(t, storage, entitlements.NewSelfHostedService())
	mediaID := srv.createUploadSession(t, "copy.txt", "text/plain", 12)
	address := storage.lastInput.Key
	storage.objects[address] = []byte("what is seen")
	first, second, third := loadUploadRow(t, srv, mediaID), loadUploadRow(t, srv, mediaID), loadUploadRow(t, srv, mediaID)

	require.NoError(t, mediauploadverify.Seal(t.Context(), srv.db, storage, &first))
	// The second one looked before the first was done and finds another file.
	storage.objects[address] = []byte("not approved")
	require.NoError(t, mediauploadverify.Seal(t.Context(), srv.db, storage, &second))
	require.Equal(t, first.FilePath, second.FilePath)
	// The third one finds none any more.
	delete(storage.objects, address)
	require.NoError(t, mediauploadverify.Seal(t.Context(), srv.db, storage, &third))
	require.Equal(t, first.FilePath, third.FilePath)
	require.Equal(t, map[string][]byte{first.FilePath: []byte("what is seen")}, storage.objects)
}

func TestAnUploadThatNeverArrivedStaysOpen(t *testing.T) {
	t.Parallel()
	storage := newFakeDirectUploadStorage()
	srv := newMediaDirectUploadTestServer(t, storage, entitlements.NewSelfHostedService())
	mediaID := srv.createUploadSession(t, "copy.txt", "text/plain", 12)
	path := "/api/v1/media/upload-session/" + mediaID + "/complete"

	response := srv.postJSON(t, path, map[string]any{"workspace_id": "ws-1"})
	require.Equal(t, http.StatusInternalServerError, response.Code)
	storage.objects[storage.lastInput.Key] = []byte("what is seen")
	response = srv.postJSON(t, path, map[string]any{"workspace_id": "ws-1"})
	require.Equal(t, http.StatusOK, response.Code, response.Body.String())
}
