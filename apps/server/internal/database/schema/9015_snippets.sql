-- PostMovo: Buffer's snippets. Text a workspace adds to posts often, such as
-- hashtags, links or a sign-off. One snippet may be added to every new post.
CREATE TABLE snippets (
    id text PRIMARY KEY,
    workspace_id text NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    title text NOT NULL CHECK (length(title) BETWEEN 1 AND 100),
    body text NOT NULL CHECK (length(body) BETWEEN 1 AND 5000),
    auto_add boolean NOT NULL DEFAULT false,
    created_at timestamp with time zone NOT NULL DEFAULT now(),
    updated_at timestamp with time zone NOT NULL DEFAULT now()
);

CREATE INDEX snippets_workspace_idx ON snippets (workspace_id, created_at);
CREATE UNIQUE INDEX snippets_one_auto_add_idx ON snippets (workspace_id) WHERE auto_add;
