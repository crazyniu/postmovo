-- PostMovo: where an account came from, written once when it is made. source is
-- NULL when it was not recorded: accounts older than this file, and app stores
-- that do not say. An empty source means the person came directly.
CREATE TABLE user_sign_ups (
    user_id text PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    surface text NOT NULL CHECK (surface IN ('web', 'ios', 'android')),
    method text NOT NULL CHECK (method IN ('email', 'google', 'apple', 'sso')),
    source text,
    medium text NOT NULL DEFAULT '',
    campaign text NOT NULL DEFAULT '',
    landing_page text NOT NULL DEFAULT '',
    country text NOT NULL DEFAULT '',
    created_at timestamp with time zone NOT NULL DEFAULT now()
);

CREATE INDEX user_sign_ups_created_idx ON user_sign_ups (created_at);

-- Every account so far was made on the web. One without a password was made by
-- its first linked sign-in.
INSERT INTO user_sign_ups (user_id, surface, method, created_at)
SELECT person.id, 'web',
    CASE
        WHEN coalesce(person.password_hash, '') <> '' THEN 'email'
        WHEN first_identity.provider_id IN ('google', 'apple') THEN first_identity.provider_id
        WHEN first_identity.provider_id IS NOT NULL THEN 'sso'
        ELSE 'email'
    END,
    person.created_at
FROM users AS person
LEFT JOIN LATERAL (
    SELECT provider_id FROM user_identities
    WHERE user_id = person.id ORDER BY created_at LIMIT 1
) AS first_identity ON true;

-- What the visitor brought waits here while they are at Google or Apple.
ALTER TABLE oidc_auth_requests ADD COLUMN sign_up_origin text NOT NULL DEFAULT '';

-- The store that collects for a plan. An organization has one plan, whichever
-- store sold it. App Store and Google Play subscriptions keep their id in
-- store_subscription_id; Paddle's stays in paddle_subscription_id.
ALTER TABLE organization_plans
    ADD COLUMN subscription_store text NOT NULL DEFAULT ''
        CHECK (subscription_store IN ('', 'paddle', 'app_store', 'google_play')),
    ADD COLUMN store_subscription_id text NOT NULL DEFAULT '';

UPDATE organization_plans SET subscription_store = 'paddle' WHERE paddle_subscription_id <> '';

CREATE UNIQUE INDEX organization_plans_store_subscription_idx
    ON organization_plans (subscription_store, store_subscription_id)
    WHERE store_subscription_id <> '';
