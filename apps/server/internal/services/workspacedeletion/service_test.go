package workspacedeletion

import (
	"database/sql"
	"testing"
	"time"

	"github.com/openpost/backend/internal/jobregistry"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/testdb"
	"github.com/stretchr/testify/require"
)

// Designs protect the media they use (ON DELETE RESTRICT). Deleting their
// Workspace must still remove the media, the designs and their revisions.
func TestDeleteWorkspaceDataRemovesDesignsThatProtectMedia(t *testing.T) {
	db := testdb.New(t)
	ctx := t.Context()
	for _, statement := range []string{
		`INSERT INTO users (id, email, password_hash) VALUES ('user-1', 'owner@example.com', 'x')`,
		`INSERT INTO organizations (id, name, created_by) VALUES ('org-1', 'Organization', 'user-1')`,
		`INSERT INTO workspaces (id, organization_id, name) VALUES ('ws-1', 'org-1', 'Workspace')`,
		`INSERT INTO media_attachments (id, workspace_id, file_path) VALUES ('media-1', 'ws-1', 'a.png')`,
		`INSERT INTO design_documents (id, workspace_id, created_by_id, title, width_px, height_px, cover_preview_media_id) VALUES ('design-1', 'ws-1', 'user-1', 'Design', 1, 1, 'media-1')`,
		`INSERT INTO design_pages (id, design_document_id, name, display_order) VALUES ('page-1', 'design-1', 'Page', 0)`,
		`INSERT INTO design_media_references (design_document_id, design_page_id, media_id) VALUES ('design-1', 'page-1', 'media-1')`,
		`INSERT INTO design_revisions (id, design_document_id, revision, kind, snapshot, created_by_id) VALUES ('revision-1', 'design-1', 1, 'manual', '{}', 'user-1')`,
		`INSERT INTO design_revision_media_references (revision_id, media_id) VALUES ('revision-1', 'media-1')`,
	} {
		_, err := db.ExecContext(ctx, statement)
		require.NoError(t, err, statement)
	}

	_, err := db.ExecContext(ctx, `DELETE FROM media_attachments WHERE id = 'media-1'`)
	require.Error(t, err, "a design still protects its media")

	tx, err := db.BeginTx(ctx, &sql.TxOptions{})
	require.NoError(t, err)
	require.NoError(t, DeleteWorkspaceData(ctx, tx, []string{"ws-1"}))
	require.NoError(t, tx.Commit())

	for _, table := range []string{"workspaces", "media_attachments", "design_documents", "design_pages", "design_revisions", "design_media_references", "design_revision_media_references"} {
		var count int
		require.NoError(t, db.QueryRowContext(ctx, "SELECT count(*) FROM "+table).Scan(&count))
		require.Zero(t, count, table)
	}
}

// A post scheduled for later is deleted with its Workspace. One that is being
// published, or is about to be, still holds the deletion back.
func TestPostsScheduledForLaterDoNotBlockDeletion(t *testing.T) {
	db := testdb.New(t)
	ctx := t.Context()
	now := time.Now().UTC()
	for _, statement := range []string{
		`INSERT INTO users (id, email, password_hash) VALUES ('user-1', 'owner@example.com', 'x')`,
		`INSERT INTO organizations (id, name, created_by) VALUES ('org-1', 'Organization', 'user-1')`,
		`INSERT INTO workspaces (id, organization_id, name) VALUES ('ws-1', 'org-1', 'Workspace')`,
	} {
		_, err := db.ExecContext(ctx, statement)
		require.NoError(t, err, statement)
	}
	job := &models.Job{ID: "job-1", ScopeID: "ws-1", Payload: `{"workspace_id":"ws-1"}`}
	for _, test := range []struct {
		name, kind, status string
		runAt              time.Time
		pending            int
	}{
		{"post for next week", jobregistry.TypePublishPublication, jobregistry.StatusPending, now.Add(7 * 24 * time.Hour), 0},
		{"account check before it", jobregistry.TypeScheduledAccountCheck, jobregistry.StatusPending, now.Add(6 * 24 * time.Hour), 0},
		{"post due in a moment", jobregistry.TypePublishPublication, jobregistry.StatusPending, now.Add(time.Minute), 1},
		{"post being published", jobregistry.TypePublishPublication, jobregistry.StatusProcessing, now.Add(time.Hour), 1},
		{"reply waiting for a retry", jobregistry.TypeEngagementAction, jobregistry.StatusPending, now.Add(time.Hour), 1},
	} {
		job.Type, job.Status, job.RunAt = test.kind, test.status, test.runAt
		_, err := db.NewInsert().Model(job).On("CONFLICT (id) DO UPDATE").
			Set("type = EXCLUDED.type, status = EXCLUDED.status, run_at = EXCLUDED.run_at").Exec(ctx)
		require.NoError(t, err, test.name)
		work, err := InspectPendingWorkWithReferences(ctx, db, []string{"ws-1"}, nil)
		require.NoError(t, err, test.name)
		require.Equal(t, test.pending, work.Jobs, test.name)
	}
}
