### Removed

- The operator pages and their API are gone from the app: Settings › Instance, provider readiness, provider applications, AI prompts, instance settings, instance backup and restore, sign-in as another user, and the check for new releases. Every setting now comes from the environment, `OPENPOST_PROVIDER_APPS` included. Back up PostgreSQL with `pg_dump` and copy the media storage.
- `OPENPOST_UPDATE_CHECK_ENABLED` and `POSTMOVO_ADMIN_CONSOLE_ORIGIN` no longer do anything.

### Changed

- Pinterest and Google Business no longer need a recorded proof from an operator before they publish. `POSTMOVO_NETWORKS_IN_REVIEW` closes a network that still waits for its platform's approval.
