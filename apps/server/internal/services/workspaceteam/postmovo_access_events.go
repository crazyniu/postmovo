package workspaceteam

import (
	"context"
	"fmt"

	"github.com/openpost/backend/internal/models"
)

// AccessEvent is one stored change to who may do what in a workspace, with the
// names its people have today. A name is empty once the account is gone.
type AccessEvent struct {
	models.WorkspaceAccessAuditEvent
	ActorName   string `bun:"actor_name"`
	SubjectName string `bun:"subject_name"`
}

// AccessEvents reads the changes newest first; before is the ID of the last
// one already read. The caller has checked that the reader is an admin.
func (s *Service) AccessEvents(ctx context.Context, workspaceID, before string, limit int64) (events []AccessEvent, more bool, err error) {
	query := s.db.NewSelect().Model(&events).
		ModelTableExpr("workspace_access_audit_events AS event").
		ColumnExpr("event.*").
		ColumnExpr("COALESCE(NULLIF(actor.display_name, ''), actor.email, '') AS actor_name").
		ColumnExpr("COALESCE(NULLIF(subject.display_name, ''), subject.email, '') AS subject_name").
		Join("LEFT JOIN users AS actor ON actor.id = event.actor_user_id").
		Join("LEFT JOIN users AS subject ON subject.id = event.subject_user_id").
		Where("event.workspace_id = ?", workspaceID)
	if before != "" {
		query = query.Where(`(event.created_at, event.id) < (SELECT created_at, id FROM workspace_access_audit_events WHERE id = ? AND workspace_id = ?)`, before, workspaceID)
	}
	if err := query.OrderExpr("event.created_at DESC, event.id DESC").Limit(limit + 1).Scan(ctx); err != nil {
		return nil, false, fmt.Errorf("list workspace access events: %w", err)
	}
	if int64(len(events)) > limit {
		return events[:limit], true, nil
	}
	return events, false, nil
}
