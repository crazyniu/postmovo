package accountpreflight

import (
	"context"
	"strconv"
	"time"

	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/workspacewebhooks"
)

// enqueueChannelDisconnected reports a claimed credential failure to the
// workspace's webhooks, in the claiming transaction.
func enqueueChannelDisconnected(ctx context.Context, db bun.IDB, accountID string, now time.Time) error {
	var account models.SocialAccount
	if err := db.NewSelect().Model(&account).Where("id = ?", accountID).Scan(ctx); err != nil {
		return err
	}
	return workspacewebhooks.EnqueueChannelDisconnected(ctx, db, account, account.PreflightFailure, strconv.FormatInt(account.CredentialFailureGeneration, 10), now)
}
