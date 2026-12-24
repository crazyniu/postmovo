package publisher

import (
	"context"
	"log"

	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/publicationauth"
	"github.com/openpost/backend/internal/youtubepolicy"
)

// waitsForApproval holds a YouTube video that a program planned until a person
// approved this version of it (package youtubepolicy). It stays scheduled and
// goes out when they approve it. An upload that has begun is finished.
func (s *Service) waitsForApproval(ctx context.Context, publication *models.Publication, rendition *models.Rendition, receipt *models.PublicationAuthorization) (bool, error) {
	if !youtubepolicy.IsYouTube(rendition.Platform) || rendition.Status == models.RenditionStatusPublishing || receipt == nil {
		return false, nil
	}
	approved, err := publicationauth.UploadApproved(ctx, s.db, *receipt)
	if err != nil || approved {
		return false, err
	}
	log.Printf("[Publisher] Holding rendition %s: the YouTube video waits for a person's approval", rendition.ID)
	if s.notifications == nil {
		return true, nil
	}
	return true, s.fencedTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		return s.notifications.AskToApproveVideo(ctx, tx, publication, *receipt, true)
	})
}
