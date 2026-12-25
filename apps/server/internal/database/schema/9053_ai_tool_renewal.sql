-- PostMovo: an AI tool that signed in through MCP renews its sign-in with a
-- refresh token. It belongs to the row of the sign-in, so ending the sign-in
-- ends both. Keys made by hand have none.
-- rollback: safe
ALTER TABLE api_tokens
    ADD COLUMN refresh_hash text,
    ADD COLUMN refresh_expires_at timestamp with time zone;

CREATE INDEX api_tokens_refresh_hash_idx ON api_tokens (refresh_hash) WHERE refresh_hash IS NOT NULL;
