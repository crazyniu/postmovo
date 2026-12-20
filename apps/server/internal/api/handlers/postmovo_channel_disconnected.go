package handlers

import (
	"context"
	"strconv"
	"time"

	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/workspacewebhooks"
)

// PostMovo: disconnecting a channel, or revoking its sign-in, reports every
// channel that stops working to the workspace's webhooks, in the same
// transaction.

// channelsLosingGrant lists the active channels a revocation turns off: the
// channel itself, or every channel sharing its sign-in.
func channelsLosingGrant(ctx context.Context, db bun.IDB, account models.SocialAccount) ([]models.SocialAccount, error) {
	var channels []models.SocialAccount
	query := db.NewSelect().Model(&channels).Where("workspace_id = ? AND is_active", account.WorkspaceID)
	if account.OAuthGrantID == "" {
		query = query.Where("id = ?", account.ID)
	} else {
		query = query.Where("oauth_grant_id = ?", account.OAuthGrantID)
	}
	return channels, query.Order("created_at ASC", "id ASC").Scan(ctx)
}

func enqueueDisconnectedChannels(ctx context.Context, db bun.IDB, channels []models.SocialAccount, now time.Time) error {
	key := "disconnected-" + strconv.FormatInt(now.UnixNano(), 10)
	for _, channel := range channels {
		if err := workspacewebhooks.EnqueueChannelDisconnected(ctx, db, channel, workspacewebhooks.DisconnectedInPostMovo, key, now); err != nil {
			return err
		}
	}
	return nil
}
