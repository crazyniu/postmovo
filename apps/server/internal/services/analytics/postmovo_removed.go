package analytics

// PostMovo fork: a post deleted from its network through PostMovo leaves
// Insights the way a post the network stopped returning does.

import (
	"context"
	"fmt"
	"time"

	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/platform"
)

// MarkRenditionRemoved records a published destination as gone from its
// network: content lists leave it out and collection stops. Collected
// metrics stay for daily trends.
func MarkRenditionRemoved(ctx context.Context, db bun.IDB, renditionID string, account models.SocialAccount, at time.Time, code, message string) error {
	at = at.UTC()
	state := &models.AnalyticsSyncState{
		ID: stateID(subjectRendition, renditionID), WorkspaceID: account.WorkspaceID,
		SubjectType: subjectRendition, SubjectID: renditionID,
		SocialAccountID: account.ID, Platform: account.Platform,
		Status: string(platform.AnalyticsStatusNotFound), ErrorCode: code, ErrorMessage: message,
		MetricsJSON: "{}", MetricMetadataJSON: "{}",
		LastAttemptedAt: at, CreatedAt: at, UpdatedAt: at,
	}
	if _, err := db.NewInsert().Model(state).
		On("CONFLICT (id) DO UPDATE").
		Set("status = EXCLUDED.status, error_code = EXCLUDED.error_code, error_message = EXCLUDED.error_message").
		Set("next_sync_at = NULL, updated_at = EXCLUDED.updated_at").
		Exec(ctx); err != nil {
		return fmt.Errorf("mark analytics rendition removed: %w", err)
	}
	return nil
}
