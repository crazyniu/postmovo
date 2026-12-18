-- PostMovo: hosted connect links. An API customer creates a link; their end
-- user opens it, connects a social account to the customer's workspace on
-- PostMovo's page, and returns to the customer's site.
CREATE TABLE connect_links (
    id text PRIMARY KEY,
    workspace_id text NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    created_by_id text NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash text NOT NULL UNIQUE,
    token_encrypted bytea NOT NULL,
    return_url text NOT NULL CHECK (char_length(return_url) BETWEEN 1 AND 2048),
    platforms text NOT NULL DEFAULT '',
    status text NOT NULL DEFAULT 'open',
    platform text NOT NULL DEFAULT '',
    browser_hash text NOT NULL DEFAULT '',
    selection_id text NOT NULL DEFAULT '',
    account_ids text NOT NULL DEFAULT '',
    error_reason text NOT NULL DEFAULT '',
    expires_at timestamp with time zone NOT NULL,
    completed_at timestamp with time zone,
    created_at timestamp with time zone NOT NULL DEFAULT now(),
    updated_at timestamp with time zone NOT NULL DEFAULT now()
);

CREATE INDEX connect_links_workspace_idx ON connect_links (workspace_id, created_at DESC);
