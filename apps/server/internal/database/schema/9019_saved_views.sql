-- PostMovo: saved views, as Buffer's bookmark. A person names the page and
-- filters they are looking at (Publish, Create, Community or Insights), and
-- it becomes a shortcut in their sidebar. Views belong to one person in one
-- workspace and are not shared.
CREATE TABLE saved_views (
    id text PRIMARY KEY,
    workspace_id text NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    user_id text NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name text NOT NULL,
    path text NOT NULL,
    position integer NOT NULL DEFAULT 0,
    created_at timestamp with time zone NOT NULL DEFAULT now()
);

CREATE INDEX saved_views_owner_idx ON saved_views (workspace_id, user_id, position);
