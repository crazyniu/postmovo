-- PostMovo: Community shows our own answer under a comment. The answer itself is
-- not stored as a comment, so its text is kept beside the time it was sent.
ALTER TABLE engagement_items ADD COLUMN reply_body text NOT NULL DEFAULT '';
