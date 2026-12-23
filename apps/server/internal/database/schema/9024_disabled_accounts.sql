-- PostMovo: an operator can disable an account. A disabled account cannot sign
-- in, its API keys and connected apps stop working, and nothing more is posted
-- from the organizations it owns. Clearing the time turns it back on.
ALTER TABLE users ADD COLUMN disabled_at timestamp with time zone;
