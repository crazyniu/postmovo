package handlers

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/publicationauth"
)

// A planned post whose channel nothing pays for any more waits like one of a
// paused queue (publisher.waitsForPlan).

// requirePaidChannel refuses to resume a queue nothing pays for: its posts
// would only wait again.
func (h *PublicationHandler) requirePaidChannel(ctx context.Context, account models.SocialAccount) error {
	if err := h.requirePublishingPlan(ctx, h.db, account.WorkspaceID); err != nil {
		return err
	}
	plans := planCounts(h.entitlement)
	if plans == nil {
		return nil
	}
	paid, err := plans.ChannelPaid(ctx, account.ID)
	if err != nil {
		return huma.Error500InternalServerError("failed to check the plan")
	}
	if !paid {
		return huma.NewError(http.StatusPaymentRequired, "Your plan locks this channel. Choose a larger one to use it again.")
	}
	return nil
}

// ResumeForPlan lets the posts of a channel go on once a plan covers it again.
// It works in the name of an admin of the workspace, but not as that person: a
// video that waits for somebody's approval still does.
func (h *PublicationHandler) ResumeForPlan(ctx context.Context, accountID string) error {
	var adminID string
	err := h.db.NewSelect().TableExpr("workspace_members AS member").
		Join("JOIN social_accounts AS account ON account.workspace_id = member.workspace_id").
		ColumnExpr("member.user_id").
		Where("account.id = ? AND member.role = ? AND member.status = ?", accountID, models.WorkspaceRoleAdmin, models.WorkspaceMemberStatusActive).
		OrderExpr("member.created_at ASC, member.user_id ASC").Limit(1).Scan(ctx, &adminID)
	if errors.Is(err, sql.ErrNoRows) {
		slog.WarnContext(ctx, "nobody manages the workspace of a queue that waits for a plan", "channel", accountID)
		return nil
	}
	if err != nil {
		return err
	}
	_, err = h.resumeQueue(publicationauth.WithActor(ctx, publicationauth.Actor{Origin: publicationauth.OriginWorker, UserID: adminID}), adminID, accountID)
	return err
}
