package workspaceteam

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/models"
)

func TestAMemberLeavesButTheOwnerAndTheLastAdminStay(t *testing.T) {
	service, db := newTeamTestService(t, 5)
	ctx := t.Context()
	for id, role := range map[string]string{"editor-1": models.WorkspaceRoleEditor, "admin-2": models.WorkspaceRoleAdmin} {
		seedTeamUser(t, db, id, id+"@example.com")
		seedTeamMember(t, db, id, role, service.now())
	}

	require.NoError(t, service.Leave(ctx, "workspace-1", "editor-1"))
	require.Equal(t, ErrorForbidden, ErrorKindOf(service.Leave(ctx, "workspace-1", "editor-1")), "no longer in it")
	require.ErrorContains(t, service.Leave(ctx, "workspace-1", "admin-1"), "owner")

	team, err := service.List(ctx, "workspace-1", "admin-1", Filters{})
	require.NoError(t, err)
	owners := map[string]bool{}
	for _, member := range team.Members {
		owners[member.UserID] = member.Owner
	}
	require.Equal(t, map[string]bool{"admin-1": true, "admin-2": false}, owners)

	require.NoError(t, service.RemoveMember(ctx, "workspace-1", "admin-1", "admin-2"))
	require.ErrorContains(t, service.Leave(ctx, "workspace-1", "admin-2"), "at least one active administrator")

	events, more, err := service.AccessEvents(ctx, "workspace-1", "", 1)
	require.NoError(t, err)
	require.True(t, more)
	rest, more, err := service.AccessEvents(ctx, "workspace-1", events[0].ID, 1)
	require.NoError(t, err)
	require.False(t, more)
	require.ElementsMatch(t, []string{ActionMemberRemoved, ActionMemberLeft}, []string{events[0].Action, rest[0].Action})
	require.Equal(t, "editor-1@example.com", map[string]string{events[0].Action: events[0].SubjectName, rest[0].Action: rest[0].SubjectName}[ActionMemberLeft])
}

func TestAnAdminSeesMembersKeysAndEndsTheOnesOfThisWorkspace(t *testing.T) {
	service, db := newTeamTestService(t, 5)
	ctx, now := t.Context(), service.now()
	seedTeamUser(t, db, "editor-1", "editor-1@example.com")
	seedTeamMember(t, db, "editor-1", models.WorkspaceRoleEditor, now)
	seedTeamUser(t, db, "stranger", "stranger@example.com")
	for _, key := range []models.APIToken{
		{ID: "here", UserID: "editor-1", Name: "Here", WorkspaceID: "workspace-1", Scope: "api:write"},
		{ID: "everywhere", UserID: "editor-1", Name: "Everywhere", Scope: "api:read"},
		{ID: "elsewhere", UserID: "editor-1", Name: "Elsewhere", WorkspaceID: "workspace-2", Scope: "api:read"},
		{ID: "assistant", UserID: "editor-1", Name: "Assistant", WorkspaceID: "workspace-1", Scope: "mcp:full", ClientID: "client"},
		{ID: "foreign", UserID: "stranger", Name: "Foreign", Scope: "api:read"},
	} {
		key.TokenHash, key.TokenPrefix, key.CreatedAt = "hash-"+key.ID, "prefix", now
		_, err := db.NewInsert().Model(&key).Exec(ctx)
		require.NoError(t, err)
	}

	require.Equal(t, ErrorForbidden, ErrorKindOf(service.RevokeMemberKey(ctx, "workspace-1", "here", "editor-1")))
	require.Equal(t, ErrorNotFound, ErrorKindOf(service.RevokeMemberKey(ctx, "workspace-1", "everywhere", "admin-1")))
	require.NoError(t, service.RevokeMemberKey(ctx, "workspace-1", "here", "admin-1"))

	keys, err := service.MemberKeys(ctx, "workspace-1")
	require.NoError(t, err)
	revoked := map[string]bool{}
	for _, key := range keys {
		require.Equal(t, "editor-1@example.com", key.OwnerEmail)
		revoked[key.ID] = !key.RevokedAt.IsZero()
	}
	require.Equal(t, map[string]bool{"here": true, "everywhere": false}, revoked)
	events, _, err := service.AccessEvents(ctx, "workspace-1", "", 5)
	require.NoError(t, err)
	require.Len(t, events, 1)
	require.Equal(t, []string{ActionAPIKeyRevoked, "admin@example.com", "editor-1@example.com"}, []string{events[0].Action, events[0].ActorName, events[0].SubjectName})
}
