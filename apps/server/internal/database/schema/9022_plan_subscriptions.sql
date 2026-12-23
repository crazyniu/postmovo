-- PostMovo: the Paddle subscription that pays for an organization's plan.
-- Paddle is the record; these columns are its latest snapshot, and
-- subscription_updated_at keeps an older snapshot from replacing a newer one.
-- ends_at is set while a cancellation is scheduled for the end of the period.
ALTER TABLE organization_plans
    ADD COLUMN paddle_customer_id text NOT NULL DEFAULT '',
    ADD COLUMN paddle_subscription_id text NOT NULL DEFAULT '',
    ADD COLUMN subscription_status text NOT NULL DEFAULT '',
    ADD COLUMN subscription_updated_at timestamp with time zone,
    ADD COLUMN renews_at timestamp with time zone,
    ADD COLUMN ends_at timestamp with time zone;

CREATE UNIQUE INDEX organization_plans_paddle_subscription_idx
    ON organization_plans (paddle_subscription_id)
    WHERE paddle_subscription_id <> '';
