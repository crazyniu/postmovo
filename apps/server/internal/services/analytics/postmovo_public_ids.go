package analytics

// PostMovo fork: a post can go out before its network names it in public. On
// TikTok that is every post not everyone can see, and a public one until its
// check has passed. Reading the numbers asks for the public id first and keeps
// it, so the post gets its link and its numbers once it is public.

import (
	"context"
	"fmt"
	"time"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/platform"
	"github.com/uptrace/bun"
)

// A network can take a while to find a new post. One that was never read is
// looked for again during its first days before it counts as gone.
const (
	settling      = 2 * day
	settlingPause = 3 * time.Hour
)

// nextLook is when to ask again for something the network did not find, and
// zero when it is gone.
func nextLook(subjectType string, state *models.AnalyticsSyncState, now time.Time) time.Time {
	if subjectType != subjectRendition {
		return time.Time{}
	}
	if state != nil && (!state.LastSuccessAt.IsZero() || now.Sub(state.CreatedAt) >= settling) {
		return time.Time{}
	}
	return now.Add(settlingPause)
}

// publicPostID is the id a post's numbers are read with.
func publicPostID(ctx context.Context, adapter platform.AnalyticsAdapter, token string, rendition models.Rendition) (string, error) {
	resolver, ok := adapter.(platform.PublicIDResolver)
	if !ok || rendition.ExternalID == "" {
		return rendition.ExternalID, nil
	}
	return resolver.ResolvePublicID(ctx, token, rendition.ExternalID)
}

func (s *Service) keepPublicID(ctx context.Context, account models.SocialAccount, rendition *models.Rendition, publicID string) error {
	url := platform.DeterministicContentURL(account.Platform, account.AccountID, account.AccountUsername, account.InstanceURL, publicID, rendition.OutputProfile)
	if url == "" {
		url = rendition.ExternalURL
	}
	err := s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		if _, err := tx.NewUpdate().Model((*models.Rendition)(nil)).
			Set("external_id = ?", publicID).Set("external_url = ?", url).
			Where("id = ?", rendition.ID).Exec(ctx); err != nil {
			return err
		}
		for _, copied := range []any{(*models.RenditionSegment)(nil), (*models.ProviderDelivery)(nil)} {
			if _, err := tx.NewUpdate().Model(copied).
				Set("external_id = ?", publicID).Set("external_url = ?", url).
				Where("rendition_id = ? AND external_id = ?", rendition.ID, rendition.ExternalID).Exec(ctx); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("keep the public id of a post: %w", err)
	}
	rendition.ExternalID, rendition.ExternalURL = publicID, url
	return nil
}
