package analytics

// PostMovo fork: programs outside PostMovo get no YouTube numbers (see
// internal/youtubepolicy). What they ask for covers the other channels.

import (
	"context"
	"fmt"
	"slices"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/youtubepolicy"
)

// noAccount matches no channel. An empty filter would mean every channel.
const noAccount = "none"

// leaveOutYouTube narrows the channel filter to what the caller may read. The
// daily trends are summed in SQL, so the filter has to name the channels.
func (s *Service) leaveOutYouTube(ctx context.Context, workspaceID string, options OverviewOptions) (OverviewOptions, error) {
	if !youtubepolicy.Outside(ctx) {
		return options, nil
	}
	var accounts []models.SocialAccount
	if err := s.db.NewSelect().Model(&accounts).Column("id", "platform").
		Where("workspace_id = ?", workspaceID).Scan(ctx); err != nil {
		return options, fmt.Errorf("list the channels a program may read: %w", err)
	}
	total := len(accounts)
	accounts = readableAccounts(ctx, accounts)
	if len(accounts) == total {
		return options, nil
	}
	readable := make([]string, 0, len(accounts))
	for _, account := range accounts {
		if len(options.AccountIDs) == 0 || slices.Contains(options.AccountIDs, account.ID) {
			readable = append(readable, account.ID)
		}
	}
	if len(readable) == 0 {
		readable = []string{noAccount}
	}
	options.AccountID, options.AccountIDs = "", readable
	return normalizeOverviewOptions(options), nil
}

func readableAccounts(ctx context.Context, accounts []models.SocialAccount) []models.SocialAccount {
	return slices.DeleteFunc(accounts, func(account models.SocialAccount) bool {
		return youtubepolicy.Hides(ctx, account.Platform)
	})
}

func readableRenditions(ctx context.Context, renditions []models.Rendition) []models.Rendition {
	return slices.DeleteFunc(renditions, func(rendition models.Rendition) bool {
		return youtubepolicy.Hides(ctx, rendition.Platform)
	})
}
