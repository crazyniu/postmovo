package publisher

import (
	"context"
	"time"

	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/models"
)

// remindPerson tells the author that a destination they post themselves is due
// (PostMovo). Nothing goes to the network, and the destination stays scheduled.
func (s *Service) remindPerson(ctx context.Context, publication *models.Publication, rendition *models.Rendition, receipt *models.PublicationAuthorization) error {
	if s.notifications == nil {
		return nil
	}
	at := time.Now().UTC()
	if receipt != nil {
		at = receipt.ScheduledAt
	}
	return s.fencedTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		return s.notifications.RemindToPost(ctx, tx, publication, rendition, at)
	})
}
