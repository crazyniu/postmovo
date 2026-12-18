-- PostMovo: webhooks owned by a workspace, for API keys and the team's own
-- servers. External applications keep their own subscriptions.
CREATE TABLE workspace_webhooks (
    id text PRIMARY KEY,
    workspace_id text NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    url text NOT NULL CHECK (length(url) BETWEEN 1 AND 2048),
    secret_encrypted bytea NOT NULL,
    event_types text NOT NULL,
    enabled boolean NOT NULL DEFAULT true,
    consecutive_failures integer NOT NULL DEFAULT 0,
    last_delivery_at timestamp with time zone,
    created_by_id text NOT NULL DEFAULT '',
    created_at timestamp with time zone NOT NULL DEFAULT now()
);

CREATE INDEX workspace_webhooks_workspace_idx ON workspace_webhooks (workspace_id);

CREATE TABLE workspace_webhook_deliveries (
    id text PRIMARY KEY,
    webhook_id text NOT NULL REFERENCES workspace_webhooks(id) ON DELETE CASCADE,
    event_id text NOT NULL,
    event_type text NOT NULL,
    payload_json text NOT NULL,
    status text NOT NULL DEFAULT 'pending',
    attempt_count integer NOT NULL DEFAULT 0,
    response_status integer NOT NULL DEFAULT 0,
    last_error text NOT NULL DEFAULT '',
    delivered_at timestamp with time zone,
    created_at timestamp with time zone NOT NULL DEFAULT now(),
    updated_at timestamp with time zone NOT NULL DEFAULT now(),
    UNIQUE (webhook_id, event_id)
);

CREATE INDEX workspace_webhook_deliveries_webhook_idx ON workspace_webhook_deliveries (webhook_id, created_at DESC);
