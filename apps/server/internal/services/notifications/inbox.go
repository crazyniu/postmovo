package notifications

import (
	"context"

	"github.com/openpost/backend/internal/models"
	"github.com/uptrace/bun"
)

// MarkEngagementRead reads the notifications of comments that were opened.
// CURRENT_TIMESTAMP is the transaction start. Keep notifications that arrived
// while the Community action waited for a lock, even on the same comment.
func MarkEngagementRead(ctx context.Context, tx bun.Tx, userID, workspaceID string, ids []string) error {
	if len(ids) == 0 {
		return nil
	}
	_, err := tx.NewUpdate().Model((*models.UserNotification)(nil)).
		Set("read_at = CURRENT_TIMESTAMP").
		Where("user_id = ? AND workspace_id = ? AND type = ?", userID, workspaceID, TypeNewEngagement).
		Where("read_at IS NULL AND created_at <= CURRENT_TIMESTAMP").
		Where("payload_json->>'engagement_id' IN (?)", bun.List(ids)).Exec(ctx)
	return err
}
