package disabledaccounts_test

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/disabledaccounts"
	"github.com/openpost/backend/internal/testdb"
)

func TestWorkspaceStopsOnlyWhenEveryOwnerIsDisabled(t *testing.T) {
	t.Parallel()
	ctx, now := t.Context(), time.Now().UTC()
	db := testdb.New(t)
	for _, row := range []any{
		&[]models.User{{ID: "owner", Email: "owner@example.com"}, {ID: "member", Email: "member@example.com"}},
		&models.Organization{ID: "org", Name: "Acme", CreatedAt: now, UpdatedAt: now},
		&[]models.OrganizationMember{{OrganizationID: "org", UserID: "owner", Role: models.OrganizationRoleOwner}, {OrganizationID: "org", UserID: "member", Role: models.OrganizationRoleMember}},
		&models.Workspace{ID: "workspace", OrganizationID: "org", Name: "Acme"},
	} {
		_, err := db.NewInsert().Model(row).Exec(ctx)
		require.NoError(t, err)
	}
	stopped := func(disabled ...string) bool {
		_, err := db.NewUpdate().Model((*models.User)(nil)).Set("disabled_at = CASE WHEN id = ANY(string_to_array(?, ',')) THEN now() END", strings.Join(disabled, ",")).Where("TRUE").Exec(ctx)
		require.NoError(t, err)
		off, err := disabledaccounts.Workspace(ctx, db, "workspace")
		require.NoError(t, err)
		return off
	}
	require.False(t, stopped())
	require.False(t, stopped("member"), "someone else's team keeps posting")
	require.True(t, stopped("owner"))

	_, err := db.NewUpdate().Model((*models.OrganizationMember)(nil)).Set("role = ?", models.OrganizationRoleOwner).Where("user_id = 'member'").Exec(ctx)
	require.NoError(t, err)
	require.False(t, stopped("owner"), "the other owner still runs it")
	require.True(t, stopped("owner", "member"))
}
