-- PostMovo: a channel can post its queue in its own time zone, as in Buffer.
-- A channel without a row follows the workspace time zone. Slot hours stay
-- wall-clock times, read in the channel's zone.
CREATE TABLE channel_queue_settings (
    social_account_id character varying PRIMARY KEY REFERENCES social_accounts(id) ON DELETE CASCADE,
    timezone character varying NOT NULL,
    updated_at timestamp with time zone NOT NULL DEFAULT now()
);
