-- PostMovo: what an endpoint answered is kept beside a delivery, and an endpoint
-- that fails for a day is paused by itself.
-- rollback: safe
ALTER TABLE workspace_webhook_deliveries
    ADD COLUMN response_body text NOT NULL DEFAULT '';
ALTER TABLE workspace_webhooks
    ADD COLUMN failing_since timestamp with time zone,
    ADD COLUMN paused_at timestamp with time zone;
