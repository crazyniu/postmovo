package notifications

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/openpost/backend/internal/models"
)

func TestAnAdministratorHearsForSomebodyWithoutAccess(t *testing.T) {
	t.Parallel()
	for status, reader := range map[string]string{
		models.WorkspaceMemberStatusActive:   "author",
		models.WorkspaceMemberStatusInactive: "user-1",
		"removed":                            "user-1",
	} {
		t.Run(status, func(t *testing.T) {
			t.Parallel()
			db := notificationsTestDB(t)
			rows := []any{&models.User{ID: "author", Email: "author@example.com", PasswordHash: "hash"}}
			if status != "removed" {
				rows = append(rows, &models.WorkspaceMember{WorkspaceID: "workspace-1", UserID: "author", Role: models.WorkspaceRoleEditor, Status: status})
			}
			for _, row := range rows {
				_, err := db.NewInsert().Model(row).Exec(t.Context())
				require.NoError(t, err)
			}
			service := NewService(db, Options{})
			outcome, err := NewPublicationResultOutcome(PublicationResultFacts{
				RecipientUserID: "author", WorkspaceID: "workspace-1", PublicationID: "post-1", DeliveryID: "delivery-1", FailedDestinations: []string{"LinkedIn"},
			})
			require.NoError(t, err)
			require.NoError(t, service.Record(t.Context(), outcome))

			var readers []string
			require.NoError(t, db.NewSelect().Model((*models.UserNotification)(nil)).Column("user_id").Scan(t.Context(), &readers))
			require.Equal(t, []string{reader}, readers)
		})
	}
}
