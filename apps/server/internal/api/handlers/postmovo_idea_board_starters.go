package handlers

import (
	"context"
	"database/sql"

	"github.com/google/uuid"
	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/models"
)

// ideaBoardStarters are the columns a workspace's board opens with, as
// Buffer's. People rename, reorder and delete them like any other column.
var ideaBoardStarters = []string{"To Do", "In Progress", "Done"}

// seedIdeaBoard gives a workspace its starter columns the first time its
// board is read. The marker row keeps deleted columns from coming back, and a
// board that already has columns keeps only those.
func (h *IdeaBoardHandler) seedIdeaBoard(ctx context.Context, workspaceID string) error {
	seeded, err := h.db.NewSelect().Table("idea_board_starters").Where("workspace_id = ?", workspaceID).Exists(ctx)
	if err != nil || seeded {
		return err
	}
	return h.db.RunInTx(ctx, &sql.TxOptions{}, func(ctx context.Context, tx bun.Tx) error {
		// A concurrent first read waits here, then finds the marker taken.
		marked, err := tx.NewRaw("INSERT INTO idea_board_starters (workspace_id) VALUES (?) ON CONFLICT DO NOTHING", workspaceID).Exec(ctx)
		if err != nil {
			return err
		}
		if rows, err := marked.RowsAffected(); err != nil || rows == 0 {
			return err
		}
		hasColumns, err := tx.NewSelect().Model((*models.IdeaGroup)(nil)).Where("workspace_id = ?", workspaceID).Exists(ctx)
		if err != nil || hasColumns {
			return err
		}
		groups := make([]models.IdeaGroup, len(ideaBoardStarters))
		for position, name := range ideaBoardStarters {
			groups[position] = models.IdeaGroup{ID: uuid.NewString(), WorkspaceID: workspaceID, Name: name, Position: position}
		}
		_, err = tx.NewInsert().Model(&groups).Exec(ctx)
		return err
	})
}
