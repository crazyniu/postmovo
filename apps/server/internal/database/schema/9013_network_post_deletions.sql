-- PostMovo: deleting a published post from its network. One row per
-- destination that someone asked PostMovo to delete; the post itself stays
-- in Sent, marked deleted.
CREATE TABLE network_post_deletions (
    rendition_id text PRIMARY KEY REFERENCES renditions(id) ON DELETE CASCADE,
    workspace_id text NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    publication_id text NOT NULL,
    state text NOT NULL CHECK (state IN ('deleting', 'deleted', 'failed')),
    job_id text NOT NULL,
    requested_by text NOT NULL DEFAULT '',
    error_code text NOT NULL DEFAULT '',
    error_message text NOT NULL DEFAULT '',
    deleted_at timestamp with time zone,
    created_at timestamp with time zone NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at timestamp with time zone NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX network_post_deletions_publication_idx ON network_post_deletions (publication_id);
