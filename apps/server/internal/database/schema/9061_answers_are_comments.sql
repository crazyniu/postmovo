-- PostMovo: an answer under one of our posts is a comment, also when it names
-- the account. Those the mentions feed brought last were filed as mentions.
-- rollback: safe
UPDATE engagement_items SET kind = 'comment' WHERE kind = 'mention' AND rendition_id IS NOT NULL;
