package accountdeletion

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/publicationauth"
	"github.com/openpost/backend/internal/testdb"
)

func TestImpactShowsTheOwnershipTransferAndBlocksActiveBilling(t *testing.T) {
	t.Parallel()

	db := testdb.New(t)
	now := time.Now().UTC()
	users := []models.User{
		{ID: "user-1", Email: "owner@example.com", CreatedAt: now},
		{ID: "user-2", Email: "member@example.com", CreatedAt: now},
	}
	_, err := db.NewInsert().Model(&users).Exec(t.Context())
	require.NoError(t, err)
	_, err = db.NewInsert().Model(&models.Organization{ID: "org-1", Name: "Shared", CreatedByID: "user-1", CreatedAt: now, UpdatedAt: now}).Exec(t.Context())
	require.NoError(t, err)
	members := []models.OrganizationMember{
		{OrganizationID: "org-1", UserID: "user-1", Role: models.OrganizationRoleOwner, CreatedAt: now},
		{OrganizationID: "org-1", UserID: "user-2", Role: models.OrganizationRoleMember, CreatedAt: now},
	}
	_, err = db.NewInsert().Model(&members).Exec(t.Context())
	require.NoError(t, err)
	_, err = db.NewInsert().Model(&models.Workspace{ID: "workspace-1", OrganizationID: "org-1", Name: "Shared", Timezone: "UTC", CreatedAt: now}).Exec(t.Context())
	require.NoError(t, err)
	_, err = db.NewInsert().Model(&models.WorkspaceMember{WorkspaceID: "workspace-1", UserID: "user-1", Role: models.WorkspaceRoleAdmin}).Exec(t.Context())
	require.NoError(t, err)
	_, err = db.NewInsert().Model(&models.OrganizationPlan{
		OrganizationID: "org-1", Plan: "team", Channels: 1, BillingCycle: "monthly",
		PaddleSubscriptionID: "subscription-1", SubscriptionStatus: "active", UpdatedAt: now,
	}).Exec(t.Context())
	require.NoError(t, err)

	impact, err := NewService(db, nil, nil).Impact(t.Context(), "user-1")
	require.NoError(t, err)
	codes := make([]string, 0, len(impact.Blockers))
	for _, blocker := range impact.Blockers {
		codes = append(codes, blocker.Code)
	}
	require.Contains(t, codes, "active_billing")
	require.Len(t, impact.OwnershipTransfers, 1)
	require.Equal(t, "member@example.com", impact.OwnershipTransfers[0].SuccessorEmail)
}

func TestDeleteHandsOverWorkspacesThatWouldLoseTheirOnlyAdmin(t *testing.T) {
	t.Parallel()

	db := testdb.New(t)
	now := time.Now().UTC()
	insert := func(model any) {
		_, err := db.NewInsert().Model(model).Exec(t.Context())
		require.NoError(t, err)
	}
	leaving := models.User{ID: "user-1", Email: "owner@example.com", CreatedAt: now}
	insert(&[]models.User{leaving, {ID: "user-2", Email: "member@example.com", CreatedAt: now}, {ID: "user-3", Email: "other@example.com", CreatedAt: now}})
	insert(&models.Organization{ID: "org-1", Name: "Shared", CreatedByID: "user-1", CreatedAt: now, UpdatedAt: now})
	insert(&[]models.OrganizationMember{
		{OrganizationID: "org-1", UserID: "user-1", Role: models.OrganizationRoleOwner, CreatedAt: now},
		{OrganizationID: "org-1", UserID: "user-2", Role: models.OrganizationRoleMember, CreatedAt: now.Add(time.Second)},
		{OrganizationID: "org-1", UserID: "user-3", Role: models.OrganizationRoleMember, CreatedAt: now.Add(time.Minute)},
	})
	for _, id := range []string{"alone", "viewed", "shared"} {
		insert(&models.Workspace{ID: id, OrganizationID: "org-1", Name: id, Timezone: "UTC", CreatedAt: now})
		insert(&models.WorkspaceMember{WorkspaceID: id, UserID: "user-1", Role: models.WorkspaceRoleAdmin, Status: models.WorkspaceMemberStatusActive})
	}
	insert(&models.WorkspaceMember{WorkspaceID: "viewed", UserID: "user-2", Role: models.WorkspaceRoleViewer, Status: models.WorkspaceMemberStatusActive})
	insert(&models.WorkspaceMember{WorkspaceID: "shared", UserID: "user-3", Role: models.WorkspaceRoleAdmin, Status: models.WorkspaceMemberStatusActive})

	require.NoError(t, NewService(db, nil, nil).Delete(t.Context(), &leaving))

	var members []models.WorkspaceMember
	require.NoError(t, db.NewSelect().Model(&members).Order("workspace_id").Scan(t.Context()))
	access := make([]string, 0, len(members))
	for _, member := range members {
		access = append(access, member.WorkspaceID+" "+member.UserID+" "+member.Role)
	}
	require.Equal(t, []string{"alone user-2 admin", "shared user-3 admin", "viewed user-2 admin"}, access)
}

// The worker sends a scheduled post only with the authorization its sender left.
func TestWhatSomebodyScheduledStillGoesOutAfterTheirAccountIsGone(t *testing.T) {
	t.Parallel()

	db := testdb.New(t)
	now := time.Now().UTC()
	customer(t, db, "teammate", func(*models.User) {})
	leaving := models.User{ID: "leaving", Email: "leaving@example.com", CreatedAt: now}
	for _, model := range []any{
		&leaving,
		&models.OrganizationMember{OrganizationID: "teammate-org", UserID: "leaving", Role: models.OrganizationRoleMember, CreatedAt: now},
		&models.WorkspaceMember{WorkspaceID: "teammate-workspace", UserID: "leaving", Role: models.WorkspaceRoleAdmin, Status: models.WorkspaceMemberStatusActive},
		&[]models.Publication{
			{ID: "scheduled", WorkspaceID: "teammate-workspace", CreatedByID: "leaving", Status: models.PublicationStatusScheduled},
			{ID: "waiting", WorkspaceID: "teammate-workspace", CreatedByID: "teammate", Status: models.PublicationStatusDraft, ReviewEpoch: 1, ReviewState: "pending"},
		},
		&models.PublicationAuthorization{
			ID: "receipt", BatchID: "batch", JobID: "job", WorkspaceID: "teammate-workspace", PublicationID: "scheduled", RenditionID: "rendition",
			Action: publicationauth.ActionPublish, ActorOrigin: publicationauth.OriginBrowser, ActorUserID: "leaving", ActorSessionID: "session",
			PublicationRevision: 1, SocialAccountID: "account", TargetKey: "account", ScheduledAt: now.Add(time.Hour),
			ContentHash: "sha256:content", MediaHash: "sha256:media", SettingsHash: "sha256:settings", PolicyMode: publicationauth.PolicyScheduled,
			ProviderPolicyMode: "provider.unspecified", ExecutionIntent: "production", ConfirmedAt: now,
		},
		&models.PublicationReview{ID: "request", PublicationID: "waiting", WorkspaceID: "teammate-workspace", RequestedBy: "teammate", ReviewerID: "leaving", Epoch: 1, SnapshotJSON: "{}", FingerprintsJSON: "{}", CreatedAt: now},
	} {
		_, err := db.NewInsert().Model(model).Exec(t.Context())
		require.NoError(t, err)
	}
	_, err := db.NewUpdate().Model((*models.Publication)(nil)).Set("review_id = 'request'").Where("id = 'waiting'").Exec(t.Context())
	require.NoError(t, err)

	require.NoError(t, NewService(db, nil, nil).Delete(t.Context(), &leaving))

	kept, err := db.NewSelect().Model((*models.PublicationAuthorization)(nil)).Where("id = 'receipt'").Exists(t.Context())
	require.NoError(t, err)
	require.True(t, kept)
	var waiting models.Publication
	require.NoError(t, db.NewSelect().Model(&waiting).Where("id = 'waiting'").Scan(t.Context()))
	require.Equal(t, "needs_review", waiting.ReviewState, "nobody waits for somebody who is gone")
}

// customer has a workspace of their own, as after signing up.
func customer(t *testing.T, db *bun.DB, id string, change func(*models.User)) {
	t.Helper()
	now := time.Now().UTC()
	user := &models.User{ID: id, Email: id + "@example.com", CreatedAt: now}
	change(user)
	for _, model := range []any{
		user,
		&models.Organization{ID: id + "-org", Name: id, CreatedByID: id, CreatedAt: now, UpdatedAt: now},
		&models.OrganizationMember{OrganizationID: id + "-org", UserID: id, Role: models.OrganizationRoleOwner, CreatedAt: now},
		&models.Workspace{ID: id + "-workspace", OrganizationID: id + "-org", Name: id, Timezone: "UTC", CreatedAt: now},
		&models.WorkspaceMember{WorkspaceID: id + "-workspace", UserID: id, Role: models.WorkspaceRoleAdmin, Status: models.WorkspaceMemberStatusActive},
	} {
		_, err := db.NewInsert().Model(model).Exec(t.Context())
		require.NoError(t, err)
	}
}

func TestRunRequestedDeletesOnlyTheAccountsAnOperatorAskedFor(t *testing.T) {
	t.Parallel()

	db := testdb.New(t)
	asked := func(user *models.User) {
		user.DeletionRequestedAt, user.DisabledAt = time.Now().UTC(), time.Now().UTC()
	}
	customer(t, db, "asked", asked)
	customer(t, db, "disabled", func(user *models.User) { user.DisabledAt = time.Now().UTC() })
	customer(t, db, "untouched", func(*models.User) {})
	customer(t, db, "paying", asked)
	_, err := db.NewInsert().Model(&models.OrganizationPlan{
		OrganizationID: "paying-org", Plan: "team", Channels: 1, BillingCycle: "monthly",
		PaddleSubscriptionID: "subscription-1", SubscriptionStatus: "active", UpdatedAt: time.Now().UTC(),
	}).Exec(t.Context())
	require.NoError(t, err)
	customer(t, db, "administrator", func(user *models.User) {
		asked(user)
		user.IsAdmin = true
	})

	service := NewService(db, nil, nil)
	require.NoError(t, service.RunRequested(t.Context()))
	require.NoError(t, service.RunRequested(t.Context()))
	// Taken back after the run had listed it.
	require.NoError(t, service.runRequest(t.Context(), "untouched"))

	var users []models.User
	require.NoError(t, db.NewSelect().Model(&users).Order("id").Scan(t.Context()))
	left := map[string]string{}
	for _, user := range users {
		require.True(t, user.DeletionRequestedAt.IsZero(), user.ID)
		left[user.ID] = user.DeletionRefusal
	}
	require.Equal(t, map[string]string{
		"administrator": BlockerLastAdministrator, "disabled": "", "paying": "active_billing", "untouched": "",
	}, left)

	var workspaces []string
	require.NoError(t, db.NewSelect().Model((*models.Workspace)(nil)).Column("id").Order("id").Scan(t.Context(), &workspaces))
	require.Equal(t, []string{"administrator-workspace", "disabled-workspace", "paying-workspace", "untouched-workspace"}, workspaces)
}

func TestTheOnlyAdministratorStaysWhileOthersUseTheApp(t *testing.T) {
	t.Parallel()

	db := testdb.New(t)
	customer(t, db, "administrator", func(user *models.User) { user.IsAdmin = true })
	customer(t, db, "other", func(*models.User) {})
	service := NewService(db, nil, nil)

	var blocked *BlockedError
	require.ErrorAs(t, service.Delete(t.Context(), &models.User{ID: "administrator"}), &blocked)
	require.Len(t, blocked.Blockers, 1)
	require.Equal(t, BlockerLastAdministrator, blocked.Blockers[0].Code)

	require.NoError(t, service.Delete(t.Context(), &models.User{ID: "other"}))
	require.NoError(t, service.Delete(t.Context(), &models.User{ID: "administrator"}))
	left, err := db.NewSelect().Model((*models.User)(nil)).Count(t.Context())
	require.NoError(t, err)
	require.Zero(t, left)
}
