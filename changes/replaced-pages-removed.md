### Removed

- The earlier Ideate, Engagement, Analytics and Accounts pages. Create, Community, Insights and Settings › Channels replaced them, and the old addresses open those pages.
- Prompts, voice profiles and public profile pages, with their API operations: `/prompts`, `/voice-profiles`, `/voice-profile-assignments` and `/public/profiles`. Nobody could reach the first two, and saved voices still shape AI drafts.
- `/github-stars`, `/post-builder/generate`, `/scratchpad/suggest` and the sign-in hand-off to a native app, which nothing called.
- The settings `OPENPOST_PUBLIC_PROFILES_ENABLED` and `OPENPOST_OIDC_NATIVE_CALLBACK_URL`. A value that is still set is ignored.

### Changed

- The context section of the Ideas dialog is called Context, because it has no voice choice.

### Fixed

- A failed or cancelled network sign-in says why on Settings › Channels, and a sign-in through Zernio finishes there. The redirect from the old page dropped both.
- Workspace admins can disconnect a channel connected through Zernio on Settings › Channels. The server asked for an instance administrator, and the page called an operation that always refused such a channel.
