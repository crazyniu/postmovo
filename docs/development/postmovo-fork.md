# PostMovo Fork Conventions

PostMovo is a fork of [OpenPost](https://github.com/getopenpost/openpost), licensed AGPL-3.0-only. This page covers what is different about working in the fork. Everything else in `AGENTS.md` and the other developer docs still applies; where they disagree, this page wins.

## Base

- Upstream: OpenPost v9.16.0, commit `2a7826346741fa3a758ea70364e4bb29f88a0802`, imported in `786ad27`.
- Update this line in the same pull request as every upstream sync.

## Repositories

- `crazyniu/postmovo` is private until PostMovo launches, then becomes the public open-source repository. Code, issues and pull requests live here. Write everything as if it were already public.
- Internal documents (the PRD, assessments, platform application records) live in a separate private repository. Locally, clone it into `docs/postmovo/`; that folder is ignored by Git, and the `repository-policy` check fails if anything under it is committed.

## Development environment

- Develop and test on the Linux development host, where this checkout lives. There is no separate test server.
- When something needs a public URL, such as provider OAuth callbacks or webhooks, expose the local app through a Cloudflare Tunnel on a `postmovo.com` hostname. Changing that DNS needs the owner's confirmation.

## Language

- Everything in this repository is in English: code, comments, commit messages, pull request titles and descriptions, issues, docs, changelog fragments, and product copy in the default locale.
- Translations in the app's locale files are the only exception.

## Scope

- Product scope follows Buffer: what Buffer offers, PostMovo offers to customers. Where this and the internal PRD differ from `PRODUCT.md`, they win.
- Keep all of OpenPost's code. Features outside that scope are hidden from customers and stay visible to the instance admin, through `OPENPOST_ADMIN_ONLY_FEATURES`. Never delete them; releasing one later means removing it from that list.
- `PRODUCT.md` and `DESIGN.md` stay as upstream wrote them until PostMovo replaces them, so upstream syncs stay simple.

## Branches and pull requests

- The trunk is `dev/postmovo-brand`, the default branch. Every change lands there through a pull request. While the repository is private, GitHub's free plan does not enforce rulesets; follow the same rules anyway. The branch ruleset covers the trunk and `main`: it blocks direct pushes, force pushes and deletion, allows only squash merges, and requires `repository-policy` and `CI result`.
- Work on a short-lived branch named `<type>/<short-slug>`, for example `feat/connect-sessions` or `fix/tiktok-privacy-default`.
- Squash-merge into the trunk and delete the branch. The pull request title becomes the commit title, so it follows the commit rules below.
- Pushing a branch, opening its pull request and merging it once checks pass are part of the normal flow and need no separate request. Never bypass the ruleset with administrator rights.
- `main` is the production line. It does not exist yet. Create it, and merge into it, only with the owner's confirmation.
- Upstream's rules to commit straight to `main` and to push only when asked do not apply here.

## Commits

- Use [Conventional Commits](https://www.conventionalcommits.org/) as upstream does: `feat:`, `fix:`, `docs:`, `ci:`, `chore:`, `refactor:`, `test:`.
- Put the issue number in the title when the change resolves an issue, for example `feat: connect sessions for API clients (#12)`.
- A `feat` or `fix` change adds a `changes/<name>.md` fragment or carries a `Changelog: none` trailer (see `changes/README.md`).
- Author commits with a GitHub noreply address. Commit metadata is public.

## Keep the fork mergeable

Upstream ships often. Every line we change can conflict on the next sync.

- Prefer configuration, feature flags and environment variables to editing upstream code. Do not delete upstream features; [Scope](#scope) says what stays switched on.
- Do not rename internal identifiers: Go module and package paths, the `openpost` binary, `OPENPOST_*` environment variables, database objects, and `@openpost/*` packages. Rebrand only what users see.
- Put PostMovo-only code in new files whose names make that clear, rather than spreading edits through upstream files.
- Add each deliberate change to upstream behavior to [Fork divergences](#fork-divergences) in the same pull request.

## Sync with upstream

1. Fetch the upstream release tag.
2. Merge it on a branch named `sync/openpost-vX.Y.Z`. Do not rebase the trunk.
3. Resolve conflicts, keeping the divergences listed below.
4. Open a pull request titled `chore: sync OpenPost vX.Y.Z` that also updates [Base](#base).

## License obligations

Users of a hosted AGPL program must be able to get the source of the version they use.

- Deploy only commits that are in this repository.
- Point the source links in the app, the website, the plan catalog and the container image at this repository.
- Keep `LICENSE`, `licenses/` and the other third-party notices intact, and credit OpenPost as the upstream project.

## CI

- `repository-policy` runs on every pull request and on pushes to the trunk and `main`. It is fast, and the ruleset requires it.
- `CI` runs on pull requests and on pushes to the trunk and `main`, and runs backend lint and Go tests against PostgreSQL, web lint and types, unit tests, and the production web build. Changes that touch only Markdown, `docs/` or `changes/` skip those jobs. Its last job, `CI result`, always reports and is the check the ruleset requires.
- Upstream's release qualification is not used here: its public-site contracts, browser suites, package, mobile, image and release jobs, and its repository script tests. Their code stays in the repository, but they are not kept passing in the fork.
- Upstream's release, release announcement, public-site delivery, README asset, screenshot refresh and Expo refresh workflows are removed, and so is the Dependabot configuration. Dependency updates arrive with upstream syncs.
- Do not use `bun run release`: it pushes to `main` and deploys to upstream's hosting.

## Secrets

- This repository becomes public at launch, history included. Never commit credentials, provider app secrets, tokens, dotenv files or production data.
- Provider app credentials go in environment variables, the file named by `OPENPOST_PROVIDER_APPS_FILE`, or the instance admin screen.

## Deployment

- Deploy to production, and change production DNS, billing or tenant permissions, only with the owner's confirmation.

## Fork divergences

- Domains: `openpo.st` is replaced with `postmovo.com` and `app.postmovo.com` in server configuration, legal policy constants, CORS defaults, docs and the plan catalog. Some references remain.
- Marketing site: the PostMovo name in the header, the privacy notice and data-deletion section, and the terms contact address.
- `.github/workflows/ci.yml`: replaced with the lean CI described above.
- Removed: `release.yml`, `release-announce.yml`, `public-site-delivery.yml`, `readme-assets.yml`, `screenshot-refresh.yml`, `mobile-expo-refresh.yml`, `.github/dependabot.yml`.
- `.github/workflows/repository-policy.yml`: a check the ruleset requires.
- `.gitignore`: ignores `/docs/postmovo/` for the local checkout of the internal documents.
- `AGENTS.md`: the PostMovo fork section and the routing row for the internal documents.
- Admin-only features: `internal/config/postmovo_features.go` and `handlers/postmovo_feature_visibility.go` add the `OPENPOST_ADMIN_ONLY_FEATURES` managed setting and `GET /api/v1/feature-visibility`, wired in `config.go`, `managed.go`, `routes.go` and `main.go`. `handlers/postmovo_feature_gate.go` maps each area to its REST paths and MCP tools and closes them to non-admins; it hooks in through `routes.go`, the MCP handler (`mcp.go`, `mcp_tool_calls.go`, `mcp_tool_catalog.go`) and `main.go`. When an upstream sync adds a route or MCP tool to a hidden area, add it to that map. The MCP server reports its name as `postmovo`, and the browser suite sets the list to `none`.
- `README.md`: rewritten for PostMovo; it credits OpenPost. `.github` contacts and the security address point to PostMovo.
- Source links: the plan catalog, container image label, MCP server card, `config/public-brand.json`, update check and GitHub star count point at this repository; the feedback support link has no default until the public site has a contact page.
- Product name: the app's messages in every locale, web app strings, server-generated text (emails, notifications, provider requests) and the default app branding say PostMovo instead of OpenPost. `scripts/postmovo-rebrand.mjs` makes these edits; run it after every upstream sync, and `--check` to confirm nothing was missed. It leaves code comments, internal identifiers, the SQLite importer and the embedded public pages alone.
- Channel queues: `9001_posting_schedule_channels.sql` adds `posting_schedules.social_account_id`. Fork schema files start at 9001 so they never take an upstream number. `posting_schedules.go` scopes slot reads and writes to the Workspace (no channel) unless a channel is given. `handlers/postmovo_channel_queue.go` plans one slot per channel and stores it as each variant's `schedule_override`, applied inside `updateTx` (`publication_application.go`) so it counts as an authored change; `handlers/postmovo_mcp_queue.go` adds `add_post_to_queue`, wired in `mcp.go`, `mcp_tool_calls.go`, `mcp_tool_definitions.go`, `routes.go` and `cmd/openpost-mcp-tools`. The automation catalog leaves `queue-publication` out, so API tokens cannot call it yet.
- MCP OAuth loopback redirects: `services/mcpoauth/loopback_redirect.go` lets a loopback redirect URI match client metadata on any port (RFC 8252, section 7.3), called from `validateClientMetadata` in `service.go`. A candidate to offer upstream.
- Retry after reconnecting: `services/lifecycle/retry_unsent.go` lets the shared retry rule in `retry.go` resend a destination that failed with the reconnect action and has no delivery record, because nothing was sent. Upstream refuses every destination without a delivery record.
- Default theme: `postmovo-techblue`, the PostMovo style (`builtins/styles.ts`: Inter, white outlined cards on a soft grey canvas, solid buttons, underline tabs, 8–10 px corners) in the Tech blue colour (`builtins/colors.ts`), instead of upstream's `dither-orange`. Every page reads colour, corners and type from theme tokens, so changing `DEFAULT_THEME_STYLE` and `DEFAULT_THEME_COLOR` (and `DefaultBuiltInID` in `services/themes/builtins.go`, `DEFAULT_BUILTIN_THEME_ID` in the mobile app) restyles the product; then run the generators listed in `AGENTS.md`, plus `scripts/generate-default-tokens.ts` for `tokens.css`, and update the startup canvas in `app.html`, `+layout.svelte` and `pwa/manifest.ts`. Tests that named the default now read it from `DEFAULT_BUILT_IN_THEME`. The PostMovo style has no tone variants so the built-in catalogue stays within one 100-item page. Upstream's styles and colours stay available to instance admins.
- Channel time zones: `9002_channel_queue_settings.sql` and `models/postmovo_channel_queue.go` store a channel's own queue time zone. `handlers/postmovo_channel_timezone.go` adds `GET` and `PATCH /posting-schedules/channel-settings`, registered in `routes.go`, and `loadChannelNextSlotExcluding` in `postmovo_channel_queue.go` reads the channel's slots (its own or the workspace defaults it falls back to) in that zone. Slot hours stay wall-clock times. API tokens cannot call the new operations yet, like `queue-publication`.
- Sign-in and consent pages: `standalone-shell.svelte` (every standalone page) shows the logo and name at the top start and a centred column with a bold heading instead of a card, and takes an optional `lead` snippet. `Logo.svelte` falls back to the PostMovo tile (`assets/brand/postmovo-mark.png`, listed in `scripts/asset-surfaces.ts`) instead of the Converge mark; the PWA and touch icons in `assets/brand/` are the PostMovo tile. `routes/login/+page.svelte` says which app is connecting when the sign-in comes from an MCP authorization. The MCP branch of `oauth-authorize-page.svelte` is rewritten: it names the assistant, lists what it can and can't do, offers one workspace or all of them, and shows a broken-link view for invalid requests; the external application branch is unchanged. `services/mcpoauth/postmovo_client_preview.go` and `handlers/postmovo_mcp_oauth_client.go` add `GET /mcp/oauth/client`, registered in `routes.go`, which returns the client's own name from its metadata for signed-in users.
- Sidebar and phone bar: `workspace-shell.svelte` renders `postmovo-sidebar.svelte` instead of upstream's `sidebar-left.svelte` (kept, unused, so upstream syncs merge cleanly) and, except for confined approvers, `postmovo-mobile-nav.svelte` instead of `mobile-bottom-nav.svelte`; the phone top bar gains New. The sidebar lists Create, Publish, Review, Community and Insights, the workspace's channels with their queue counts, and the areas `OPENPOST_ADMIN_ONLY_FEATURES` limits in an instance-admin box; released areas join the main list. `lib/postmovo/shell.ts` holds its reads and lists. `handlers/postmovo_channel_counts.go` adds `GET /posting-schedules/channel-queue-counts`, registered in `routes.go`. The sidebar uses the `inset` variant, so pages sit on a white card framed by the grey sidebar colour; the PostMovo style's canvas is white for that. `lib/postmovo/hidden-area-guard.svelte`, mounted in `routes/+layout.svelte` for signed-in users, sends pages of hidden areas to Publish (`isHiddenAreaRoute` in `lib/postmovo/shell.ts` lists their routes). There is no Home item until a Home page is designed. The composer's voice chip belongs to Studio: `compose-text-post.svelte` imports it through `lib/postmovo/studio-voice-chip.svelte`, which shows it only to people who can see Studio.
- Publish page: `routes/publications/+layout.svelte` renders `lib/postmovo/publish/publish-page.svelte` (Queue, Drafts and Sent tabs, one card per channel, free posting slots between queued posts, the `?channel=` filter) at `/publications` instead of upstream's list, which stays unchanged in `+page.svelte` for confined approvers and for instance admins at `?classic`. `handlers/postmovo_channel_slots.go` adds `GET /posting-schedules/channel-free-slots`, registered in `routes.go`. `handlers/postmovo_created_with.go` records the MCP client's name in `metadata.postmovo_created_with` when an assistant creates a post (`publication_application.go` wraps `publicationModelFromCreate`), shown as "Created with …". `handlers/postmovo_history_repeats.go` leaves repeated upload and delivery starts of a recovered delivery, and a destination's own publish event when its segments recorded theirs, out of post history (`loadLifecycleHistoryItems` in `publication_history.go`).
- Publish calendar: `routes/calendar/+layout.svelte` renders the Publish page in calendar view (`lib/postmovo/publish/publish-calendar.svelte`, day maths in `calendar.ts`) at `/calendar` instead of upstream's calendar, which stays unchanged in `+page.svelte` for confined approvers and for instance admins at `?classic`. Week and month views read the same `schedulingPublicationsQueryOptions` range as upstream; the week view adds free slots. There is no drag to reschedule; people open the post and change its time.
- Composer: `compose-text-post.svelte` imports `lib/postmovo/composer/channel-picker.svelte` in place of `social-set-control.svelte` and `lib/postmovo/composer/delivery-actions.svelte` in place of `composer-publish-actions.svelte`, passing it `queued` and `when`; its delivery bar sits at the bottom on every screen size instead of in the desktop header. The channel picker shows each connected channel as an avatar to switch on or off, and keeps upstream's Social Set control for people who can see the `social_sets` area. The footer has "Create another", Save draft (leaves to Publish › Drafts; the composer's navigation guard saves first), a timing menu (Add to Queue, Share now, Custom time) and Add to Queue or Schedule post. `composer-frame.svelte` gives `routes/+page.svelte` and the editable branch of `routes/publications/[id]/+page.svelte` a "Create post" or "Edit post" title bar with a close button to Publish. `compose-shell.svelte` returns to Publish after a post is scheduled or shared unless "Create another" is ticked (`composer-prefs.svelte.ts`).
- Channels: `routes/channels/[id]/+page.svelte` renders `lib/postmovo/channels/channel-schedule-page.svelte`, one channel's time zone and weekly posting times over the channel slot and channel settings endpoints (`api.ts`, day maths in `schedule.ts`). `account-management.svelte` links to it from each channel's menu, and the Publish page from its channel filter. `account-management.svelte` passes its provider list through `lib/postmovo/channel-networks.ts`: people the `extra_networks` area is hidden from see only the networks Buffer offers, and only instance admins see the networks waiting for operator setup. `postmovo-sidebar.svelte` suggests only networks that need no operator setup. Settings tabs of hidden areas (`lib/postmovo/settings-areas.ts`) leave the rail and the command palette through the optional `hiddenAreas` of `SettingsAccess` in `settings-navigation.ts`.
- Integrations: `settings-navigation.ts` adds the personal `integrations` Settings destination, and `routes/settings/+page.svelte` loads `lib/postmovo/integrations/integrations-panel.svelte` for it. It shows Claude setup steps with this server's `/mcp` URL and the Claude Code command, links to the ChatGPT and MCP guides, and lists AI connections: MCP OAuth issues an API token named after the client with an `mcp:` scope, so the active `mcp:` tokens are the connections (`connections.ts`) and Disconnect revokes the token.
- Home: `routes/home/+page.svelte` renders `lib/postmovo/home/home-page.svelte`, Buffer's Home page from existing queue, posting schedule, engagement and analytics reads. `appEntryPath` now opens `/home`, which confined approvers cannot use.
- Community: `routes/community/+page.svelte` renders `lib/postmovo/community/community-page.svelte` over upstream's engagement list, actions and read state. The customer navigation's Community item points there (`postmovoNavigationPath`); `/inbox` stays for admins. Confined approvers cannot use it.
- Insights: `routes/insights/+page.svelte` renders `lib/postmovo/insights/insights-page.svelte` over upstream's analytics overview, refresh and export. The customer navigation's Insights item points there (`postmovoNavigationPath`); `/analytics` stays for admins.
- Ideas: `routes/create/+page.svelte` renders `lib/postmovo/create/create-page.svelte`, Buffer's Ideas board and gallery. Ideas are upstream Scratchpad items. The fork adds named groups and each idea's group and order in `idea_groups` and `idea_placements` (`9003_idea_board.sql`, `handlers/postmovo_idea_board.go`, `/idea-board`). An idea without a placement, including one an agent saves through the Scratchpad MCP tools, is Unassigned. Create post makes upstream's linked draft from the idea's post text and hands its media to the composer through `media_id`. The customer navigation's Create item points there (`postmovoNavigationPath`); `/ideate` stays for admins.
- Tags: Buffer's workspace tags for posts and ideas, a fork backend because upstream only tags media. `9004_tags.sql` adds `content_tags`, `publication_tags` and `idea_tags`; `handlers/postmovo_tags.go` serves `/tags`, with PUT routes that replace one post's or idea's set. `lib/postmovo/tags/` holds the chips, filter, picker and the Settings → Tags panel (Features group). Create and Publish filter by `?tags=` on the client; Create stops dragging while a filter hides ideas. Insights filters on the server: upstream's analytics overview takes `tag_ids` (a fork addition in `services/analytics`), applied to content, trends and the signed cursor.
- Saved replies: Buffer's saved replies, a fork backend (`9005_saved_replies.sql`, `handlers/postmovo_saved_replies.go`, `/saved-replies`). `lib/postmovo/replies/` holds the Settings → Saved replies panel (Features group); Community's reply box lists them as buttons that add their text to the draft. Sending stays the explicit Reply action.
- Templates: Create's Templates tab (`/create?tab=templates`, `lib/postmovo/templates/`). The built-in catalogue lives in `templates.ts` with its copy in `en.json`; My templates are a fork backend (`9006_post_templates.sql`, `handlers/postmovo_post_templates.go`, `/post-templates`). Use template stores the text as an upstream tool draft and opens `/?tool_draft=`, so the text stays out of the URL. YouTube appears by name in the network filter because upstream draws no small YouTube mark.
- Feeds: Create's Feeds tab (`/create?tab=feeds`, `lib/postmovo/feeds/`). Feeds are a fork backend (`9007_content_feeds.sql`, `services/postmovofeeds/`, `handlers/postmovo_feeds.go`, `/feeds`) that reads through the workflow source reader (`ReadFeed` in `services/workflows/postmovo_feed_reader.go`), so netguard and the size cap apply. Each feed refreshes through a self-scheduling `postmovo_feed_refresh` job keyed by the next hour, which ends when the feed is removed; a feed keeps its newest 50 items.
- Calendar drag: queued posts on the Publish calendar (`publish-calendar.svelte`) drag to another day (same wall time) or onto a free slot of their own channel. The move goes through a fork route, `POST /publications/{id}/variants/{variant_id}/reschedule` (`handlers/postmovo_reschedule.go`), which sets that destination's `schedule_override` inside upstream's publication update, so the revision check, job rescheduling and event log apply; the post's own time becomes its earliest destination. Native drag only, so touch screens move a post from its editor.
- Settings › Channels: a fork destination `channels` (`lib/postmovo/channels/channels-panel.svelte`) replaces the rail link that went to upstream's Accounts page. Connect and Reconnect open upstream's connect-only account flow (`compose/composer-connect-dialog.svelte`), as the sidebar's Connect buttons now do; a modified click still opens `/accounts`. Disconnect follows upstream: a channel sharing its sign-in with others disconnects alone (`DELETE /accounts/{id}`), otherwise the saved sign-in goes too (`DELETE /accounts/{id}/grant`).
- Pause queue: Buffer's per-channel Pause queue. A row in `channel_queue_pauses` (9008) marks a paused channel; the one upstream edit is a check at the top of the destination loop in `services/publisher/publisher.go` (`heldByPausedQueue`), which leaves a paused channel's destination untouched unless its receipt is a Share now confirmed after the pause. `POST /accounts/{id}/queue/resume` (`handlers/postmovo_queue_pause.go`) gives every overdue destination its channel's next free slot through the same publication update as calendar drag. MCP: `pause_channel_queue`, `resume_channel_queue`.
- Webhooks: workspace endpoints for API customers (Zernio-style), separate from upstream's per-application `externalwebhooks`. `services/workspacewebhooks` owns endpoints (`workspace_webhooks`, 9009), deliveries and the `postmovo_webhook_delivery` job; `services/lifecycle` calls its `EnqueueEvent` beside upstream's in the same transaction. Signatures reuse `externalwebhooks.Signature` with `X-PostMovo-*` headers. Routes in `handlers/postmovo_webhooks.go` need edit access. Settings › Webhooks (`lib/postmovo/webhooks/`) manages them for editors and admins.
- Connect links: `handlers/postmovo_connect_links.go` (`connect_links`, 9010). The link acts as its creator, scoped to its workspace, during the ordinary OAuth flow: the start endpoint puts the link ID in the OAuth state (`oauthstate.Payload.ConnectLinkID`) and sets the `postmovo_connect` cookie; `Callback` peeks the state, and when it names a link whose browser cookie matches, runs the unchanged callback as the creator, reads where it would redirect, records the outcome on the link and sends the browser to `/connect/<token>`. Upstream edits: the callback branch, `ConnectCookie` on `OAuthCallbackInput`, `ConnectLinkID` in the two state payloads, and `recordConnectedAccount` in `saveAccountAndRedirect`. Offered networks: Buffer's OAuth-redirect ones (X only with OAuth 2.0).
- Team invite: `workspace-team-settings.svelte` keeps upstream's invitation form inside a dialog opened by an Invite button, and shows email delivery only for invitations that can still be accepted. The `organization_settings` admin-only area hides the workspace Posting schedule, People and Ownership tabs (`postmovo/settings-areas.ts`).
- Hosted connect page: `/connect/<token>` (`lib/postmovo/connect-link/`) renders without sign-in, workspace or app shell; the root layout treats it like `/preview`. It calls the hidden `/connect/{token}` endpoints directly, since they are outside the published contract.
- Insights reports: `lib/postmovo/insights/report-*` print the view on screen. The PDF is drawn page by page on canvases and assembled with the Image Editor's JPEG-page PDF builder, so its text is not selectable; the Markdown carries the same numbers. The cover logo is kept in this browser's storage per workspace.
- Settings rail: `lib/postmovo/settings-groups.ts` regroups upstream's Settings destinations into Account, Organization, Features and Other, renames Members, Developer access and Plan to Team, API and Plans and billing, and the rail links Channels to `/accounts`. Team hides access history when the audit log area is hidden.
- Account features: engagement and analytics are on for a channel until a choice is stored (`accountfeatures/postmovo_defaults.go`), as in Buffer. Messaging and growth keep upstream's opt-in.
