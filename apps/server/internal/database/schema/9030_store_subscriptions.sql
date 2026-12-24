-- PostMovo: subscriptions bought in the phone app. The store is the record;
-- a row is its latest answer and names the organization the purchase pays for.
-- Google Play gives every change of plan a new purchase, so an organization can
-- have several rows; organization_plans names the one that counts.
CREATE TABLE store_subscriptions (
    store text NOT NULL CHECK (store IN ('app_store', 'google_play')),
    -- App Store: the original transaction. Google Play: the purchase token.
    subscription_id text NOT NULL,
    organization_id text NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    -- What the organization can use now.
    product_id text NOT NULL,
    -- What it changes to at next_at, when a smaller plan waits for the paid period to end.
    next_product_id text NOT NULL DEFAULT '',
    next_at timestamp with time zone,
    status text NOT NULL,
    test boolean NOT NULL DEFAULT false,
    paid_until timestamp with time zone,
    -- When to ask the store again in case its notification was lost.
    check_at timestamp with time zone,
    created_at timestamp with time zone NOT NULL DEFAULT now(),
    updated_at timestamp with time zone NOT NULL,
    PRIMARY KEY (store, subscription_id)
);

CREATE INDEX store_subscriptions_organization_idx ON store_subscriptions (organization_id);
CREATE INDEX store_subscriptions_check_idx ON store_subscriptions (check_at) WHERE check_at IS NOT NULL;
