-- PostMovo: Buffer's channel order. Channels a workspace has dragged into
-- place list by position; channels without one follow, newest first.
CREATE TABLE channel_positions (
    social_account_id text PRIMARY KEY REFERENCES social_accounts(id) ON DELETE CASCADE,
    workspace_id text NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    position integer NOT NULL CHECK (position >= 0)
);

CREATE INDEX channel_positions_workspace_idx ON channel_positions (workspace_id);
