### Changed

- The app shows the instance admin what a customer sees: the "Admin only" box and the Settings › Instance pages are gone from it, because operators work in the separate admin console. `OPENPOST_ADMIN_ONLY_FEATURES` accepts `instance_settings` for those pages and hides them by default; leave it out of the list, or set the list to `none`, to keep them in the app.

### Fixed

- The workspaces in the account menu line up with the other entries, with an icon-sized mark and no coloured dot that looked like an alert.
