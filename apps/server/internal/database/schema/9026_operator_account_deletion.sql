-- PostMovo: an operator can ask for an account to be deleted. The worker deletes
-- it together with everything only it owns. When something has to be settled
-- first, such as a subscription that still renews, the request is withdrawn and
-- the reason kept.
ALTER TABLE users
    ADD COLUMN deletion_requested_at timestamp with time zone,
    ADD COLUMN deletion_refusal text NOT NULL DEFAULT '';

CREATE INDEX users_deletion_requested_idx ON users (deletion_requested_at)
    WHERE deletion_requested_at IS NOT NULL;
