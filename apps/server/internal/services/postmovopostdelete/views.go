package postmovopostdelete

import (
	"context"
	"fmt"
	"time"

	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/platform"
)

// View is what a post read shows about deleting one published destination.
type View struct {
	State        string
	At           time.Time
	ErrorCode    string
	ErrorMessage string
	Support      platform.PostDeleteSupport
}

type viewRow struct {
	RenditionID        string    `bun:"rendition_id"`
	Platform           string    `bun:"platform"`
	CapabilityState    string    `bun:"capability_state_json"`
	ConnectionID       string    `bun:"publishing_connection_id"`
	AccountScopes      string    `bun:"account_scopes"`
	GrantScopes        string    `bun:"grant_scopes"`
	DeletionState      string    `bun:"deletion_state"`
	DeletionRunning    bool      `bun:"deletion_running"`
	DeletionError      string    `bun:"deletion_error_code"`
	DeletionMessage    string    `bun:"deletion_error_message"`
	DeletedAt          time.Time `bun:"deleted_at"`
	DeletionUpdatedAt  time.Time `bun:"deletion_updated_at"`
	AnalyticsStatus    string    `bun:"analytics_status"`
	AnalyticsUpdatedAt time.Time `bun:"analytics_updated_at"`
}

// LoadViews reads the deletion view of every published destination of the
// given publications from stored state, without provider calls.
func LoadViews(ctx context.Context, db bun.IDB, publicationIDs []string) (map[string]View, error) {
	views := map[string]View{}
	if len(publicationIDs) == 0 {
		return views, nil
	}
	var rows []viewRow
	err := db.NewSelect().
		TableExpr("renditions AS r").
		Join("JOIN social_accounts AS sa ON sa.id = r.social_account_id").
		Join("LEFT JOIN oauth_grants AS g ON g.id = sa.oauth_grant_id AND sa.oauth_grant_id <> ''").
		Join("LEFT JOIN network_post_deletions AS d ON d.rendition_id = r.id").
		Join("LEFT JOIN analytics_sync_states AS st ON st.id = 'rendition:' || r.id").
		ColumnExpr("r.id AS rendition_id, sa.platform, sa.capability_state_json").
		ColumnExpr("COALESCE(sa.publishing_connection_id, '') AS publishing_connection_id").
		ColumnExpr("sa.granted_scopes AS account_scopes, COALESCE(g.granted_scopes, '') AS grant_scopes").
		ColumnExpr("EXISTS (SELECT 1 FROM jobs AS j WHERE j.id = d.job_id AND j.status IN (?)) AS deletion_running", bun.List(runningJobStatuses)).
		ColumnExpr("COALESCE(d.state, '') AS deletion_state, COALESCE(d.error_code, '') AS deletion_error_code").
		ColumnExpr("COALESCE(d.error_message, '') AS deletion_error_message, d.deleted_at, d.updated_at AS deletion_updated_at").
		ColumnExpr("COALESCE(st.status, '') AS analytics_status, st.updated_at AS analytics_updated_at").
		Where("r.publication_id IN (?)", bun.List(publicationIDs)).
		Where("r.status = ?", models.RenditionStatusPublished).
		Where("COALESCE(r.external_id, '') <> ''").
		Scan(ctx, &rows)
	if err != nil {
		return nil, fmt.Errorf("load network deletion views: %w", err)
	}
	for _, row := range rows {
		scopes := row.AccountScopes
		if row.GrantScopes != "" {
			scopes = row.GrantScopes
		}
		view := View{
			Support: platform.PostDeleteSupportFor(row.Platform, row.CapabilityState, row.ConnectionID, scopes),
		}
		switch {
		case row.DeletionState == StateDeleted:
			view.State, view.At = StateDeleted, row.DeletedAt
		case row.DeletionState == StateDeleting && row.DeletionRunning:
			view.State, view.At = StateDeleting, row.DeletionUpdatedAt
		case row.AnalyticsStatus == string(platform.AnalyticsStatusNotFound):
			view.State, view.At = StateGone, row.AnalyticsUpdatedAt
		case row.DeletionState == StateFailed:
			view.State, view.At = StateFailed, row.DeletionUpdatedAt
			view.ErrorCode, view.ErrorMessage = row.DeletionError, row.DeletionMessage
		case row.DeletionState == StateDeleting:
			// Its job ended without recording an outcome.
			view.State, view.At = StateFailed, row.DeletionUpdatedAt
			view.ErrorCode, view.ErrorMessage = codeOutcomeUnknown, outcomeUnknownMessage(networkName(row.Platform))
		}
		views[row.RenditionID] = view
	}
	return views, nil
}
