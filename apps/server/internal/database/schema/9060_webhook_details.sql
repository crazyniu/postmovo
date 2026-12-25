-- PostMovo: a webhook endpoint can have a name, and headers of its own that go
-- with every request. The headers are one encrypted JSON object, NULL for none.
-- rollback: safe
ALTER TABLE workspace_webhooks
    ADD COLUMN name text NOT NULL DEFAULT '' CHECK (length(name) <= 60),
    ADD COLUMN headers_encrypted bytea;
