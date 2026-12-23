package identity

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/openpost/backend/internal/models"
	"github.com/uptrace/bun"
)

type AuditInput struct {
	OrganizationID string
	ProviderID     string
	ActorUserID    string
	SubjectUserID  string
	Action         string
	Detail         string
}

func (s *Service) ManagedUserState(ctx context.Context, userID string) (bool, string, error) {
	var rows []struct {
		Name string `bun:"name"`
	}
	err := s.db.NewSelect().
		TableExpr("organizations AS o").
		ColumnExpr("o.name").
		Join("JOIN organization_members AS om ON om.organization_id = o.id").
		Join("JOIN identity_providers AS ip ON ip.organization_id = o.id").
		Join("JOIN user_identities AS ui ON ui.provider_id = ip.id AND ui.user_id = om.user_id").
		Where("om.user_id = ?", userID).
		Order("o.name ASC").
		Scan(ctx, &rows)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return false, "", err
	}
	if len(rows) == 0 {
		return false, "", nil
	}
	return true, rows[0].Name, nil
}

func (s *Service) Audit(ctx context.Context, input AuditInput) error {
	return insertAudit(ctx, s.db, input, s.now())
}

type auditInserter interface {
	NewInsert() *bun.InsertQuery
}

func insertAudit(ctx context.Context, db auditInserter, input AuditInput, now time.Time) error {
	row := &models.IdentityAuditEvent{
		ID:             uuid.NewString(),
		OrganizationID: strings.TrimSpace(input.OrganizationID),
		ProviderID:     strings.TrimSpace(input.ProviderID),
		ActorUserID:    strings.TrimSpace(input.ActorUserID),
		SubjectUserID:  strings.TrimSpace(input.SubjectUserID),
		Action:         strings.TrimSpace(input.Action),
		Detail:         safeAuditDetail(input.Detail),
		CreatedAt:      now,
	}
	_, err := db.NewInsert().Model(row).Exec(ctx)
	return err
}

func (s *Service) ApplyBreakGlassEmails(ctx context.Context, emails []string) (int64, error) {
	normalized := make([]string, 0, len(emails))
	for _, email := range emails {
		email = strings.ToLower(strings.TrimSpace(email))
		if email != "" && !slicesContains(normalized, email) {
			normalized = append(normalized, email)
		}
	}
	var configured int64
	err := s.db.RunInTx(ctx, &sql.TxOptions{}, func(txCtx context.Context, tx bun.Tx) error {
		if _, err := tx.NewUpdate().
			Model((*models.User)(nil)).
			Set("is_break_glass = ?", false).
			Where("is_break_glass = ?", true).
			Exec(txCtx); err != nil {
			return err
		}
		if len(normalized) == 0 {
			return nil
		}
		result, err := tx.NewUpdate().
			Model((*models.User)(nil)).
			Set("is_break_glass = ?", true).
			Where("email IN (?)", bun.List(normalized)).
			Where("is_admin = ?", true).
			Where("password_hash IS NOT NULL AND password_hash != ''").
			Where("(totp_enabled_at IS NOT NULL OR passkey_enabled_at IS NOT NULL)").
			Exec(txCtx)
		if err != nil {
			return err
		}
		configured, err = result.RowsAffected()
		return err
	})
	return configured, err
}

func safeAuditDetail(value string) string {
	value = strings.TrimSpace(value)
	if len(value) > 240 {
		return value[:240]
	}
	return value
}
