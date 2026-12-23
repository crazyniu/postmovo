package workspaceteam

import (
	"context"

	"github.com/openpost/backend/internal/models"
	"github.com/uptrace/bun"
)

// leaveOrganization ends a plain membership that an invitation created, once the
// person is in none of the organization's workspaces. Otherwise they would still
// count as a user and keep the plan's API limits. Owners and admins stay.
func leaveOrganization(ctx context.Context, tx bun.Tx, workspaceID, userID string) error {
	_, err := tx.NewDelete().Model((*models.OrganizationMember)(nil)).
		Where("user_id = ? AND role = ?", userID, models.OrganizationRoleMember).
		Where("organization_id = (SELECT organization_id FROM workspaces WHERE id = ?)", workspaceID).
		Where(`NOT EXISTS (SELECT 1 FROM workspace_members AS other JOIN workspaces AS space ON space.id = other.workspace_id
			WHERE other.user_id = ? AND space.organization_id = (SELECT organization_id FROM workspaces WHERE id = ?))`, userID, workspaceID).
		Exec(ctx)
	return err
}
