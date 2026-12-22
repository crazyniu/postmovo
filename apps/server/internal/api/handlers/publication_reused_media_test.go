package handlers

import (
	"net/http"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humaecho"
	"github.com/labstack/echo/v4"
	"github.com/openpost/backend/internal/models"
	"github.com/stretchr/testify/require"
)

// A published post moves its temporary picture to Trash. A new post that uses
// the same picture has to take it out again, because networks fetch it by URL
// and Trash answers 410.
func TestPublicationTakesReusedMediaOutOfTrash(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	srv := newMCPTestServer(t)
	trashed := time.Now().Add(-time.Hour).UTC()
	media := []models.MediaAttachment{
		{ID: "reused", WorkspaceID: "ws-1", FileHash: "reused", FilePath: "reused.jpg", MimeType: "image/jpeg", RetentionClass: "temporary", TrashedAt: trashed, PurgeAfter: trashed.Add(24 * time.Hour), TrashReason: "published"},
		{ID: "unused", WorkspaceID: "ws-1", FileHash: "unused", FilePath: "unused.jpg", MimeType: "image/jpeg", RetentionClass: "temporary", TrashedAt: trashed, PurgeAfter: trashed.Add(24 * time.Hour), TrashReason: "published"},
	}
	_, err := srv.db.NewInsert().Model(&media).Exec(ctx)
	require.NoError(t, err)

	server := echo.New()
	api := humaecho.NewV4WithGroup(server, server.Group("/api/v1"), huma.DefaultConfig("Test", "1.0.0"))
	NewPublicationHandler(srv.db, testAuthenticator{}, nil).RegisterRoutes(api)
	created := publicationApplicationRequest(ctx, t, server, http.MethodPost, "/api/v1/publications", map[string]any{
		"workspace_id": "ws-1", "content_profile": models.ContentProfileImagePost,
		"source_text": "", "title": "Draft", "renditions": []map[string]any{},
		"segments": []map[string]any{{"media": []map[string]any{{"media_id": "reused"}}}},
	})
	require.Equal(t, http.StatusOK, created.Code, created.Body.String())

	var stored []models.MediaAttachment
	require.NoError(t, srv.db.NewSelect().Model(&stored).Order("id ASC").Scan(ctx))
	require.Len(t, stored, 2)
	require.Zero(t, stored[0].TrashedAt)
	require.Zero(t, stored[0].PurgeAfter)
	require.Empty(t, stored[0].TrashReason)
	require.False(t, stored[1].TrashedAt.IsZero(), "media no post uses stays in Trash")
}
