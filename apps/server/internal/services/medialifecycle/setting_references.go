package medialifecycle

import (
	"sort"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/pgdialect"
	"github.com/uptrace/bun/schema"
)

// settingMediaPaths finds the keys of settingMediaKeys at any depth.
var settingMediaPaths = func() []string {
	paths := make([]string, 0, len(settingMediaKeys))
	for key := range settingMediaKeys {
		paths = append(paths, "lax $.**."+key)
	}
	sort.Strings(paths)
	return paths
}()

// SettingReferences is a query for the files that the posts of a workspace name
// in their settings, such as a cover: rows of media_id and publication_id.
// Attached files are in the media tables instead.
func SettingReferences(workspaceID string) schema.QueryWithArgs {
	return bun.SafeQuery(`
		SELECT btrim(named.value #>> '{}') AS media_id, setting.publication_id
		FROM (
			SELECT publication_id, settings_json FROM renditions
			UNION ALL
			SELECT publication_id, settings_json FROM publication_segments
			UNION ALL
			SELECT rendition.publication_id, segment.settings_json
			FROM rendition_segments segment
			JOIN renditions rendition ON rendition.id = segment.rendition_id
			UNION ALL
			SELECT segment.publication_id, attached.settings_json
			FROM publication_segment_media attached
			JOIN publication_segments segment ON segment.id = attached.segment_id
			UNION ALL
			SELECT rendition.publication_id, attached.settings_json
			FROM rendition_segment_media attached
			JOIN rendition_segments segment ON segment.id = attached.rendition_segment_id
			JOIN renditions rendition ON rendition.id = segment.rendition_id
		) AS setting
		JOIN publications publication ON publication.id = setting.publication_id
		CROSS JOIN unnest(?1::jsonpath[]) AS path
		CROSS JOIN LATERAL jsonb_path_query(setting.settings_json, path) AS named(value)
		WHERE publication.workspace_id = ?0 AND jsonb_typeof(named.value) = 'string'`,
		workspaceID, pgdialect.Array(settingMediaPaths))
}
