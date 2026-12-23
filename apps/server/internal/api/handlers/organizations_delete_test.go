package handlers

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/auth"
	servicecrypto "github.com/openpost/backend/internal/services/crypto"
	"github.com/openpost/backend/internal/services/organizationdeletion"
	"github.com/openpost/backend/internal/services/workspaceteam"
	"github.com/openpost/backend/internal/testdb"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"
)

func organizationDeletionTestEncryptor() *servicecrypto.TokenEncryptor {
	return servicecrypto.NewTokenEncryptor("organization-delete-invitation-test")
}

func insertOrganizationDeletionFixture(t *testing.T, db *bun.DB) {
	t.Helper()
	now := time.Now().UTC()
	hash, err := auth.NewService("organization-delete-test").HashPassword("current-password-123")
	require.NoError(t, err)
	modelsToInsert := []any{
		&models.User{ID: "user-1", Email: "owner@example.com", PasswordHash: hash, CreatedAt: now},
		&models.User{ID: "user-2", Email: "member@example.com", CreatedAt: now},
		&models.Organization{ID: "org-1", Name: "PostMovo Studio", CreatedByID: "user-1", CreatedAt: now, UpdatedAt: now},
		&models.OrganizationMember{OrganizationID: "org-1", UserID: "user-1", Role: models.OrganizationRoleOwner, CreatedAt: now},
		&models.OrganizationMember{OrganizationID: "org-1", UserID: "user-2", Role: models.OrganizationRoleMember, CreatedAt: now},
		&models.Workspace{ID: "workspace-1", OrganizationID: "org-1", Name: "Editorial", Timezone: "UTC", CreatedAt: now},
		&models.Workspace{ID: "workspace-2", OrganizationID: "org-1", Name: "Launches", Timezone: "UTC", CreatedAt: now},
		&models.WorkspaceMember{WorkspaceID: "workspace-1", UserID: "user-1", Role: models.WorkspaceRoleAdmin},
		&models.WorkspaceMember{WorkspaceID: "workspace-2", UserID: "user-2", Role: models.WorkspaceRoleEditor},
	}
	for _, model := range modelsToInsert {
		_, err := db.NewInsert().Model(model).Exec(t.Context())
		require.NoError(t, err)
	}
}

func TestOrganizationDeletionRemovesWholeBoundary(t *testing.T) {
	t.Parallel()
	db := testdb.New(t)
	insertOrganizationDeletionFixture(t, db)
	_, err := db.NewInsert().Model(&models.MediaAttachment{ID: "media", WorkspaceID: "workspace-1", FilePath: "/uploads/media.jpg", MimeType: "image/jpeg", CreatedAt: time.Now().UTC()}).Exec(t.Context())
	require.NoError(t, err)
	_, err = db.ExecContext(t.Context(), `INSERT INTO organization_theme_assets
		(id, organization_id, kind, name, media_type, object_key, size_bytes, checksum_sha256, native_object_key, native_media_type, native_size_bytes, native_checksum_sha256, font_family, font_style, font_weight, license_acknowledged, created_by)
		VALUES ('theme-font', 'org-1', 'font', 'Theme font', 'font/woff2', 'theme-assets/org-1/theme-font.woff2', 20, 'source-hash', 'theme-assets/org-1/theme-font.ttf', 'font/ttf', 40, 'native-hash', 'Theme Font', 'normal', 400, TRUE, 'user-1')`)
	require.NoError(t, err)
	_, err = db.ExecContext(t.Context(), `INSERT INTO organization_theme_assets
		(id, organization_id, kind, name, media_type, object_key, size_bytes, width, height, checksum_sha256, created_by)
		VALUES ('corrupt-theme-art', 'org-1', 'illustration', 'Corrupt art', 'image/png', 'theme-assets/org-collision/private.png', 20, 10, 10, 'source-hash', 'user-1')`)
	require.NoError(t, err)
	_, err = db.ExecContext(t.Context(), `INSERT INTO app_branding_profiles
		(scope_id, organization_id, profile_json, updated_by, updated_at)
		VALUES ('organization:org-1', 'org-1', '{"name":"Acme","logo":{"id":"5f0c7c4e-8f0b-4f6e-9a57-0d6b9f3f7a11"}}', 'user-1', CURRENT_TIMESTAMP)`)
	require.NoError(t, err)
	_, err = db.ExecContext(t.Context(), `INSERT INTO organization_themes
		(id, organization_id, name, normalized_name, latest_published_revision, created_by)
		VALUES ('linked-theme', 'org-1', 'Linked theme', 'linked theme', 1, 'user-1')`)
	require.NoError(t, err)
	_, err = db.ExecContext(t.Context(), `INSERT INTO organization_theme_drafts
		(theme_id, organization_id, revision, name, manifest_json, updated_by)
		VALUES ('linked-theme', 'org-1', 1, 'Linked theme', '{}', 'user-1')`)
	require.NoError(t, err)
	_, err = db.ExecContext(t.Context(), `INSERT INTO organization_theme_revisions
		(theme_id, organization_id, revision, name, manifest_json, published_by)
		VALUES ('linked-theme', 'org-1', 1, 'Linked theme', '{}', 'user-1')`)
	require.NoError(t, err)
	_, err = db.ExecContext(t.Context(), `INSERT INTO organization_theme_draft_assets (theme_id, asset_id) VALUES ('linked-theme', 'theme-font')`)
	require.NoError(t, err)
	_, err = db.ExecContext(t.Context(), `INSERT INTO organization_theme_revision_assets (theme_id, revision, asset_id) VALUES ('linked-theme', 1, 'theme-font')`)
	require.NoError(t, err)
	_, err = db.ExecContext(t.Context(), `INSERT INTO organization_theme_settings
		(organization_id, default_reference_kind, default_reference_id, default_reference_version, updated_by)
		VALUES ('org-1', 'custom', 'linked-theme', 1, 'user-1')`)
	require.NoError(t, err)
	_, err = db.ExecContext(t.Context(), `INSERT INTO workspace_theme_assignments
		(workspace_id, organization_id, reference_kind, reference_id, reference_version, updated_by)
		VALUES ('workspace-1', 'org-1', 'custom', 'linked-theme', 1, 'user-1')`)
	require.NoError(t, err)
	_, err = db.NewInsert().Model(&models.SocialAccount{ID: "account", WorkspaceID: "workspace-1", Slug: "x-owner", Platform: "x", AccountID: "remote", AccountUsername: "owner", AccessTokenEnc: []byte("encrypted"), CreatedAt: time.Now().UTC()}).Exec(t.Context())
	require.NoError(t, err)
	_, err = db.NewInsert().Model(&models.ProviderWriteAttempt{ID: "write", OperationID: "operation", AttemptNumber: 1, WorkspaceID: "workspace-1", SocialAccountID: "account", TargetKey: "x", Provider: "x", Operation: "publish", PayloadFingerprint: "sha256:test", Status: "accepted", SubmissionState: "accepted", RetrySafety: "never"}).Exec(t.Context())
	require.NoError(t, err)
	_, err = db.NewInsert().Model(&models.APIToken{ID: "token", UserID: "user-1", Name: "Automation", TokenHash: "hash", TokenPrefix: "prefix", Scope: "cli:full", OrganizationID: "org-1", CreatedAt: time.Now().UTC()}).Exec(t.Context())
	require.NoError(t, err)
	const legacyToken = "op_inv_legacy-token"
	_, err = db.NewInsert().Model(&models.WorkspaceInvitation{ID: "invitation", WorkspaceID: "workspace-1", Email: "invitee@example.com", Role: "editor", InvitedByUserID: "user-1", TokenHash: workspaceteam.HashInvitationToken(legacyToken), ExpiresAt: time.Now().Add(time.Hour), EmailDeliveryJobID: "invitation-email-job", CreatedAt: time.Now().UTC()}).Exec(t.Context())
	require.NoError(t, err)
	_, err = db.NewInsert().Model(&models.Job{ID: "invitation-email-job", Type: "notification_email", Payload: `{"recipient":"invitee@example.com","workspace_name":"Editorial"}`, Status: "failed", RunAt: time.Now().UTC(), MaxAttempts: 5}).Exec(t.Context())
	require.NoError(t, err)
	_, err = db.NewInsert().Model(&models.Job{ID: "historical-invitation-email-job", Type: "notification_email", Payload: `{"recipient":"invitee@example.com"}`, Status: "failed", RunAt: time.Now().UTC(), MaxAttempts: 5}).Exec(t.Context())
	require.NoError(t, err)
	legacyJobID := uuid.NewSHA1(uuid.NameSpaceOID, []byte("workspace-invitation\x00invitation:"+workspaceteam.HashInvitationToken(legacyToken))).String()
	legacyAcceptURL, err := organizationDeletionTestEncryptor().Encrypt("https://openpost.test/invite?token=" + legacyToken)
	require.NoError(t, err)
	legacyPayload, err := json.Marshal(map[string]any{"delivery_id": legacyJobID, "recipient": "invitee@example.com", "workspace_name": "Editorial", "accept_url_encrypted": legacyAcceptURL})
	require.NoError(t, err)
	_, err = db.NewInsert().Model(&models.Job{ID: legacyJobID, Type: "notification_email", Payload: string(legacyPayload), Status: "failed", RunAt: time.Now().UTC(), MaxAttempts: 5}).Exec(t.Context())
	require.NoError(t, err)
	_, err = db.NewInsert().Model(&models.Organization{ID: "org-collision", Name: "Other Studio", CreatedByID: "user-2", CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()}).Exec(t.Context())
	require.NoError(t, err)
	_, err = db.NewInsert().Model(&models.Workspace{ID: "workspace-collision", OrganizationID: "org-collision", Name: "Editorial", Timezone: "UTC", CreatedAt: time.Now().UTC()}).Exec(t.Context())
	require.NoError(t, err)
	const collisionToken = "op_inv_other-organization"
	_, err = db.NewInsert().Model(&models.WorkspaceInvitation{ID: "invitation-collision", WorkspaceID: "workspace-collision", Email: "invitee@example.com", Role: "editor", InvitedByUserID: "user-2", TokenHash: workspaceteam.HashInvitationToken(collisionToken), ExpiresAt: time.Now().Add(time.Hour), CreatedAt: time.Now().UTC()}).Exec(t.Context())
	require.NoError(t, err)
	collisionJobID := uuid.NewSHA1(uuid.NameSpaceOID, []byte("workspace-invitation\x00invitation-collision:"+workspaceteam.HashInvitationToken(collisionToken))).String()
	collisionAcceptURL, err := organizationDeletionTestEncryptor().Encrypt("https://openpost.test/invite?token=" + collisionToken)
	require.NoError(t, err)
	collisionPayload, err := json.Marshal(map[string]any{"delivery_id": collisionJobID, "recipient": "invitee@example.com", "workspace_name": "Editorial", "accept_url_encrypted": collisionAcceptURL})
	require.NoError(t, err)
	_, err = db.NewInsert().Model(&models.Job{ID: collisionJobID, Type: "notification_email", Payload: string(collisionPayload), Status: "failed", RunAt: time.Now().UTC(), MaxAttempts: 5}).Exec(t.Context())
	require.NoError(t, err)
	_, err = db.NewUpdate().Model((*models.Workspace)(nil)).Set("name = ?", "Renamed after invitation").Where("id = ?", "workspace-1").Exec(t.Context())
	require.NoError(t, err)
	_, err = db.NewInsert().Model(&models.WorkspaceInvitationDeliveryEvent{EventID: "historical-delivery-event", InvitationID: "invitation", DeliveryID: "historical-invitation-email-job", Outcome: "delivered", OccurredAt: time.Now().UTC(), CreatedAt: time.Now().UTC()}).Exec(t.Context())
	require.NoError(t, err)
	for _, model := range []any{
		&models.Publication{ID: "publication", WorkspaceID: "workspace-1", CreatedByID: "user-1", Title: "Draft", ContentProfile: models.ContentProfileShortText, Status: models.PublicationStatusDraft, Revision: 1, MetadataJSON: "{}", ReleasePlanJSON: "{}"},
		&models.PublicationSegment{ID: "publication-segment", PublicationID: "publication", Body: "Draft", SettingsJSON: "{}"},
		&models.PublicationSegmentMedia{SegmentID: "publication-segment", MediaID: "media", Role: "attachment", SettingsJSON: "{}"},
		&models.Rendition{ID: "rendition", PublicationID: "publication", SocialAccountID: "account", TargetKey: "x", Platform: "x", Profile: models.ContentProfileShortText, SettingsJSON: "{}", Status: models.RenditionStatusDraft},
		&models.RenditionSegment{ID: "rendition-segment", RenditionID: "rendition", PublicationSegmentID: "publication-segment", SourceOverridesJSON: "[]", SettingsJSON: "{}"},
		&models.MediaTag{ID: "media-tag", WorkspaceID: "workspace-1", Name: "Launch", NormalizedName: "launch"},
		&models.MediaTagAssignment{MediaID: "media", TagID: "media-tag"},
	} {
		_, err = db.NewInsert().Model(model).Exec(t.Context())
		require.NoError(t, err)
	}
	require.NoError(t, db.RunInTx(t.Context(), nil, func(ctx context.Context, tx bun.Tx) error {
		_, _, err := organizationdeletion.DeleteOrganizationInTx(ctx, tx, "org-1", organizationDeletionTestEncryptor())
		return err
	}))
	require.Zero(t, countRows[models.Organization](t, db, "id = ?", "org-1"))
	require.Zero(t, countRows[models.Workspace](t, db, "organization_id = ?", "org-1"))
	require.Zero(t, countRows[models.OrganizationMember](t, db, "organization_id = ?", "org-1"))
	require.Zero(t, countRows[models.MediaAttachment](t, db, "id = ?", "media"))
	require.Zero(t, countRows[models.ProviderWriteAttempt](t, db, "id = ?", "write"))
	require.Zero(t, countRows[models.APIToken](t, db, "id = ?", "token"))
	for _, table := range []string{
		"organization_theme_draft_assets", "organization_theme_revision_assets", "organization_theme_drafts",
		"organization_theme_revisions", "organization_theme_assets", "workspace_theme_assignments",
		"organization_theme_settings", "organization_themes",
	} {
		var count int
		require.NoError(t, db.NewRaw("SELECT COUNT(*) FROM "+table).Scan(t.Context(), &count))
		require.Zero(t, count, table)
	}
	require.Zero(t, countRows[models.Job](t, db, "id = ?", "invitation-email-job"))
	require.Zero(t, countRows[models.Job](t, db, "id = ?", "historical-invitation-email-job"))
	require.Zero(t, countRows[models.Job](t, db, "id = ?", legacyJobID))
	require.Equal(t, 1, countRows[models.Job](t, db, "id = ?", collisionJobID))
	require.Zero(t, countRows[models.WorkspaceInvitationDeliveryEvent](t, db, "event_id = ?", "historical-delivery-event"))
	var storageJobs []models.Job
	require.NoError(t, db.NewSelect().Model(&storageJobs).Where("type = ?", "storage_delete").Scan(t.Context()))
	var cleanupPayloads string
	for _, job := range storageJobs {
		cleanupPayloads += job.Payload
	}
	require.Contains(t, cleanupPayloads, "theme-assets/org-1/theme-font.woff2")
	require.Contains(t, cleanupPayloads, "theme-assets/org-1/theme-font.ttf")
	require.Contains(t, cleanupPayloads, "app-branding/org-1/5f0c7c4e-8f0b-4f6e-9a57-0d6b9f3f7a11.png")
	require.NotContains(t, cleanupPayloads, "theme-assets/org-collision/private.png", "corrupt metadata must not delete another Organization's blob")
	requireNoReferences(t, db, []string{
		"org-1", "workspace-1", "workspace-2", "media", "account", "write", "token", "invitation", "linked-theme", "theme-font",
		"publication", "publication-segment", "rendition", "rendition-segment", "media-tag",
	})
}
