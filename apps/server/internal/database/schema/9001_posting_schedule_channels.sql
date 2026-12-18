-- PostMovo: posting slots can belong to one channel, as in Buffer. A slot
-- without a channel is the workspace default, used by channels with no slots
-- of their own. Fork schema files use versions from 9001 so they never take
-- an upstream number.
ALTER TABLE posting_schedules
    ADD COLUMN social_account_id character varying REFERENCES social_accounts(id) ON DELETE CASCADE;

CREATE INDEX posting_schedules_channel_idx ON posting_schedules (workspace_id, social_account_id);
