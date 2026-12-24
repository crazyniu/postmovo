package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/openpost/backend/internal/services/entitlements"
	"github.com/stretchr/testify/require"
)

// Repeating an upload's key returns the same upload while its address works,
// and a new one afterwards: the old address answers 403 to everybody.
func TestAnUploadCanBeRepeatedAfterItsAddressExpired(t *testing.T) {
	t.Parallel()
	storage := newFakeDirectUploadStorage()
	srv := newMediaDirectUploadTestServer(t, storage, entitlements.NewSelfHostedService())
	reserve := func() string {
		t.Helper()
		payload, err := json.Marshal(map[string]any{"workspace_id": "ws-1", "filename": "copy.txt", "mime_type": "text/plain", "size": 12})
		require.NoError(t, err)
		request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/v1/media/upload-session", bytes.NewReader(payload))
		request.Header.Set("Content-Type", "application/json")
		request.Header.Set("Authorization", "Bearer web-token")
		request.Header.Set("Idempotency-Key", "same-upload")
		response := httptest.NewRecorder()
		srv.echo.ServeHTTP(response, request)
		require.Equal(t, http.StatusOK, response.Code, response.Body.String())
		var session CreateMediaUploadSessionResponse
		require.NoError(t, json.Unmarshal(response.Body.Bytes(), &session))
		return session.MediaID
	}

	first := reserve()
	require.Equal(t, first, reserve())

	var expiresAt time.Time
	require.NoError(t, srv.db.NewRaw("SELECT expires_at FROM idempotency_records WHERE idempotency_key = ?", "same-upload").Scan(t.Context(), &expiresAt))
	require.WithinDuration(t, time.Now().Add(MediaUploadSessionTTL), expiresAt, 2*time.Minute)
	_, err := srv.db.NewRaw("UPDATE idempotency_records SET expires_at = ? WHERE idempotency_key = ?", time.Now().UTC().Add(-time.Second), "same-upload").Exec(t.Context())
	require.NoError(t, err)

	second := reserve()
	require.NotEqual(t, first, second)
	require.Equal(t, second, reserve())
}
