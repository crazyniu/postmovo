-- PostMovo: three packages, each with its own number of channels. "channels" is
-- now what an administrator granted beside the plan's own; the larger counts.
ALTER TABLE organization_plans
    DROP CONSTRAINT organization_plans_plan_check,
    ADD CONSTRAINT organization_plans_plan_check CHECK (plan IN ('free', 'essentials', 'team', 'agency'));

-- A channel has one free trial, whichever organization connects it. "channel"
-- is a hash of the network and the account there, so a row does not say whose
-- it is, and the row outlives the organization. Rows older than a year are
-- deleted when a trial starts.
CREATE TABLE channel_trials (
    channel text PRIMARY KEY,
    organization_id text NOT NULL,
    created_at timestamp with time zone NOT NULL
);

CREATE INDEX channel_trials_created_idx ON channel_trials (created_at);
