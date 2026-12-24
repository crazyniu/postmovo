-- PostMovo: the phones that get a push for a person's notifications. A phone
-- belongs to the session it signed in with, so ending that session ends its
-- pushes. The installation ID is Firebase's address of the app on that phone.
CREATE TABLE push_devices (
    id text PRIMARY KEY,
    user_id text NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    session_id text NOT NULL REFERENCES user_sessions(id) ON DELETE CASCADE,
    installation_id text NOT NULL UNIQUE,
    platform text NOT NULL CHECK (platform IN ('android', 'ios')),
    language text NOT NULL DEFAULT 'en',
    app_version text NOT NULL DEFAULT '',
    created_at timestamp with time zone NOT NULL DEFAULT now(),
    updated_at timestamp with time zone NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX push_devices_session_idx ON push_devices (session_id);
CREATE INDEX push_devices_user_idx ON push_devices (user_id);
