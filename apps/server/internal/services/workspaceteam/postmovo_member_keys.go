package workspaceteam

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/models"
)

// MemberKey is an API key that reaches a workspace, and whose it is.
type MemberKey struct {
	models.APIToken
	OwnerName  string `bun:"owner_name"`
	OwnerEmail string `bun:"owner_email"`
}

// MemberKeys lists the keys the workspace's members made that work in it: the
// ones bound to it and the ones for all of a person's workspaces. Sign-ins of
// apps and assistants are not among them.
func (s *Service) MemberKeys(ctx context.Context, workspaceID string) ([]MemberKey, error) {
	keys := []MemberKey{}
	err := s.db.NewSelect().Model(&keys).
		ModelTableExpr("api_tokens AS key").
		ColumnExpr("key.*").
		ColumnExpr("COALESCE(NULLIF(person.display_name, ''), person.email) AS owner_name, person.email AS owner_email").
		Join("JOIN workspace_members AS member ON member.user_id = key.user_id AND member.workspace_id = ?", workspaceID).
		Join("JOIN users AS person ON person.id = key.user_id").
		Where("key.client_id = '' AND key.scope NOT LIKE 'mcp:%'").
		Where("COALESCE(key.workspace_id, '') IN ('', ?)", workspaceID).
		OrderExpr("key.created_at DESC, key.id").
		Scan(ctx)
	if err != nil {
		return nil, fmt.Errorf("list the members' API keys: %w", err)
	}
	return keys, nil
}

// RevokeMemberKey ends a key that works in this workspace only. One for all of
// a person's workspaces is theirs to end: it reaches places the admin does not run.
func (s *Service) RevokeMemberKey(ctx context.Context, workspaceID, keyID, actorUserID string) error {
	return s.db.RunInTx(ctx, &sql.TxOptions{}, func(txCtx context.Context, tx bun.Tx) error {
		if err := s.lockWorkspaceAndRequireAdmin(txCtx, tx, workspaceID, actorUserID); err != nil {
			return err
		}
		now := s.now()
		var ownerID string
		err := tx.NewUpdate().Model((*models.APIToken)(nil)).Set("revoked_at = ?", now).
			Where("id = ? AND workspace_id = ? AND client_id = '' AND revoked_at IS NULL", keyID, workspaceID).
			Returning("user_id").Scan(txCtx, &ownerID)
		if errors.Is(err, sql.ErrNoRows) {
			return lifecycleError(ErrorNotFound, "API key not found")
		}
		if err != nil {
			return err
		}
		email, err := memberEmail(txCtx, tx, ownerID)
		if err != nil {
			return err
		}
		return insertAudit(txCtx, tx, models.WorkspaceAccessAuditEvent{
			WorkspaceID: workspaceID, ActorUserID: actorUserID, SubjectUserID: ownerID,
			SubjectEmail: email, Action: ActionAPIKeyRevoked, CreatedAt: now,
		})
	})
}
