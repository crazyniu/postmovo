package workspaceteam

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/entitlements"
	"github.com/openpost/backend/internal/services/publicationauth"
)

// PostMovo: a plan covers one person or a team. A smaller plan pauses whoever
// it has no seat for, and a larger one brings the same people back. What an
// administrator decided about somebody stays.

// PausedPerson is somebody a plan has no seat for any more.
type PausedPerson struct {
	ID       string `bun:"id"`
	Email    string `bun:"email"`
	Language string `bun:"language"`
	// Workspaces are the names of those the person can no longer open.
	Workspaces []string `bun:"-"`
}

// FitPeople gives the organization's seats to its first owner and then to
// whoever joined earliest, and returns the people it paused just now. A
// negative number of seats has room for everybody. The owner runs every
// workspace somebody was paused in, so that none is left without an
// administrator.
func FitPeople(ctx context.Context, tx bun.Tx, organizationID string, seats int64, now time.Time) ([]PausedPerson, error) {
	var workspaces []models.Workspace
	if err := tx.NewSelect().Model(&workspaces).Column("id", "name").
		Where("organization_id = ?", organizationID).Order("id ASC").For("NO KEY UPDATE").Scan(ctx); err != nil {
		return nil, fmt.Errorf("lock workspaces: %w", err)
	}
	var ownerID string
	err := tx.NewSelect().Model((*models.OrganizationMember)(nil)).Column("user_id").
		Where("organization_id = ? AND role = ?", organizationID, models.OrganizationRoleOwner).
		Order("created_at ASC", "user_id ASC").Limit(1).Scan(ctx, &ownerID)
	if errors.Is(err, sql.ErrNoRows) || len(workspaces) == 0 {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("load organization owner: %w", err)
	}
	names := make(map[string]string, len(workspaces))
	ids := make([]string, 0, len(workspaces))
	for _, workspace := range workspaces {
		names[workspace.ID] = workspace.Name
		ids = append(ids, workspace.ID)
	}
	var members []models.WorkspaceMember
	if err := tx.NewSelect().Model(&members).
		Where("workspace_id IN (?)", bun.List(ids)).
		Where("status = ? OR plan_paused_at IS NOT NULL", models.WorkspaceMemberStatusActive).
		Order("created_at ASC", "user_id ASC", "workspace_id ASC").Scan(ctx); err != nil {
		return nil, fmt.Errorf("load members: %w", err)
	}
	seated := map[string]bool{ownerID: true}
	for _, member := range members {
		if seats < 0 || int64(len(seated)) < seats {
			seated[member.UserID] = true
		}
	}
	paused := map[string][]string{}
	for _, member := range members {
		active := member.Status == models.WorkspaceMemberStatusActive
		if active == seated[member.UserID] {
			continue
		}
		if active {
			paused[member.UserID] = append(paused[member.UserID], names[member.WorkspaceID])
			if err := makeAdmin(ctx, tx, member.WorkspaceID, ownerID, now); err != nil {
				return nil, err
			}
		}
		if err := setPlanPause(ctx, tx, member, active, now); err != nil {
			return nil, err
		}
	}
	return pausedPeople(ctx, tx, paused)
}

// setPlanPause pauses a member, or gives back the access a plan took away.
func setPlanPause(ctx context.Context, tx bun.Tx, member models.WorkspaceMember, pause bool, now time.Time) error {
	status, action, since := models.WorkspaceMemberStatusActive, ActionMemberReactivated, time.Time{}
	if pause {
		status, action, since = models.WorkspaceMemberStatusInactive, ActionMemberDeactivated, now
	}
	if _, err := tx.NewUpdate().Model((*models.WorkspaceMember)(nil)).
		Set("status = ?, deactivated_at = ?, plan_paused_at = ?, updated_at = ?", status, nullTime(since), nullTime(since), now).
		Where("workspace_id = ? AND user_id = ?", member.WorkspaceID, member.UserID).Exec(ctx); err != nil {
		return fmt.Errorf("change member access: %w", err)
	}
	if pause {
		if err := publicationauth.ReturnRequests(ctx, tx, member.WorkspaceID, member.UserID); err != nil {
			return err
		}
	}
	return insertAudit(ctx, tx, models.WorkspaceAccessAuditEvent{
		WorkspaceID: member.WorkspaceID, SubjectUserID: member.UserID, Action: action, Role: member.Role,
		PreviousStatus: member.Status, Status: status, CreatedAt: now,
	})
}

// makeAdmin lets the person run the workspace, also one they never joined.
func makeAdmin(ctx context.Context, tx bun.Tx, workspaceID, userID string, now time.Time) error {
	result, err := tx.NewInsert().Model(&models.WorkspaceMember{
		WorkspaceID: workspaceID, UserID: userID, Role: models.WorkspaceRoleAdmin, Status: models.WorkspaceMemberStatusActive,
		CreatedAt: now, UpdatedAt: now,
	}).On("CONFLICT (workspace_id, user_id) DO UPDATE").
		Set("role = EXCLUDED.role, status = EXCLUDED.status, updated_at = EXCLUDED.updated_at, deactivated_at = NULL, plan_paused_at = NULL").
		Where("workspace_member.role <> EXCLUDED.role OR workspace_member.status <> EXCLUDED.status").
		Exec(ctx)
	if err != nil {
		return fmt.Errorf("give the owner the workspace: %w", err)
	}
	if changed, err := result.RowsAffected(); err != nil || changed == 0 {
		return err
	}
	return insertAudit(ctx, tx, models.WorkspaceAccessAuditEvent{
		WorkspaceID: workspaceID, SubjectUserID: userID, Action: ActionMemberRoleChanged,
		Role: models.WorkspaceRoleAdmin, Status: models.WorkspaceMemberStatusActive, CreatedAt: now,
	})
}

func pausedPeople(ctx context.Context, tx bun.Tx, workspaces map[string][]string) ([]PausedPerson, error) {
	if len(workspaces) == 0 {
		return nil, nil
	}
	ids := make([]string, 0, len(workspaces))
	for id := range workspaces {
		ids = append(ids, id)
	}
	var people []PausedPerson
	if err := tx.NewSelect().Model((*models.User)(nil)).Column("id", "email", "language").
		Where("id IN (?)", bun.List(ids)).Order("id ASC").Scan(ctx, &people); err != nil {
		return nil, fmt.Errorf("load paused people: %w", err)
	}
	for index := range people {
		people[index].Workspaces = workspaces[people[index].ID]
		slices.Sort(people[index].Workspaces)
	}
	return people, nil
}

// requireSeat refuses an invitation the plan has no seat for any more. The
// invitation already has one among those the team counts.
func requireSeat(ctx context.Context, tx bun.Tx, workspaceID string, seats entitlements.Decision) error {
	if seats.Unlimited {
		return nil
	}
	active, err := tx.NewSelect().Model((*models.WorkspaceMember)(nil)).
		Where("workspace_id = ? AND status = ?", workspaceID, models.WorkspaceMemberStatusActive).Count(ctx)
	if err != nil {
		return err
	}
	if active >= seats.Limit {
		return lifecycleError(ErrorPayment, "This workspace has no place for another person on its plan. Ask its administrator to choose a larger one, then open the invitation again.")
	}
	return nil
}
