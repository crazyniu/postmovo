-- PostMovo: a feed's item with an identifier over 1024 bytes is known by its
-- digest. Items stored under the whole identifier before keep their place.
-- rollback: safe
UPDATE content_feed_items AS item
SET guid = 'sha256:' || encode(sha256(convert_to(item.guid, 'UTF8')), 'hex')
WHERE octet_length(item.guid) > 1024
    AND NOT EXISTS (
        SELECT 1 FROM content_feed_items AS known
        WHERE known.feed_id = item.feed_id
            AND known.guid = 'sha256:' || encode(sha256(convert_to(item.guid, 'UTF8')), 'hex')
    );
