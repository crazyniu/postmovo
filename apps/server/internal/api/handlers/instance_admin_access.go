package handlers

import (
	"context"

	"github.com/danielgtaylor/huma/v2"
	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/api/middleware"
	"github.com/openpost/backend/internal/models"
)

// requireUnscopedInstanceAdmin lets an instance admin try a network before its
// public release; everyone else is refused.
func requireUnscopedInstanceAdmin(ctx context.Context, db *bun.DB) error {
	userID := middleware.GetUserID(ctx)
	if userID == "" {
		return huma.Error401Unauthorized("unauthorized")
	}
	if middleware.GetWorkspaceID(ctx) != "" {
		return huma.Error403Forbidden("instance admin API requires unscoped credentials")
	}

	var isAdmin bool
	if err := db.NewSelect().
		Model((*models.User)(nil)).
		Column("is_admin").
		Where("id = ?", userID).
		Scan(ctx, &isAdmin); err != nil {
		return huma.Error500InternalServerError("failed to load user")
	}
	if !isAdmin {
		return huma.Error403Forbidden("instance admin role required")
	}
	return nil
}
