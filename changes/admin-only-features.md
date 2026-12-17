### Added

- `OPENPOST_ADMIN_ONLY_FEATURES` lists the feature areas only the instance admin sees, and `GET /api/v1/feature-visibility` tells clients which areas to hide for the current user. It defaults to everything outside PostMovo's Buffer-sized scope; set it to `none` to show every feature. Instance admins can change it in Settings → Configuration.
