-- PostMovo: Buffer's "Pause queue". A paused channel's scheduled posts wait
-- until the queue resumes; Share now still goes out.
CREATE TABLE channel_queue_pauses (
    social_account_id text PRIMARY KEY REFERENCES social_accounts(id) ON DELETE CASCADE,
    workspace_id text NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    paused_by_id text NOT NULL DEFAULT '',
    paused_at timestamp with time zone NOT NULL DEFAULT now()
);

CREATE INDEX channel_queue_pauses_workspace_idx ON channel_queue_pauses (workspace_id);
