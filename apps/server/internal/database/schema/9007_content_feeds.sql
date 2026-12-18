-- PostMovo: Buffer's Feeds. RSS and Atom feeds a workspace follows on Create,
-- with each feed's latest items. A background job refreshes them.
CREATE TABLE content_feeds (
    id text PRIMARY KEY,
    workspace_id text NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    url text NOT NULL CHECK (length(url) BETWEEN 1 AND 2048),
    title text NOT NULL DEFAULT '',
    site_url text NOT NULL DEFAULT '',
    fetched_at timestamp with time zone,
    last_error text NOT NULL DEFAULT '',
    created_at timestamp with time zone NOT NULL DEFAULT now(),
    UNIQUE (id, workspace_id),
    UNIQUE (workspace_id, url)
);

CREATE TABLE content_feed_items (
    id text PRIMARY KEY,
    feed_id text NOT NULL,
    workspace_id text NOT NULL,
    guid text NOT NULL,
    title text NOT NULL DEFAULT '',
    excerpt text NOT NULL DEFAULT '',
    url text NOT NULL DEFAULT '',
    published_at timestamp with time zone,
    created_at timestamp with time zone NOT NULL DEFAULT now(),
    UNIQUE (feed_id, guid),
    FOREIGN KEY (feed_id, workspace_id) REFERENCES content_feeds(id, workspace_id) ON DELETE CASCADE
);

CREATE INDEX content_feed_items_workspace_idx ON content_feed_items (workspace_id, published_at DESC);
