-- PostMovo: whether the person who sent a post out could approve posts then.
-- What they send counts as approved, and it stays approved after they leave the
-- workspace or get another role.
ALTER TABLE publication_authorizations
    ADD COLUMN actor_approves boolean NOT NULL DEFAULT false;

UPDATE publication_authorizations AS receipt
SET actor_approves = true
FROM workspace_members AS member
WHERE receipt.actor_origin = 'browser'
    AND member.workspace_id = receipt.workspace_id
    AND member.user_id = receipt.actor_user_id
    AND member.status = 'active'
    AND member.role IN ('admin', 'approver');
