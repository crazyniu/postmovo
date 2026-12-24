package workspaceteam

import (
	"testing"

	"github.com/openpost/backend/internal/models"
	"github.com/stretchr/testify/require"
)

// A request waits for one person. It must not wait for somebody who cannot
// decide it any more, while what they approved stays approved.
func TestRequestsGoBackWhenTheirApproverCanNoLongerDecide(t *testing.T) {
	change := func(update UpdateMemberInput) func(*testing.T, *Service) error {
		update.WorkspaceID, update.ActorUserID, update.SubjectUserID = "workspace-1", "admin-1", "approver-1"
		return func(t *testing.T, service *Service) error {
			_, err := service.UpdateMember(t.Context(), update)
			return err
		}
	}
	returned := map[string]string{"waiting": "needs_review", "approved": "approved", "for the admin": "pending"}
	untouched := map[string]string{"waiting": "pending", "approved": "approved", "for the admin": "pending"}
	for name, test := range map[string]struct {
		change func(*testing.T, *Service) error
		want   map[string]string
	}{
		"removed": {func(t *testing.T, service *Service) error {
			return service.RemoveMember(t.Context(), "workspace-1", "approver-1", "admin-1")
		}, returned},
		"deactivated":    {change(UpdateMemberInput{Status: models.WorkspaceMemberStatusInactive}), returned},
		"made an editor": {change(UpdateMemberInput{Role: models.WorkspaceRoleEditor}), returned},
		"made an admin":  {change(UpdateMemberInput{Role: models.WorkspaceRoleAdmin}), untouched},
	} {
		t.Run(name, func(t *testing.T) {
			service, db := newTeamTestService(t, 10)
			seedTeamUser(t, db, "approver-1", "approver@example.com")
			seedTeamMember(t, db, "approver-1", models.WorkspaceRoleApprover, service.now())
			for _, request := range []models.PublicationReview{
				{ID: "waiting", ReviewerID: "approver-1"},
				{ID: "approved", ReviewerID: "approver-1", Decision: "approved"},
				{ID: "for the admin", ReviewerID: "admin-1"},
			} {
				state := "pending"
				if request.Decision != "" {
					state = request.Decision
				}
				request.PublicationID, request.WorkspaceID, request.Epoch = request.ID, "workspace-1", 1
				request.FingerprintsJSON, request.SnapshotJSON, request.CreatedAt = "{}", "{}", service.now()
				_, err := db.NewInsert().Model(&models.Publication{
					ID: request.ID, WorkspaceID: "workspace-1", CreatedByID: "admin-1", Status: models.PublicationStatusDraft,
					ReviewID: request.ID, ReviewEpoch: 1, ReviewState: state,
				}).Exec(t.Context())
				require.NoError(t, err)
				_, err = db.NewInsert().Model(&request).Exec(t.Context())
				require.NoError(t, err)
			}

			require.NoError(t, test.change(t, service))

			var posts []models.Publication
			require.NoError(t, db.NewSelect().Model(&posts).Scan(t.Context()))
			states := map[string]string{}
			for _, post := range posts {
				states[post.ID] = post.ReviewState
			}
			require.Equal(t, test.want, states)
		})
	}
}
