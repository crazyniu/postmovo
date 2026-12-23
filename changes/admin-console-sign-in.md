### Added

- `POSTMOVO_ADMIN_CONSOLE_ORIGIN` names the separate admin console's address. Passkeys can then be created and used there, the console signs in with a passkey alone, and the instance admin API answers only accounts with an authenticator app or a passkey.
- `POST /auth/passkey/options` and `/auth/passkey/verify` sign in with a passkey instead of a password. The device must confirm the person, and each request takes one answer.
