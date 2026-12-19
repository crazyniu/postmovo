-- PostMovo: Buffer's weekly posting goal. How many posts a channel should send
-- each week; the channel page shows this week's sent posts against it.
CREATE TABLE channel_posting_goals (
    social_account_id text PRIMARY KEY REFERENCES social_accounts(id) ON DELETE CASCADE,
    workspace_id text NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    weekly_posts integer NOT NULL CHECK (weekly_posts BETWEEN 1 AND 100),
    updated_by_id text NOT NULL DEFAULT '',
    updated_at timestamp with time zone NOT NULL DEFAULT now()
);

CREATE INDEX channel_posting_goals_workspace_idx ON channel_posting_goals (workspace_id);
