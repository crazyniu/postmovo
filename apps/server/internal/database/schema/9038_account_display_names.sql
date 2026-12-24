-- PostMovo: the name a network shows for an account ("Little Joy Games"), next
-- to its username ("littlejoygames"). Accounts connected before get theirs with
-- the next account check.
ALTER TABLE social_accounts
    ADD COLUMN display_name text NOT NULL DEFAULT '';
