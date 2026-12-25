package workspaceteam

import (
	"context"
	"database/sql"
	"strings"

	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/publicationauth"
)

// ownsWorkspaceSQL tells whether the row's person owns the organization the
// workspace belongs to.
const ownsWorkspaceSQL = `EXISTS (SELECT 1 FROM organization_members AS owning
	JOIN workspaces AS owned ON owned.organization_id = owning.organization_id
	WHERE owned.id = workspace_member.workspace_id AND owning.user_id = workspace_member.user_id AND owning.role = 'owner')`

// Leave ends the person's own membership. The workspace belongs to its owner
// and needs an administrator, so neither the owner nor the last one can go.
func (s *Service) Leave(ctx context.Context, workspaceID, userID string) error {
	workspaceID, userID = strings.TrimSpace(workspaceID), strings.TrimSpace(userID)
	return s.db.RunInTx(ctx, &sql.TxOptions{}, func(txCtx context.Context, tx bun.Tx) error {
		if err := lockWorkspace(txCtx, tx, workspaceID); err != nil {
			return err
		}
		member, err := s.member(txCtx, tx, workspaceID, userID, true)
		if err != nil {
			return err
		}
		owner, err := tx.NewSelect().Model((*models.WorkspaceMember)(nil)).
			Where("workspace_id = ? AND user_id = ?", workspaceID, userID).Where(ownsWorkspaceSQL).Exists(txCtx)
		if err != nil {
			return err
		}
		if owner {
			return lifecycleError(ErrorConflict, "the owner cannot leave the workspace")
		}
		return s.endMembership(txCtx, tx, member, userID, ActionMemberLeft)
	})
}

// endMembership takes someone out of a workspace that is already locked.
func (s *Service) endMembership(ctx context.Context, tx bun.Tx, member models.WorkspaceMember, actorUserID, action string) error {
	workspaceID, userID := member.WorkspaceID, member.UserID
	if member.Role == models.WorkspaceRoleAdmin && member.Status == models.WorkspaceMemberStatusActive {
		if err := s.requireAnotherActiveAdmin(ctx, tx, workspaceID, userID); err != nil {
			return err
		}
	}
	var user models.User
	if err := tx.NewSelect().Model(&user).Column("id", "email").Where("id = ?", userID).Scan(ctx); err != nil {
		return err
	}
	result, err := tx.NewDelete().Model((*models.WorkspaceMember)(nil)).
		Where("workspace_id = ? AND user_id = ?", workspaceID, userID).Exec(ctx)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return lifecycleError(ErrorNotFound, "workspace member not found")
	}
	// Someone in none of its workspaces is no user of the organization.
	if err := leaveOrganization(ctx, tx, workspaceID, userID); err != nil {
		return err
	}
	if err := publicationauth.ReturnRequests(ctx, tx, workspaceID, userID); err != nil {
		return err
	}
	return insertAudit(ctx, tx, models.WorkspaceAccessAuditEvent{
		WorkspaceID: workspaceID, ActorUserID: actorUserID, SubjectUserID: userID,
		SubjectEmail: user.Email, Action: action,
		PreviousRole: member.Role, Role: member.Role,
		PreviousStatus: member.Status, Status: "removed", CreatedAt: s.now(),
	})
}
