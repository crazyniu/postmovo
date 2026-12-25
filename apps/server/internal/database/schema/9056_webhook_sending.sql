-- PostMovo: one attempt at a time sends a webhook message. The attempt sets the
-- time until which the message is its own, and clears it with the result.
-- rollback: safe
ALTER TABLE workspace_webhook_deliveries ADD COLUMN sending_until timestamp with time zone;
