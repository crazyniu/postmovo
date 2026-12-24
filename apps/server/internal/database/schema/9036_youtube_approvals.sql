-- PostMovo: an AI app, the API or an automation can plan a YouTube video, and
-- it goes out once a person approved exactly that version (internal/youtubepolicy).
-- One row is one approved version of one channel's video.
CREATE TABLE youtube_upload_approvals (
    publication_id text NOT NULL REFERENCES publications(id) ON DELETE CASCADE,
    social_account_id text NOT NULL,
    content_hash text NOT NULL,
    media_hash text NOT NULL,
    settings_hash text NOT NULL,
    approved_by_id text NOT NULL,
    approved_at timestamp with time zone NOT NULL DEFAULT now(),
    PRIMARY KEY (publication_id, social_account_id, content_hash, media_hash, settings_hash)
);

-- What people already planned themselves stays approved.
INSERT INTO youtube_upload_approvals
    (publication_id, social_account_id, content_hash, media_hash, settings_hash, approved_by_id, approved_at)
SELECT receipt.publication_id, receipt.social_account_id, receipt.content_hash, receipt.media_hash, receipt.settings_hash,
    receipt.actor_user_id, receipt.confirmed_at
FROM publication_authorizations AS receipt
JOIN renditions AS rendition ON rendition.id = receipt.rendition_id
WHERE rendition.platform = 'youtube' AND rendition.status <> 'published'
    AND receipt.action = 'publish' AND receipt.actor_origin IN ('browser', 'legacy')
ON CONFLICT DO NOTHING;

-- A reply to a YouTube comment that a program wrote. It waits in Community
-- until a person sends it.
ALTER TABLE engagement_items
    ADD COLUMN prepared_reply text NOT NULL DEFAULT '',
    ADD COLUMN prepared_reply_by text NOT NULL DEFAULT '';
