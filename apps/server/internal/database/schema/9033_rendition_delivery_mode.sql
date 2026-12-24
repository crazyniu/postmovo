-- PostMovo: a person can post a destination themselves. PostMovo then reminds
-- them at its time instead of sending it, and it stays scheduled until they
-- say it is out. remind_at is a later reminder they asked for.
ALTER TABLE renditions
    ADD COLUMN delivery_mode text NOT NULL DEFAULT 'automatic'
        CHECK (delivery_mode IN ('automatic', 'reminder')),
    ADD COLUMN remind_at timestamp with time zone;
