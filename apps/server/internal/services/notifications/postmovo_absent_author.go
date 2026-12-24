package notifications

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/models"
)

// toWhoHears addresses a notice to whoever hears it, and reports whether they
// may read about it (PostMovo).
func toWhoHears(ctx context.Context, db bun.IDB, input createInput) (createInput, bool, error) {
	reader, err := whoHears(ctx, db, input)
	if err != nil {
		return input, false, err
	}
	input.UserID = reader
	admitted, err := workspaceAdmitsRecipient(ctx, db, input)
	return input, admitted, err
}

// whoHears is the notice's recipient, or the workspace's first administrator
// when that person has no access there any more. Posts of somebody a plan
// paused, or an administrator deactivated, still go out: one that fails or
// waits is for whoever is left. An invitation is for somebody who is not in the
// workspace yet.
func whoHears(ctx context.Context, db bun.IDB, input createInput) (string, error) {
	if strings.TrimSpace(input.WorkspaceID) == "" || input.Type == TypeWorkspaceInvite {
		return input.UserID, nil
	}
	var reader string
	err := db.NewSelect().Model((*models.WorkspaceMember)(nil)).Column("user_id").
		Where("workspace_id = ? AND status = ?", input.WorkspaceID, models.WorkspaceMemberStatusActive).
		Where("user_id = ? OR role = ?", input.UserID, models.WorkspaceRoleAdmin).
		OrderExpr("(user_id = ?) DESC, created_at ASC, user_id ASC", input.UserID).Limit(1).Scan(ctx, &reader)
	if errors.Is(err, sql.ErrNoRows) {
		return input.UserID, nil
	}
	if err != nil {
		return "", fmt.Errorf("find who hears a notice: %w", err)
	}
	return reader, nil
}
