-- PostMovo no longer publishes to Hashnode. A channel that is still connected
-- becomes a disconnected one, as if its owner had disconnected it, and stops
-- counting towards the plan. Nothing is deleted.
-- rollback: safe
UPDATE social_accounts
SET is_active = false,
    error_message = 'PostMovo no longer publishes to Hashnode.'
WHERE platform = 'hashnode' AND is_active;
