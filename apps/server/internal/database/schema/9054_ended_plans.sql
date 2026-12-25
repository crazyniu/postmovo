-- PostMovo: an organization that had a plan and has none now. Its media stays for
-- 90 days (internal/services/postmovoplanwatch). A new plan removes the row.
-- rollback: safe
CREATE TABLE ended_plans (
    organization_id text PRIMARY KEY REFERENCES organizations(id) ON DELETE CASCADE,
    ended_at timestamp with time zone NOT NULL,
    -- The day the mail names. Without that mail nothing is deleted.
    media_delete_at timestamp with time zone,
    media_deleted_at timestamp with time zone
);
