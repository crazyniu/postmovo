-- PostMovo: what a smaller plan takes away and a larger one gives back.
-- plan_paused_at marks the people it paused. Somebody an administrator
-- deactivated has no mark and stays out.
ALTER TABLE workspace_members
    ADD COLUMN plan_paused_at timestamp with time zone;

-- plan_kept marks the channels an administrator chose to keep in use.
ALTER TABLE social_accounts
    ADD COLUMN plan_kept boolean NOT NULL DEFAULT false;
