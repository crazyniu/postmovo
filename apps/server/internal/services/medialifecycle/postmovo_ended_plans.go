package medialifecycle

import (
	"context"
	"time"

	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/models"
)

// PostMovo: the media of an organization that lost its plan is deleted after a
// while. postmovoplanwatch decides when.

// DeleteFilesBefore deletes a batch of the files a workspace got before the given
// time and reports whether there are more. Media that a draft, a planned post or a
// design still uses keeps its row, which then says that the file is gone. allowed
// runs first in the transaction that deletes; its error stops the batch.
func (s *Service) DeleteFilesBefore(ctx context.Context, workspaceID string, before time.Time, allowed func(context.Context, bun.Tx) error) (more bool, err error) {
	if err := s.indexEditorRevisions(ctx, workspaceID); err != nil {
		return false, err
	}
	err = s.runSerializable(ctx, func(ctx context.Context, tx bun.Tx) error {
		if err := allowed(ctx, tx); err != nil {
			return err
		}
		if err := requireEditorRevisionIndex(ctx, tx, workspaceID); err != nil {
			return err
		}
		var media []models.MediaAttachment
		if err := tx.NewSelect().Model(&media).
			Where("workspace_id = ? AND created_at < ? AND analysis_status <> ?", workspaceID, before.UTC(), models.MediaFileDeleted).
			Order("id ASC").Limit(lifecycleBatchSize).For("UPDATE").Scan(ctx); err != nil {
			return err
		}
		more = len(media) == lifecycleBatchSize
		if len(media) == 0 {
			return nil
		}
		return deleteFiles(ctx, tx, workspaceID, media)
	})
	return more, err
}

func deleteFiles(ctx context.Context, tx bun.Tx, workspaceID string, media []models.MediaAttachment) error {
	ids := make([]string, len(media))
	for index := range media {
		ids[index] = media[index].ID
	}
	snapshot, err := loadProtectionSnapshot(ctx, tx, workspaceID, ids)
	if err != nil {
		return err
	}
	var unused []models.MediaAttachment
	var used []string
	for _, item := range media {
		if snapshot.isReferenced(item.ID) {
			used = append(used, item.ID)
		} else {
			unused = append(unused, item)
		}
	}
	if err := deleteStoredFiles(ctx, tx, media); err != nil {
		return err
	}
	if len(unused) > 0 {
		if err := purgeMediaBatch(ctx, tx, snapshot, unused); err != nil {
			return err
		}
	}
	if len(used) == 0 {
		return nil
	}
	_, err = tx.NewUpdate().Model((*models.MediaAttachment)(nil)).
		Set("analysis_status = ?, analysis_error = ?", models.MediaFileDeleted, models.MediaFileDeletedMessage).
		Set("processing_status = 'failed', size = 0, file_path = '', thumbnails = NULL, thumbnail_object_key = ''").
		Set("multipart_upload_id = '', public_url_ready = FALSE").
		// The same file can be uploaded again.
		Set("file_hash = 'deleted:' || id").
		Where("id IN (?)", bun.List(used)).
		Exec(ctx)
	return err
}
