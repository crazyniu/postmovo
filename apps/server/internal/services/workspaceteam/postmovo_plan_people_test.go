package workspaceteam

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/entitlements"
)

// An invitation can be older than the plan: the seat it was sent for may be
// gone when it is accepted.
func TestAnInvitationNeedsASeatWhenItIsAccepted(t *testing.T) {
	service, db := newTeamTestService(t, 2)
	seedTeamUser(t, db, "guest-1", "guest@example.com")
	invitation, _, err := service.Invite(t.Context(), InviteInput{
		WorkspaceID: "workspace-1", ActorUserID: "admin-1", Email: "guest@example.com", Role: models.WorkspaceRoleEditor,
	})
	require.NoError(t, err)
	seats := func(limit int64) {
		service.entitlement = entitlements.NewStaticService(entitlements.PlanSnapshot{
			PlanID: "test", Limits: map[entitlements.LimitKey]int64{entitlements.LimitTeamMembers: limit},
		})
	}

	seats(1)
	require.Equal(t, ErrorPayment, ErrorKindOf(service.AcceptInvitation(t.Context(), invitation, "guest-1")))
	seats(2)
	require.NoError(t, service.AcceptInvitation(t.Context(), invitation, "guest-1"), "the invitation is still good")
}
