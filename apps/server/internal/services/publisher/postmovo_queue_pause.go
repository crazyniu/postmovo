package publisher

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"time"

	"github.com/openpost/backend/internal/models"
)

// shareNowWindow tells a "Share now" apart from a scheduled run: its receipt
// asks to publish right when it was confirmed.
const shareNowWindow = 2 * time.Minute

func sharedNow(receipt *models.PublicationAuthorization) bool {
	return receipt != nil && receipt.ScheduledAt.Sub(receipt.ConfirmedAt) < shareNowWindow
}

// heldByPausedQueue reports whether a destination waits because its
// channel's queue is paused (PostMovo, as Buffer's "Pause queue"). It stays
// scheduled; resuming the queue gives it a new time. A post shared now after
// the pause still goes out.
func (s *Service) heldByPausedQueue(ctx context.Context, rendition *models.Rendition, receipt *models.PublicationAuthorization) (bool, error) {
	var pause models.ChannelQueuePause
	err := s.db.NewSelect().Model(&pause).Where("social_account_id = ?", rendition.SocialAccountID).Scan(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if sharedNow(receipt) && receipt.ConfirmedAt.After(pause.PausedAt) {
		return false, nil
	}
	log.Printf("[Publisher] Holding rendition %s: its channel's queue is paused", rendition.ID)
	return true, nil
}
