-- PostMovo: X bills an app for every reply it reads. A plan holds a number of
-- them for each month, counted here by the day (UTC) they were read.
CREATE TABLE x_reply_reads (
    organization_id text NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    day date NOT NULL,
    replies integer NOT NULL CHECK (replies > 0),
    PRIMARY KEY (organization_id, day)
);
