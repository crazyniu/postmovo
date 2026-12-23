package notifications

import (
	"context"

	"github.com/openpost/backend/internal/models"
	"github.com/uptrace/bun"
)

// MarkAccountRestored reads every open "needs attention" notice about a
// channel, for all its recipients, once someone has connected it again.
func MarkAccountRestored(ctx context.Context, db bun.IDB, workspaceID, accountID string) error {
	_, err := db.NewUpdate().Model((*models.UserNotification)(nil)).
		Set("read_at = CURRENT_TIMESTAMP").
		Where("workspace_id = ? AND type = ? AND read_at IS NULL", workspaceID, TypeAccountNeedsAttention).
		Where("payload_json->>'account_id' = ?", accountID).
		Exec(ctx)
	return err
}
