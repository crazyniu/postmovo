-- PostMovo: Buffer's post templates. A workspace's own text starters, offered on
-- Create beside the built-in ones.
CREATE TABLE post_templates (
    id text PRIMARY KEY,
    workspace_id text NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    title text NOT NULL CHECK (length(title) BETWEEN 1 AND 100),
    body text NOT NULL CHECK (length(body) BETWEEN 1 AND 5000),
    created_at timestamp with time zone NOT NULL DEFAULT now(),
    updated_at timestamp with time zone NOT NULL DEFAULT now()
);

CREATE INDEX post_templates_workspace_idx ON post_templates (workspace_id, created_at);
