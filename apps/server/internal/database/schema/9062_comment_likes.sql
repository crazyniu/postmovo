-- PostMovo: how many people like a comment, where the network says so.
-- rollback: safe
ALTER TABLE engagement_items ADD COLUMN like_count bigint;
