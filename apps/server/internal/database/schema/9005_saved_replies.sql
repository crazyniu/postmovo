-- PostMovo: Buffer's saved replies. Text a workspace sends often, offered as
-- quick replies in Community.
CREATE TABLE saved_replies (
    id text PRIMARY KEY,
    workspace_id text NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    title text NOT NULL CHECK (length(title) BETWEEN 1 AND 100),
    body text NOT NULL CHECK (length(body) BETWEEN 1 AND 2000),
    created_at timestamp with time zone NOT NULL DEFAULT now(),
    updated_at timestamp with time zone NOT NULL DEFAULT now()
);

CREATE INDEX saved_replies_workspace_idx ON saved_replies (workspace_id, created_at);
