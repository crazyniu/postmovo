-- PostMovo: a post's channels can go out on different days, and the post keeps
-- one actual_run_at. Each channel now stores the moment it went out itself.
ALTER TABLE renditions ADD COLUMN published_at timestamp with time zone;

UPDATE renditions SET published_at = COALESCE(
    (SELECT max(event.created_at) FROM publication_lifecycle_events AS event
     WHERE event.publication_id = renditions.publication_id
       AND event.rendition_id = renditions.id
       AND event.type = 'published' AND event.status = 'succeeded'),
    renditions.schedule_override,
    publication.actual_run_at,
    publication.scheduled_at,
    renditions.updated_at)
FROM publications AS publication
WHERE publication.id = renditions.publication_id AND renditions.status = 'published';
