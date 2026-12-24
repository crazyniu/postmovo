-- PostMovo: a post's numbers are now read for a year instead of a week. Posts
-- whose last read came after that week were marked as finished; let the next
-- sweeps pick them up again. Every read on X is paid for and stays with the week.
UPDATE analytics_sync_states
SET next_sync_at = now()
WHERE subject_type = 'rendition' AND status = 'ok' AND next_sync_at IS NULL AND platform <> 'x';
