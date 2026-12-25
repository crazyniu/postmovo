package publisher

import (
	"context"
	"time"

	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/models"
)

// waitsForPerson reports whether a due destination is not sent now: its channel
// is paused, a person posts it themselves and is reminded here, nothing pays
// for the channel, a YouTube video waits for their approval, or the channel has
// to be reconnected first (PostMovo).
func (s *Service) waitsForPerson(ctx context.Context, publication *models.Publication, rendition *models.Rendition, receipt *models.PublicationAuthorization) (bool, error) {
	held, err := s.heldByPausedQueue(ctx, rendition, receipt)
	if err != nil || held {
		return held, err
	}
	if rendition.ByPerson() {
		// It stays scheduled until they say it is out.
		return true, s.remindPerson(ctx, publication, rendition, receipt)
	}
	held, err = s.waitsForPlan(ctx, publication.WorkspaceID, rendition, receipt)
	if err != nil || held {
		return held, err
	}
	held, err = s.waitsForApproval(ctx, publication, rendition, receipt)
	if err != nil || held {
		return held, err
	}
	return s.waitsForReconnect(ctx, rendition, receipt)
}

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
