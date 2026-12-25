package publisher

import (
	"context"
	"fmt"
	"slices"

	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/deliveryfailure"
	"github.com/openpost/backend/internal/models"
)

// deletedFileError refuses a post whose file was deleted after a plan ended: it
// is never sent without it.
type deletedFileError struct{}

func (deletedFileError) Error() string { return models.MediaFileDeletedMessage }

func (deletedFileError) DeliveryFailure() deliveryfailure.Failure {
	return deliveryfailure.Failure{
		Kind: deliveryfailure.KindValidation, Code: "media_file_deleted",
		Message: models.MediaFileDeletedMessage, Action: deliveryfailure.ActionEdit,
	}
}

// requireFiles checks that the post's media and the files its settings name, such
// as a cover, are still there.
func (s *Service) requireFiles(ctx context.Context, segment *preparedSegment) error {
	if slices.ContainsFunc(segment.media, func(media models.MediaAttachment) bool { return media.FileDeleted() }) {
		return deletedFileError{}
	}
	var named []string
	for _, key := range []string{"cover_media_id", "thumbnail_media_id", "caption_media_id"} {
		if id := localSettingMediaID(segment.settings, key); id != "" {
			named = append(named, id)
		}
	}
	if len(named) == 0 {
		return nil
	}
	deleted, err := s.db.NewSelect().Model((*models.MediaAttachment)(nil)).
		Where("id IN (?) AND analysis_status = ?", bun.List(named), models.MediaFileDeleted).Exists(ctx)
	if err != nil {
		return fmt.Errorf("checking the files of a post's settings: %w", err)
	}
	if deleted {
		return deletedFileError{}
	}
	return nil
}
