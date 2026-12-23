package workspaceteam

import (
	"testing"

	"github.com/openpost/backend/internal/models"
	"github.com/stretchr/testify/require"
)

func TestRemovedMemberLeavesTheOrganizationWithTheirLastWorkspace(t *testing.T) {
	service, db := newTeamTestService(t, 10)
	ctx, now := t.Context(), service.now()
	_, err := db.NewInsert().Model(&models.Workspace{ID: "workspace-2", OrganizationID: "org-1", Name: "Second", CreatedAt: now}).Exec(ctx)
	require.NoError(t, err)
	_, err = db.NewInsert().Model(&models.WorkspaceMember{
		WorkspaceID: "workspace-2", UserID: "admin-1", Role: models.WorkspaceRoleAdmin, Status: models.WorkspaceMemberStatusActive, CreatedAt: now, UpdatedAt: now,
	}).Exec(ctx)
	require.NoError(t, err)
	for _, user := range []struct{ id, role string }{{"plain", models.OrganizationRoleMember}, {"boss", models.OrganizationRoleAdmin}} {
		seedTeamUser(t, db, user.id, user.id+"@example.com")
		_, err = db.NewInsert().Model(&models.OrganizationMember{OrganizationID: "org-1", UserID: user.id, Role: user.role, CreatedAt: now}).Exec(ctx)
		require.NoError(t, err)
		for _, workspace := range []string{"workspace-1", "workspace-2"} {
			_, err = db.NewInsert().Model(&models.WorkspaceMember{
				WorkspaceID: workspace, UserID: user.id, Role: models.WorkspaceRoleEditor, Status: models.WorkspaceMemberStatusActive, CreatedAt: now, UpdatedAt: now,
			}).Exec(ctx)
			require.NoError(t, err)
		}
	}
	members := func() []string {
		var ids []string
		require.NoError(t, db.NewSelect().Model((*models.OrganizationMember)(nil)).Column("user_id").
			Where("organization_id = 'org-1'").Order("user_id").Scan(ctx, &ids))
		return ids
	}

	require.NoError(t, service.RemoveMember(ctx, "workspace-1", "plain", "admin-1"))
	require.Equal(t, []string{"admin-1", "boss", "plain"}, members(), "still in the second workspace")
	require.NoError(t, service.RemoveMember(ctx, "workspace-2", "plain", "admin-1"))
	require.NoError(t, service.RemoveMember(ctx, "workspace-1", "boss", "admin-1"))
	require.NoError(t, service.RemoveMember(ctx, "workspace-2", "boss", "admin-1"))
	require.Equal(t, []string{"admin-1", "boss"}, members(), "organization admins stay")
}
