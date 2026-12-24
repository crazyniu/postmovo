package medialifecycle

import (
	"testing"
	"time"

	"github.com/openpost/backend/internal/models"
	"github.com/stretchr/testify/require"
)

// A smaller or cropped copy keeps a link to its original. That link kept people from
// deleting the original, with the reason that a scheduled post was using it.
func TestOriginalOfACopyCanBeDeletedByAPersonOnly(t *testing.T) {
	db := newVideoProjectLifecycleTestDB(t)
	now := time.Now().UTC()
	media := []models.MediaAttachment{
		{ID: "original", WorkspaceID: "workspace", FilePath: "original.png", FileHash: "original", AssetKind: "library", RetentionClass: RetentionTemporary, LastUsedAt: now.Add(-2 * TemporaryIdleAge), CreatedAt: now.Add(-2 * TemporaryIdleAge)},
		{ID: "copy", WorkspaceID: "workspace", FilePath: "copy.png", FileHash: "copy", AssetKind: "library", RetentionClass: RetentionLibrary, ParentMediaID: "original"},
	}
	_, err := db.NewInsert().Model(&media).Exec(t.Context())
	require.NoError(t, err)
	service := NewService(db, nil)
	trashed := func(id string) bool {
		var item models.MediaAttachment
		require.NoError(t, db.NewSelect().Model(&item).Where("id = ?", id).Scan(t.Context()))
		return !item.TrashedAt.IsZero()
	}

	require.NoError(t, service.Sweep(t.Context(), "workspace", now))
	require.False(t, trashed("original"), "the clean-up must leave the original of a copy alone")

	deleted, err := service.TrashManual(t.Context(), "original", "workspace")
	require.NoError(t, err)
	require.True(t, deleted, "a person may delete the original")
	require.True(t, trashed("original"))
	require.False(t, trashed("copy"))

	require.NoError(t, service.Sweep(t.Context(), "workspace", now.Add(365*24*time.Hour)))
	require.False(t, rowExists(t, db, (*models.MediaAttachment)(nil), "id = ?", "original"), "a deleted original leaves the Trash although a copy is still there")
	require.True(t, rowExists(t, db, (*models.MediaAttachment)(nil), "id = ?", "copy"))
}
