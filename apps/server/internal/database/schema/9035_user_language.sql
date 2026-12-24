-- PostMovo: the language a person reads the app in, for the mails the server
-- writes while they are away. Empty until the app has been opened once.
ALTER TABLE users ADD COLUMN language text NOT NULL DEFAULT '';
