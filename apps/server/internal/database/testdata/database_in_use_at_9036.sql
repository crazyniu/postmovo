-- A database in use, at schema 9036: at least one row in every table.
-- TestMigrateRunsOnADatabaseInUse runs every later schema file on it. Keep the
-- version. Add the rows a later file changes, and correct a row that a later
-- file refuses although production cannot have it.
SET LOCAL session_replication_role = replica;

-- A team of two, and what each of them sent out.
INSERT INTO workspace_members (workspace_id, user_id, role)
VALUES ('workspace', 'admin', 'admin'), ('workspace', 'editor', 'editor');

INSERT INTO publication_authorizations (
    id, batch_id, workspace_id, publication_id, rendition_id, action,
    actor_origin, actor_user_id, actor_session_id, actor_token_id,
    publication_revision, social_account_id, target_key, scheduled_at,
    content_hash, media_hash, settings_hash, policy_mode, confirmed_at)
SELECT sent.id, sent.id, 'workspace', 'publication', 'rendition', 'publish',
    sent.origin, sent.person, sent.session, sent.token,
    1, 'account', 'account', now(),
    'sha256:content', 'sha256:media', 'sha256:settings', 'scheduled', now()
FROM (VALUES
    ('by-admin', 'browser', 'admin', 'session', ''),
    ('by-editor', 'browser', 'editor', 'session', ''),
    ('by-token-of-admin', 'api', 'admin', '', 'token')
) AS sent (id, origin, person, session, token);

-- A feed with an item known by a long identifier.
INSERT INTO content_feeds (id, workspace_id, url)
VALUES ('feed', 'workspace', 'https://example.test/feed');

INSERT INTO content_feed_items (id, feed_id, workspace_id, guid)
VALUES ('long', 'feed', 'workspace', repeat('long name ', 120)), ('short', 'feed', 'workspace', 'short name');

-- Tables whose rules a plain row does not meet.
INSERT INTO bot_connection_nonces (id, provider, workspace_id, created_by_user_id, nonce_hash, expires_at)
VALUES ('nonce', 'telegram', 'workspace', 'admin', repeat('0', 64), now());

INSERT INTO organization_ownership_transfers (id, organization_id, prior_owner_user_id, nominee_user_id, expires_at)
VALUES ('transfer', 'organization', 'admin', 'editor', now());

INSERT INTO organization_theme_assets (
    id, organization_id, kind, name, media_type, object_key, size_bytes, width, height, checksum_sha256, created_by)
VALUES ('asset', 'organization', 'background', 'Paper', 'image/png', 'paper.png', 1, 1, 1, 'checksum', 'admin');

INSERT INTO provider_approval_reviews (
    id, provider, app_fingerprint, provider_environment, approval_state, approval_tier, source_url,
    reviewed_at, expires_at, operator_ref)
VALUES ('review', 'x', 'sha256:app', 'production', 'approved', 'basic', 'https://example.test',
    now(), now() + interval '1 day', 'operator');

INSERT INTO provider_certification_runs (
    id, approval_review_id, evidence_kind, subject_digest, provider, app_fingerprint,
    deployment_environment, provider_environment, operation, policy_mode, tested_revision, contract_digest,
    approval_state_at_test, approval_tier_at_test, operator_ref, tested_at, expires_at)
VALUES ('run', 'review', 'local', 'sha256:subject', 'x', 'sha256:app',
    'production', 'production', 'connect', 'policy', repeat('0', 40), 'sha256:contract',
    'approved', 'basic', 'operator', now(), now() + interval '1 day');

INSERT INTO scratchpad_references (workspace_id, item_id, reference_id, position)
VALUES ('workspace', 'item', 'other-item', 0);

INSERT INTO screenshot_template_recipe_media_references (export_media_id, media_id)
VALUES ('export', 'media');

INSERT INTO tracked_link_requests (workspace_id, request_id, payload_hash, link_ids)
VALUES ('workspace', 'request', 'hash', '[]');

INSERT INTO user_notification_mutes (id, user_id, scope, starts_at, ends_at)
VALUES ('mute', 'admin', 'account', now(), now() + interval '1 day');

-- One plain row in every table still empty: a value for each column that needs
-- one, and for text the first value that the column's own rule names.
DO $$
DECLARE
    item record;
    in_use boolean;
    names text;
    contents text;
BEGIN
    FOR item IN
        SELECT class.oid, class.relname AS name FROM pg_class AS class
        WHERE class.relnamespace = 'public'::regnamespace AND class.relkind = 'r'
    LOOP
        EXECUTE format('SELECT EXISTS (SELECT 1 FROM %I)', item.name) INTO in_use;
        CONTINUE WHEN in_use;
        SELECT string_agg(quote_ident(attribute.attname), ', '),
            string_agg(CASE type.typcategory
                WHEN 'S' THEN quote_literal(coalesce((
                    SELECT substring(pg_get_constraintdef(rule.oid) FROM '''([^'']+)''')
                    FROM pg_constraint AS rule
                    WHERE rule.conrelid = item.oid AND rule.contype = 'c' AND rule.conkey = ARRAY[attribute.attnum]
                    ORDER BY rule.conname LIMIT 1), 'row'))
                WHEN 'N' THEN '1'
                WHEN 'B' THEN 'false'
                WHEN 'D' THEN 'now()'
                ELSE quote_literal('{}')
            END, ', ')
        INTO names, contents
        FROM pg_attribute AS attribute
        JOIN pg_type AS type ON type.oid = attribute.atttypid
        WHERE attribute.attrelid = item.oid AND attribute.attnum > 0 AND NOT attribute.attisdropped
            AND attribute.attnotnull AND NOT attribute.atthasdef AND attribute.attidentity = '';
        EXECUTE format('INSERT INTO %I (%s) VALUES (%s)', item.name, names, contents);
    END LOOP;
END
$$;
