// Package accountdeletion removes an account together with everything only it
// owns. People ask for it on their account page; an operator asks for it by
// setting users.deletion_requested_at, which the worker carries out.
package accountdeletion

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"sort"
	"strings"
	"time"

	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/mediastore"
	"github.com/openpost/backend/internal/services/organizationdeletion"
	"github.com/openpost/backend/internal/services/postmovoplans"
	"github.com/openpost/backend/internal/services/workspacedeletion"
)

// BlockerLastAdministrator is the code of a blocker for the account that is the
// only administrator while others use the app.
const BlockerLastAdministrator = "last_administrator"

type DeletionBlocker struct {
	Code           string `json:"code"`
	Message        string `json:"message"`
	OrganizationID string `json:"organization_id,omitempty"`
	WorkspaceID    string `json:"workspace_id,omitempty"`
}

type DeletionOwnershipTransfer struct {
	OrganizationID   string `json:"organization_id"`
	OrganizationName string `json:"organization_name"`
	SuccessorEmail   string `json:"successor_email"`
}

type Impact struct {
	Organizations      int                         `json:"organizations"`
	Workspaces         int                         `json:"workspaces"`
	SocialAccounts     int                         `json:"social_accounts"`
	Publications       int                         `json:"publications"`
	Media              int                         `json:"media"`
	Blockers           []DeletionBlocker           `json:"blockers"`
	OwnershipTransfers []DeletionOwnershipTransfer `json:"ownership_transfers"`
}

type deletionPlan struct {
	personalOrganizationIDs []string
	retainedSuccessors      map[string]string
	ownershipTransfers      []DeletionOwnershipTransfer
	blockers                []DeletionBlocker
}

// BlockedError says that something has to be settled before the account can go.
type BlockedError struct{ Blockers []DeletionBlocker }

func (e *BlockedError) Error() string {
	codes := make([]string, 0, len(e.Blockers))
	for _, blocker := range e.Blockers {
		codes = append(codes, blocker.Code)
	}
	return "account deletion is blocked: " + strings.Join(codes, ", ")
}

type Service struct {
	db        *bun.DB
	storage   mediastore.BlobStorage
	decryptor workspacedeletion.AcceptURLDecryptor
}

func NewService(db *bun.DB, storage mediastore.BlobStorage, decryptor workspacedeletion.AcceptURLDecryptor) *Service {
	return &Service{db: db, storage: storage, decryptor: decryptor}
}

// PersonalWorkspaceIDs lists the workspaces that only this person can use and
// that therefore go with the account.
func (s *Service) PersonalWorkspaceIDs(ctx context.Context, userID string) ([]string, error) {
	plan, err := s.planOrganizationDeletion(ctx, userID)
	if err != nil {
		return nil, err
	}
	return s.workspaceIDsForOrganizations(ctx, plan.personalOrganizationIDs)
}

// Delete removes the account, or returns a BlockedError and changes nothing.
func (s *Service) Delete(ctx context.Context, user *models.User) error {
	impact, plan, err := s.inspect(ctx, user.ID)
	if err != nil {
		return fmt.Errorf("inspect account deletion: %w", err)
	}
	if len(impact.Blockers) > 0 {
		return &BlockedError{Blockers: impact.Blockers}
	}
	objectKeys, cleanupJobIDs, err := s.deleteDatabaseRecords(ctx, user, plan)
	if err != nil {
		return fmt.Errorf("delete account records: %w", err)
	}
	if err := s.deleteStoredObjectKeys(ctx, objectKeys); err != nil {
		log.Printf("account %s deleted; %d deferred object cleanup jobs will retry: %v", user.ID, len(cleanupJobIDs), err)
	} else if len(cleanupJobIDs) > 0 {
		_, _ = s.db.NewDelete().Model((*models.Job)(nil)).Where("id IN (?)", bun.List(cleanupJobIDs)).Exec(ctx)
	}
	return nil
}

// Impact previews what deleting an account removes, hands over, and what has to
// be settled first.
func (s *Service) Impact(ctx context.Context, userID string) (Impact, error) {
	impact, _, err := s.inspect(ctx, userID)
	return impact, err
}

func (s *Service) inspect(ctx context.Context, userID string) (Impact, deletionPlan, error) {
	impact := Impact{
		Blockers:           []DeletionBlocker{},
		OwnershipTransfers: []DeletionOwnershipTransfer{},
	}
	plan, err := s.planOrganizationDeletion(ctx, userID)
	if err != nil {
		return impact, plan, err
	}
	impact.Organizations = len(plan.personalOrganizationIDs)
	impact.Blockers = append(impact.Blockers, plan.blockers...)
	impact.OwnershipTransfers = append(impact.OwnershipTransfers, plan.ownershipTransfers...)
	if err := s.appendLegacyMembershipBlockers(ctx, userID, &impact); err != nil {
		return impact, plan, err
	}
	workspaceIDs, err := s.workspaceIDsForOrganizations(ctx, plan.personalOrganizationIDs)
	if err != nil {
		return impact, plan, err
	}
	impact.Workspaces = len(workspaceIDs)
	if err := s.countDeletionWorkspaceData(ctx, workspaceIDs, &impact); err != nil {
		return impact, plan, err
	}
	if err := s.appendBillingBlockers(ctx, userID, &impact); err != nil {
		return impact, plan, err
	}
	if err := s.appendAdministratorBlocker(ctx, userID, &impact); err != nil {
		return impact, plan, err
	}
	sort.Slice(impact.Blockers, func(i, j int) bool {
		return impact.Blockers[i].Code+impact.Blockers[i].OrganizationID < impact.Blockers[j].Code+impact.Blockers[j].OrganizationID
	})
	sort.Slice(impact.OwnershipTransfers, func(i, j int) bool {
		return impact.OwnershipTransfers[i].OrganizationID < impact.OwnershipTransfers[j].OrganizationID
	})
	return impact, plan, nil
}

func (s *Service) appendLegacyMembershipBlockers(ctx context.Context, userID string, impact *Impact) error {
	workspaceIDs, err := s.userWorkspaceIDs(ctx, userID)
	if err != nil || len(workspaceIDs) == 0 {
		return err
	}
	organizationIDs, _, err := s.organizationMemberships(ctx, userID)
	if err != nil {
		return err
	}
	var workspaces []models.Workspace
	if err := s.db.NewSelect().Model(&workspaces).Column("id", "organization_id").
		Where("id IN (?)", bun.List(workspaceIDs)).Scan(ctx); !noRowsOrNil(err) {
		return err
	}
	organizationSet := make(map[string]struct{}, len(organizationIDs))
	for _, organizationID := range organizationIDs {
		organizationSet[organizationID] = struct{}{}
	}
	for _, workspace := range workspaces {
		_, hasOrganizationMembership := organizationSet[workspace.OrganizationID]
		if strings.TrimSpace(workspace.OrganizationID) == "" || !hasOrganizationMembership {
			impact.Blockers = append(impact.Blockers, DeletionBlocker{
				Code: "legacy_workspace_membership", WorkspaceID: workspace.ID,
				Message: "Ask the instance operator to remove this legacy workspace membership before deleting the account.",
			})
		}
	}
	return nil
}

func (s *Service) countDeletionWorkspaceData(ctx context.Context, workspaceIDs []string, impact *Impact) error {
	if len(workspaceIDs) == 0 {
		return nil
	}
	for target, model := range map[*int]any{
		&impact.SocialAccounts: (*models.SocialAccount)(nil),
		&impact.Publications:   (*models.Publication)(nil),
		&impact.Media:          (*models.MediaAttachment)(nil),
	} {
		count, err := s.db.NewSelect().Model(model).Where("workspace_id IN (?)", bun.List(workspaceIDs)).Count(ctx)
		if err != nil {
			return err
		}
		*target = int(count)
	}
	return nil
}

func (s *Service) appendBillingBlockers(ctx context.Context, userID string, impact *Impact) error {
	_, organizationIDs, err := s.organizationMemberships(ctx, userID)
	if err != nil {
		return err
	}
	for _, organizationID := range organizationIDs {
		// PostMovo fork: a plan bought through Paddle would keep charging.
		renewing, err := postmovoplans.RenewingSubscription(ctx, s.db, organizationID)
		if err != nil {
			return err
		}
		if renewing {
			impact.Blockers = append(impact.Blockers, DeletionBlocker{
				Code: "active_billing", OrganizationID: organizationID,
				Message: "Cancel your subscription under Settings › Billing before deleting this account.",
			})
		}
	}
	return nil
}

// appendAdministratorBlocker keeps the only administrator. Handing the rights on
// by itself would give them to a customer.
func (s *Service) appendAdministratorBlocker(ctx context.Context, userID string, impact *Impact) error {
	var needed bool
	if err := s.db.NewRaw(`
		SELECT account.is_admin
			AND EXISTS (SELECT 1 FROM users WHERE id <> account.id)
			AND NOT EXISTS (SELECT 1 FROM users WHERE id <> account.id AND is_admin)
		FROM users AS account WHERE account.id = ?`, userID).Scan(ctx, &needed); err != nil {
		return err
	}
	if needed {
		impact.Blockers = append(impact.Blockers, DeletionBlocker{
			Code:    BlockerLastAdministrator,
			Message: "This is the only administrator. Make another account an administrator before deleting this one.",
		})
	}
	return nil
}

func (s *Service) organizationMemberships(ctx context.Context, userID string) ([]string, []string, error) {
	var memberships []models.OrganizationMember
	if err := s.db.NewSelect().Model(&memberships).Where("user_id = ?", userID).Scan(ctx); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, nil, err
	}
	all := make([]string, 0, len(memberships))
	owners := make([]string, 0, len(memberships))
	for _, membership := range memberships {
		all = append(all, membership.OrganizationID)
		if membership.Role == models.OrganizationRoleOwner {
			owners = append(owners, membership.OrganizationID)
		}
	}
	return all, owners, nil
}

func (s *Service) userWorkspaceIDs(ctx context.Context, userID string) ([]string, error) {
	var memberships []models.WorkspaceMember
	if err := s.db.NewSelect().Model(&memberships).Column("workspace_id").Where("user_id = ?", userID).Scan(ctx); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	ids := make([]string, 0, len(memberships))
	for _, membership := range memberships {
		ids = append(ids, membership.WorkspaceID)
	}
	return ids, nil
}

func (s *Service) planOrganizationDeletion(ctx context.Context, userID string) (deletionPlan, error) {
	plan := deletionPlan{
		personalOrganizationIDs: []string{},
		retainedSuccessors:      map[string]string{},
		ownershipTransfers:      []DeletionOwnershipTransfer{},
		blockers:                []DeletionBlocker{},
	}
	var memberships []struct {
		OrganizationID   string `bun:"organization_id"`
		OrganizationName string `bun:"organization_name"`
		Role             string `bun:"role"`
	}
	if err := s.db.NewSelect().
		TableExpr("organization_members AS om").
		ColumnExpr("om.organization_id, o.name AS organization_name, om.role").
		Join("JOIN organizations AS o ON o.id = om.organization_id").
		Where("om.user_id = ?", userID).
		Order("om.organization_id ASC").
		Scan(ctx, &memberships); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return plan, err
	}
	for _, membership := range memberships {
		memberCount, err := s.db.NewSelect().Model((*models.OrganizationMember)(nil)).
			Where("organization_id = ?", membership.OrganizationID).Count(ctx)
		if err != nil {
			return plan, err
		}
		if memberCount == 1 && membership.Role == models.OrganizationRoleOwner {
			plan.personalOrganizationIDs = append(plan.personalOrganizationIDs, membership.OrganizationID)
			continue
		}
		if memberCount <= 1 {
			plan.blockers = append(plan.blockers, DeletionBlocker{
				Code: "orphaned_organization_membership", OrganizationID: membership.OrganizationID,
				Message: "Ask the instance operator to repair this organization membership before deleting the account.",
			})
			continue
		}

		var successor struct {
			UserID string `bun:"user_id"`
			Email  string `bun:"email"`
		}
		if err := s.db.NewSelect().
			TableExpr("organization_members AS om").
			ColumnExpr("om.user_id, u.email").
			Join("JOIN users AS u ON u.id = om.user_id").
			Where("om.organization_id = ? AND om.user_id != ?", membership.OrganizationID, userID).
			OrderExpr("CASE om.role WHEN 'owner' THEN 0 WHEN 'admin' THEN 1 ELSE 2 END ASC").
			OrderExpr("om.created_at ASC").
			Limit(1).
			Scan(ctx, &successor); err != nil {
			return plan, err
		}
		plan.retainedSuccessors[membership.OrganizationID] = successor.UserID
		if membership.Role == models.OrganizationRoleOwner {
			plan.ownershipTransfers = append(plan.ownershipTransfers, DeletionOwnershipTransfer{
				OrganizationID: membership.OrganizationID, OrganizationName: membership.OrganizationName,
				SuccessorEmail: successor.Email,
			})
		}
	}
	return plan, nil
}

func (s *Service) workspaceIDsForOrganizations(ctx context.Context, organizationIDs []string) ([]string, error) {
	if len(organizationIDs) == 0 {
		return []string{}, nil
	}
	var workspaces []models.Workspace
	if err := s.db.NewSelect().Model(&workspaces).Column("id").Where("organization_id IN (?)", bun.List(organizationIDs)).Scan(ctx); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	ids := make([]string, 0, len(workspaces))
	for _, workspace := range workspaces {
		ids = append(ids, workspace.ID)
	}
	return ids, nil
}

func (s *Service) deleteStoredObjectKeys(ctx context.Context, keys []string) error {
	if s.storage == nil {
		return nil
	}
	for _, key := range keys {
		if err := s.storage.Delete(ctx, key); err != nil {
			return fmt.Errorf("delete stored object %q: %w", key, err)
		}
	}
	return nil
}

func (s *Service) deleteDatabaseRecords(ctx context.Context, user *models.User, plan deletionPlan) ([]string, []string, error) {
	var objectKeys []string
	var cleanupJobIDs []string
	err := s.db.RunInTx(ctx, &sql.TxOptions{}, func(txCtx context.Context, tx bun.Tx) error {
		keySet := make(map[string]struct{})
		if strings.TrimSpace(user.AvatarObjectKey) != "" {
			keySet[user.AvatarObjectKey] = struct{}{}
			avatarJobs, err := workspacedeletion.EnqueueStorageCleanup(txCtx, tx, []string{user.AvatarObjectKey})
			if err != nil {
				return err
			}
			cleanupJobIDs = append(cleanupJobIDs, avatarJobs...)
		}
		if err := transferRetainedOrganizations(txCtx, tx, user.ID, plan.retainedSuccessors); err != nil {
			return err
		}
		for _, organizationID := range plan.personalOrganizationIDs {
			orgKeys, orgJobs, err := organizationdeletion.DeleteOrganizationInTx(
				txCtx, tx, organizationID, s.decryptor,
			)
			if err != nil {
				return err
			}
			for _, key := range orgKeys {
				keySet[key] = struct{}{}
			}
			cleanupJobIDs = append(cleanupJobIDs, orgJobs...)
		}
		objectKeys = make([]string, 0, len(keySet))
		for key := range keySet {
			objectKeys = append(objectKeys, key)
		}
		sort.Strings(objectKeys)
		if err := deleteUserScopedData(txCtx, tx, user.ID); err != nil {
			return err
		}
		return deleteUserRow(txCtx, tx, user.ID)
	})
	return objectKeys, cleanupJobIDs, err
}

func transferRetainedOrganizations(ctx context.Context, tx bun.Tx, userID string, successors map[string]string) error {
	for organizationID, successorID := range successors {
		if err := transferRetainedOrganization(ctx, tx, userID, organizationID, successorID); err != nil {
			return err
		}
	}
	return nil
}

func transferRetainedOrganization(ctx context.Context, tx bun.Tx, userID, organizationID, successorID string) error {
	wasOwner, err := tx.NewSelect().Model((*models.OrganizationMember)(nil)).
		Where("organization_id = ? AND user_id = ? AND role = ?", organizationID, userID, models.OrganizationRoleOwner).
		Exists(ctx)
	if err != nil {
		return err
	}
	if wasOwner {
		if _, err := tx.NewUpdate().Model((*models.OrganizationMember)(nil)).
			Set("role = ?", models.OrganizationRoleOwner).
			Where("organization_id = ? AND user_id = ?", organizationID, successorID).
			Exec(ctx); err != nil {
			return err
		}
	}
	if _, err := tx.NewUpdate().Model((*models.Organization)(nil)).
		Set("created_by = ?", successorID).
		Where("id = ? AND created_by = ?", organizationID, userID).
		Exec(ctx); err != nil {
		return err
	}
	var workspaceIDs []string
	if err := tx.NewSelect().Model((*models.Workspace)(nil)).Column("id").
		Where("organization_id = ?", organizationID).Scan(ctx, &workspaceIDs); !noRowsOrNil(err) {
		return err
	}
	if len(workspaceIDs) > 0 {
		if _, err := tx.NewUpdate().Model((*models.Publication)(nil)).
			Set("created_by = ?", successorID).
			Where("created_by = ? AND workspace_id IN (?)", userID, bun.List(workspaceIDs)).
			Exec(ctx); err != nil {
			return err
		}
	}
	return adoptWorkspacesWithoutAdmin(ctx, tx, userID, successorID, workspaceIDs)
}

// adoptWorkspacesWithoutAdmin makes the successor an admin of every workspace whose only
// admin is leaving. Without it nobody could open the workspace, while its connected
// accounts stay and its scheduled posts still go out.
func adoptWorkspacesWithoutAdmin(ctx context.Context, tx bun.Tx, userID, successorID string, workspaceIDs []string) error {
	if len(workspaceIDs) == 0 {
		return nil
	}
	var members []models.WorkspaceMember
	if err := tx.NewSelect().Model(&members).
		Where("workspace_id IN (?) AND role = ? AND status = ?", bun.List(workspaceIDs), models.WorkspaceRoleAdmin, models.WorkspaceMemberStatusActive).
		Scan(ctx); !noRowsOrNil(err) {
		return err
	}
	leaving, staying := map[string]bool{}, map[string]bool{}
	for _, member := range members {
		if member.UserID == userID {
			leaving[member.WorkspaceID] = true
		} else {
			staying[member.WorkspaceID] = true
		}
	}
	now := time.Now().UTC()
	for workspaceID := range leaving {
		if staying[workspaceID] {
			continue
		}
		if _, err := tx.NewInsert().Model(&models.WorkspaceMember{
			WorkspaceID: workspaceID, UserID: successorID, Role: models.WorkspaceRoleAdmin,
			Status: models.WorkspaceMemberStatusActive, CreatedAt: now, UpdatedAt: now,
		}).On("CONFLICT (workspace_id, user_id) DO UPDATE").
			Set("role = EXCLUDED.role, status = EXCLUDED.status, deactivated_at = NULL, updated_at = EXCLUDED.updated_at").
			Exec(ctx); err != nil {
			return err
		}
	}
	return nil
}

// deleteUserScopedData removes the user's rows that the users foreign keys do
// not: jobs that name the user and publication authorizations they gave.
// Sessions, CLI sessions, prompts, credentials, memberships and
// sent invitations go with the user row; accepted invitations keep their row
// without the user.
func deleteUserScopedData(ctx context.Context, tx bun.Tx, userID string) error {
	if err := workspacedeletion.DeleteJobsReferencing(ctx, tx, []string{userID}); err != nil {
		return err
	}
	for _, deletion := range []struct {
		model  any
		column string
	}{
		{(*models.PublicationAuthorization)(nil), "actor_user_id"},
	} {
		if _, err := tx.NewDelete().Model(deletion.model).Where("? = ?", bun.Ident(deletion.column), userID).Exec(ctx); err != nil {
			return err
		}
	}
	return nil
}

func deleteUserRow(ctx context.Context, tx bun.Tx, userID string) error {
	result, err := tx.NewDelete().Model((*models.User)(nil)).Where("id = ?", userID).Exec(ctx)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows != 1 {
		return fmt.Errorf("delete user: expected one row")
	}
	return nil
}

func noRowsOrNil(err error) bool {
	return err == nil || errors.Is(err, sql.ErrNoRows)
}
