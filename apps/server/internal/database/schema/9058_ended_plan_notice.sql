-- PostMovo: when the mail that names the day of the deletion was out. Media goes
-- only a week after that.
-- rollback: safe
ALTER TABLE ended_plans ADD COLUMN notice_sent_at timestamp with time zone;
