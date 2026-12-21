-- PostMovo: Buffer's Billing page keeps a billing email per organization, and
-- its API page meters the requests a person's keys and AI connections make.
ALTER TABLE organization_plans ADD COLUMN billing_email text NOT NULL DEFAULT '';

-- One row per person per five minutes of API use. The 15-minute, 24-hour and
-- 30-day totals are sums over these rows; rows older than 31 days are removed.
CREATE TABLE api_usage_buckets (
    user_id text NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    bucket timestamp with time zone NOT NULL,
    requests bigint NOT NULL DEFAULT 0,
    PRIMARY KEY (user_id, bucket)
);
