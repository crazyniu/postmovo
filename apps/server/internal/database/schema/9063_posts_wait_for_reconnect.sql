-- PostMovo: since when a planned post waits because its channel has to be
-- reconnected. NULL for one that does not wait.
-- rollback: safe
ALTER TABLE renditions ADD COLUMN reconnect_wait_at timestamptz;
CREATE INDEX renditions_reconnect_wait_idx ON renditions (reconnect_wait_at) WHERE reconnect_wait_at IS NOT NULL;
