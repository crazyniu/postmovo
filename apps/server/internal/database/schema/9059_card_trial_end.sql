-- PostMovo: when the free trial of a subscription ends or ended, NULL for one
-- that was paid from the start. trial_started_at is set for both.
-- rollback: safe
ALTER TABLE organization_plans ADD COLUMN card_trial_ends_at timestamp with time zone;
