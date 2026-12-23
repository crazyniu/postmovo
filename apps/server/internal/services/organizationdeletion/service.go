// Package organizationdeletion removes an Organization with everything in it when
// its owner deletes their account.
package organizationdeletion

import (
	"context"
	"database/sql"
	"errors"
	"path"
	"strings"

	"github.com/google/uuid"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/organizationguard"
	"github.com/openpost/backend/internal/services/workspacedeletion"
	"github.com/uptrace/bun"
)

// DeleteOrganizationInTx locks organizationID, inventories its current
// Workspaces under the lock, and removes the Organization and its Workspaces
// inside an existing transaction. It returns the collected object keys and
// enqueued storage-cleanup job IDs so callers can attempt immediate blob
// deletion after commit.
func DeleteOrganizationInTx(
	ctx context.Context,
	tx bun.Tx,
	organizationID string,
	decryptors ...workspacedeletion.AcceptURLDecryptor,
) ([]string, []string, error) {
	if err := organizationguard.LockOrganization(ctx, tx, organizationID); err != nil {
		return nil, nil, err
	}
	var workspaces []models.Workspace
	if err := tx.NewSelect().Model(&workspaces).Column("id").Where("organization_id = ?", organizationID).Scan(ctx); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, nil, err
	}
	ids := make([]string, 0, len(workspaces))
	for _, workspace := range workspaces {
		ids = append(ids, workspace.ID)
	}
	keys, jobIDs, err := prepareBoundaryDeletion(ctx, tx, organizationID, ids)
	if err != nil {
		return nil, nil, err
	}
	if len(ids) > 0 {
		if err := workspacedeletion.DeleteWorkspaceData(ctx, tx, ids, decryptors...); err != nil {
			return nil, nil, err
		}
	}
	if err := deleteOrganizationData(ctx, tx, organizationID); err != nil {
		return nil, nil, err
	}
	if _, err := tx.NewDelete().Model((*models.Organization)(nil)).Where("id = ?", organizationID).Exec(ctx); err != nil {
		return nil, nil, err
	}
	return keys, jobIDs, nil
}

// prepareBoundaryDeletion inventories workspace media, branding, and theme
// asset object keys for organizationID and enqueues durable storage cleanup
// jobs inside tx.
func prepareBoundaryDeletion(ctx context.Context, tx bun.Tx, organizationID string, workspaceIDs []string) ([]string, []string, error) {
	keys, err := workspacedeletion.StoredObjectKeys(ctx, tx, workspaceIDs)
	if err != nil {
		return nil, nil, err
	}
	brandingKeys, err := storedBrandingKeys(ctx, tx, organizationID)
	if err != nil {
		return nil, nil, err
	}
	keys = append(keys, brandingKeys...)
	var themeAssets []struct {
		ObjectKey       string `bun:"object_key"`
		NativeObjectKey string `bun:"native_object_key"`
	}
	if err := tx.NewSelect().Table("organization_theme_assets").
		Column("object_key", "native_object_key").
		Where("organization_id = ?", organizationID).
		Scan(ctx, &themeAssets); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, nil, err
	}
	for _, asset := range themeAssets {
		for _, key := range []string{asset.ObjectKey, asset.NativeObjectKey} {
			if validThemeCleanupObjectKey(organizationID, key) {
				keys = append(keys, key)
			}
		}
	}
	jobIDs, err := workspacedeletion.EnqueueStorageCleanup(ctx, tx, keys)
	if err != nil {
		return nil, nil, err
	}
	return keys, jobIDs, nil
}

// storedBrandingKeys names the logo files an organization uploaded while it
// could set its own app branding.
func storedBrandingKeys(ctx context.Context, tx bun.Tx, organizationID string) ([]string, error) {
	var logoIDs []string
	if err := tx.NewSelect().Table("app_branding_profiles").
		ColumnExpr("profile_json -> 'logo' ->> 'id'").
		Where("organization_id = ?", organizationID).
		Where("profile_json -> 'logo' ->> 'id' IS NOT NULL").
		Scan(ctx, &logoIDs); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	keys := make([]string, 0, len(logoIDs))
	for _, id := range logoIDs {
		if _, err := uuid.Parse(id); err == nil {
			keys = append(keys, path.Join("app-branding", organizationID, id+".png"))
		}
	}
	return keys, nil
}

func validThemeCleanupObjectKey(organizationID, objectKey string) bool {
	objectKey = strings.TrimSpace(objectKey)
	prefix := path.Join("theme-assets", strings.TrimSpace(organizationID)) + "/"
	return len(objectKey) > len(prefix) && path.Clean(objectKey) == objectKey && strings.HasPrefix(objectKey, prefix)
}

// deleteOrganizationData removes what the Organization's foreign keys do not:
// jobs that name it, and theme asset links that protect their assets (ON
// DELETE RESTRICT). Credentials and CLI sessions scoped to its Workspaces
// cascade with them.
func deleteOrganizationData(ctx context.Context, tx bun.Tx, organizationID string) error {
	if err := workspacedeletion.DeleteJobsReferencing(ctx, tx, []string{organizationID}); err != nil {
		return err
	}
	for _, statement := range []string{
		`DELETE FROM organization_theme_draft_assets WHERE theme_id IN (SELECT id FROM organization_themes WHERE organization_id = ?0)`,
		`DELETE FROM organization_theme_revision_assets WHERE theme_id IN (SELECT id FROM organization_themes WHERE organization_id = ?0)`,
	} {
		if _, err := tx.NewRaw(statement, organizationID).Exec(ctx); err != nil {
			return err
		}
	}
	return nil
}
