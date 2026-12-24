-- PostMovo: X bills an app for every post. A plan holds a number of them for each
-- month, and posts with a link are bought in packs. operation_id is the provider
-- write that makes the post, so one that is sent again counts once.
CREATE TABLE x_post_uses (
    operation_id text PRIMARY KEY,
    organization_id text NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    with_link boolean NOT NULL,
    created_at timestamp with time zone NOT NULL
);

CREATE INDEX x_post_uses_organization_idx ON x_post_uses (organization_id, created_at);

-- transaction_id is the payment at Paddle, so it adds its posts once.
CREATE TABLE x_link_packs (
    transaction_id text PRIMARY KEY,
    organization_id text NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    posts integer NOT NULL CHECK (posts > 0),
    created_at timestamp with time zone NOT NULL
);

CREATE INDEX x_link_packs_organization_idx ON x_link_packs (organization_id);
