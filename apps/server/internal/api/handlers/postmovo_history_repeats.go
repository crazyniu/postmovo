package handlers

import (
	"github.com/openpost/backend/internal/services/lifecycle"
	"github.com/uptrace/bun"
)

// PostMovo fork: post history shows a recovered delivery once.
//
// When a worker stops mid-delivery, the job runs again and finds the earlier
// upload instead of sending the media twice, yet it records the start of the
// upload and of the provider delivery again. A publish also records one event
// per segment and one for the destination as a whole. Both read as a second
// upload and a second publish (#18, #23). The query leaves those repeats out,
// so pages and cursors still count only the events people see:
//
//   - an upload or delivery start that repeats an earlier one for the same
//     segment and media, with no failure or retry in between;
//   - the destination's own "published" event when its segments recorded theirs.
func postmovoHideRepeatedLifecycleEvents(query *bun.SelectQuery) *bun.SelectQuery {
	return query.
		Where(`NOT (
			?TableAlias.type IN (?, ?) AND EXISTS (
				SELECT 1 FROM publication_lifecycle_events earlier
				WHERE earlier.publication_id = ?TableAlias.publication_id
					AND earlier.rendition_id = ?TableAlias.rendition_id
					AND earlier.type = ?TableAlias.type
					AND earlier.created_at < ?TableAlias.created_at
					AND COALESCE(earlier.metadata_json::jsonb ->> 'segment_id', '') = COALESCE(?TableAlias.metadata_json::jsonb ->> 'segment_id', '')
					AND COALESCE(earlier.metadata_json::jsonb ->> 'media_id', '') = COALESCE(?TableAlias.metadata_json::jsonb ->> 'media_id', '')
					AND NOT EXISTS (
						SELECT 1 FROM publication_lifecycle_events retry
						WHERE retry.publication_id = ?TableAlias.publication_id
							AND retry.rendition_id = ?TableAlias.rendition_id
							AND retry.type IN (?, ?)
							AND retry.created_at > earlier.created_at
							AND retry.created_at < ?TableAlias.created_at
					)
			)
		)`,
			lifecycle.EventUploadStarted, lifecycle.EventProviderProcessing,
			lifecycle.EventFailed, lifecycle.EventRetried,
		).
		Where(`NOT (
			?TableAlias.type = ? AND ?TableAlias.metadata_json::jsonb ->> 'segment_id' IS NULL AND EXISTS (
				SELECT 1 FROM publication_lifecycle_events segment
				WHERE segment.publication_id = ?TableAlias.publication_id
					AND segment.rendition_id = ?TableAlias.rendition_id
					AND segment.type = ?TableAlias.type
					AND segment.metadata_json::jsonb ->> 'segment_id' IS NOT NULL
			)
		)`, lifecycle.EventPublished)
}
