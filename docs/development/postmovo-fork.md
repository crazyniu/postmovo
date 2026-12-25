# How PostMovo works on this repository

PostMovo started as a fork of [OpenPost](https://github.com/getopenpost/openpost) v9.16.0 (commit `2a7826346741fa3a758ea70364e4bb29f88a0802`, imported in `786ad27`), licensed AGPL-3.0-only. This page holds the rules and the facts the code does not show. Git history has the rest: do not log changes here.

## Rules

- **Language**: everything in this repository is in English, except translations in the locale files.
- **Public repository**: never commit credentials, dotenv files, production data, mail addresses, private remarks or numbers about the business. Internal documents live in a private repository, checked out at the Git-ignored `docs/postmovo/`; `repository-policy` fails when anything under it is committed.
- **Trunk**: `dev/postmovo-brand`. Every change lands through a pull request from a short-lived `<type>/<slug>` branch and is squash-merged once `repository-policy` and `CI result` pass. Never bypass the ruleset with administrator rights. `main` moves only with the owner's confirmation.
- **Commits**: [Conventional Commits](https://www.conventionalcommits.org/), with a GitHub noreply author address. The pull request title becomes the commit title. There is no changelog; the pull request says what users notice.
- **Merging deploys** the app and the public site through GitHub Actions: see [Cloudflare deployment](cloudflare-deployment.md). Never run PostMovo as a service on the development host or expose it through a tunnel. DNS, live billing and tenant permissions need the owner's confirmation.
- **Scope follows Buffer**: what Buffer offers, PostMovo offers. Unused code is deleted, not hidden (owner, 2026-12-23).
- **Upstream**: PostMovo no longer merges OpenPost releases. Port a fix by hand when it is worth it, and credit it in the commit.
- **Names**: keep internal `openpost` identifiers: Go module and package paths, the binary, `OPENPOST_*` variables, database objects, `@openpost/*` packages. Rename only what users see.
- **License**: deploy only commits that are in this repository, keep the source links in the app and on the site, keep `LICENSE` and `licenses/`, and credit OpenPost as the origin.

## CI

- `CI` runs lint, Go tests on PostgreSQL, web types, unit tests, the production web build, the repository checks (`bun run check -- policy`) and `bun test ./scripts`. Changes that touch only Markdown or `docs/` skip the code jobs.
- When the generated API files are stale, the `Repository` job fails and attaches the fresh ones: `gh run download <run id> -n generated-contracts -D .` in the checkout, then commit them.
- On the trunk a run deploys what changed since the live versions. The app and the site are built beside the tests, and `scripts/wait-for-ci-result.sh` holds every live change until `CI result` has passed. `deploy-app.yml` first starts the image and opens the main pages in a browser (`tests/image`).
- A pull request that touches the web app or a package also runs the component tests (`*.svelte.test.ts`) in a browser, in two halves. Locally: `cd apps/web && node scripts/component-browser-tests.mjs <file>`.

## Database

- PostMovo's schema files start at 9001. Applied files are never edited.
- From 9053 on, a schema file says in a line of its own whether the version before it keeps working on the changed database: `-- rollback: safe` for a file that only adds, `-- rollback: unsafe` for the rest. Prefer safe files: add in one deployment, remove in a later one. The loader refuses a file that calls itself safe and drops, renames or tightens something.
- A schema file runs on filled tables when the server starts, and the app stays down while one fails. `TestMigrateRunsOnADatabaseInUse` runs every new file on a database with a row in each table: give it the rows your file changes. Publication receipts and provider records refuse `UPDATE` or `DELETE` by trigger.
- Deleting a feature does not drop its tables: no migration removes data. Tables without code are left alone.

## Look

- One look for everyone, built on shadcn-svelte (style `nova`); people only switch light, dark or system. The theme is the `:root` and `.dark` blocks in `packages/ui/src/lib/tokens.css`; after a change run `bun scripts/sync-static-ui.mjs` and `bun apps/marketing/scripts/sync-static-404.mjs`. How to use the parts: `DESIGN.md`. The page background also appears in `apps/web/src/app.html`, `themeColors` in `routes/+layout.svelte` and `pwa/manifest.ts`.
- The accent is `#612BD3` on light pages and `#A57BFF` on dark ones. Logo files are drawn by `scripts/generate-postmovo-brand.mjs`.
- Buttons and charts are solid colours; no texture.
- YouTube's mark is always the official icon, unaltered. Facebook, LinkedIn and Pinterest use their letter alone on coloured tiles, because their full logos read as white discs there.

## Where PostMovo's code is

| Area           | Web                                                                                       | Server                                                                                                                     |
| -------------- | ----------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------- |
| Pages, sidebar | `apps/web/src/lib/postmovo/<area>/`, mounted by thin files in `routes/`                   | `internal/api/handlers/postmovo_*.go`                                                                                      |
| Feature areas  | `lib/postmovo/shell.ts`, `settings-areas.ts`                                              | `internal/config/postmovo_features.go`: what this instance cannot serve                                                    |
| Plans          | `lib/postmovo/billing/`                                                                   | `services/postmovoplans` (limits), `services/postmovobilling` (Paddle), `services/postmovostores` (App Store, Google Play) |
| Webhooks       | `lib/postmovo/webhooks/`                                                                  | `services/workspacewebhooks`                                                                                               |
| Feeds          | `lib/postmovo/feeds/`                                                                     | `services/postmovofeeds`                                                                                                   |
| Public site    | `apps/marketing/src/routes/_postmovo/`; its languages in `_postmovo/i18n/`                | none                                                                                                                       |
| Phone app      | `apps/mobile/` (Flutter), one codebase for iPhone and Android                             | hidden operations in `postmovo_app_*.go`                                                                                   |
| Public docs    | `apps/docs/content/docs/`; hidden routes in `packages/social-images/src/postmovo-docs.js` | none                                                                                                                       |

## Facts to know before changing something

**Queues and time**

- A post in a channel's queue is a variant with its own `schedule_override`, so queueing, dragging and resuming count as authored changes and go through the publication update with its revision check.
- A channel's queue has its own time zone; slot hours are wall-clock times in it. Analytics days, the week streak and goals use the workspace's zone. The zone menu on Calendar only changes what this browser shows.
- A paused channel is held at the top of the publisher's destination loop, not by removing jobs. Resuming gives every overdue destination, including one whose random delay ran it early, the channel's next free slot. Share now confirmed after the pause still goes out.

**Networks**

- `POSTMOVO_NETWORKS_IN_REVIEW` names networks still waiting for the platform's approval; only `POSTMOVO_REVIEW_WORKSPACES` may connect them. Remove a network from the list the day its app is approved.
- `POSTMOVO_TIKTOK_DIRECT_POST_IN_REVIEW=true` keeps TikTok Direct Post to the review workspaces; everyone else sends to the TikTok inbox. When the audit passes, remove the setting, `draft: true` in `postmovo-site.js` and the TikTok section in the docs' `guides/accounts.mdx`.
- Do not change the permissions a network's sign-in asks for while its app is in review. Facebook leaves out `pages_messaging`, which Meta's Page use case does not offer.
- Instagram can publish a container and then report it as failed. Recovery looks for the live post before it reports a failure (`platform/postmovo_instagram_publish_recovery.go`).
- Posts deleted on Facebook or Instagram itself leave Analytics only when the account still reads; otherwise the read is a failure, not a deletion.
- Channels sharing one sign-in disconnect alone; the last one also revokes the sign-in.

**Plans and API**

- `POSTMOVO_PLANS=on` turns on the plans: Essentials, Team and Agency at one price each, and Free for the organizations that have it. Prices, channels and the length of the trial stand in `postmovoplans/packages.json`, all other limits in `postmovoplans/limits.go`. The web's `billing/plans.ts` repeats the first file; a test compares them. The site reads its prices from there. After a change of prices run `scripts/paddle-catalog.mjs` again.
- Plans are on sale once Paddle's settings are there. From `POSTMOVO_FREE_PLAN_ENDS` on, new organizations have no plan: they connect channels and write, and the first post asks for a plan. Every way out (publishing, scheduling, replies, the last step before sending) asks `RequirePublishing`, which answers 402 with the code `plan_required`. A new way to publish must ask it too.
- In the web app the typed API client handles that answer (`billing/plan-gate.ts`): it opens the plans and sends the same request again once a plan has started. A page only keeps its window open and its button busy meanwhile; it needs no code for plans, and no timeout of its own.
- The free trial belongs to a plan and starts in the checkout. A channel has one: a second is refused while the channel is still connected in an organization that had its trial. Nothing is kept of a channel after it was disconnected, also no hash of its ID, because the terms of YouTube, LinkedIn, Pinterest and Meta do not allow it. While nothing is on sale, `claimTrial` gives the Team trial without a card.
- Payment is off until the owner opens it. On that day set `plansOnSale` in the site's `_postmovo/pricing.ts` as well.
- Locked channels are computed, never stored: the oldest channels up to the plan's count stay open.
- Paddle's events only name the subscription. `Sync` reads the state from Paddle, so an event can be repeated or late.
- The App Store and Google Play work the same way in `postmovostores`: the phone and the notifications only name a purchase, the store says what it pays for. `postmovo_store_check` asks again when a notification is lost.
- Product IDs such as `teamyearly` are App Store products and base plans of the one Google Play subscription `postmovo`. They can never be changed at the stores and stand in `postmovostores/products.go` and in the app's `features/plans/products.dart`.
- Google Play starts a smaller plan at once, so `store_subscriptions` keeps the larger one until its paid period ends.
- A failed usage count never blocks an API request. MCP sign-ins and app tokens do not count as API keys.
- `POSTMOVO_MCP_URL` gives the MCP endpoint a host of its own (`https://mcp.postmovo.com`, `handlers/postmovo_mcp_host.go`). That host answers nothing else of the app; the app's `/mcp` keeps working. See [MCP](mcp.md#the-endpoints-own-host).
- `POSTMOVO_API_URL` does the same for the HTTP API (`https://api.postmovo.com/v1`, `handlers/postmovo_api_host.go`). Provider callbacks, webhooks from the networks and `/oauth` stay on the app's address, where the platforms have them registered. See [API address](api-tokens.md#the-apis-own-host).
- A connect link acts as its creator during the ordinary OAuth flow. Only the browser that started last, proven by its cookie, may finish it.

**Operators**

- This repository has no operator pages and no `/admin` API. The admin console is a private site with its own code, sign-in and server; it reads the database through a role that sees only the columns it needs. All settings come from the environment.
- The console asks two things of the server, both through `users`: `services/disabledaccounts` enforces `disabled_at`, and `services/accountdeletion` looks every minute for `deletion_requested_at` and deletes those accounts the way their owners would. What has to be settled first ends up in `deletion_refusal`.
- The only administrator cannot be deleted while others use the app; `openpost grant-admin` names another one first. Administration is never handed on by itself, the next account in line is a customer.
- The console reads `users`, `user_identities`, `user_sessions`, `organizations`, `organization_members`, `organization_plans`, `workspaces`, `workspace_members`, `social_accounts`, `publications`, `renditions`, `jobs` and `schema_versions`. Do not rename their columns without telling the owner.

**Web app**

- The composer opens as a dialog over the current page through a shallow navigation. Inside it, use `composerPlace()` instead of `page.url` and `page.params`.
- `apps/web/message-chunks.ts` groups message modules only. Grouping components made two chunks import each other and left the app blank.
- `apps/web/message-locales.ts` keeps English in the app's own files and loads any other language as one file before the first render. It stops the build when Paraglide writes its modules differently.
- Mails and notices use the web app’s messages, in the language somebody last used the app in (`users.language`). Name a message in Go with `words.Say("key")`, then run `bun scripts/generate-server-wording.mjs`.
- `scripts/postmovo-first-load.mjs` limits how many files a page may load; CI checks the sign-in page.

**Public site and docs**

- `publicPaths` in `_postmovo/site.ts` decides what the sitemap lists and what is indexed. A page exists in every language only when it is in `localizedPaths`.
- Articles go out on the `date` in their catalogue entry through a daily run of `deploy-site.yml`: see [Blog and news articles](postmovo-articles.md).
- The pricing page takes its numbers from the app's `billing/plans.ts`. Limits named in a sentence and the availability of a channel are written by hand: change them with the app.

**Self-hosting** is on hold (owner, 2026-12-23): keep `deploy/self-hosted/` working, do not advertise or extend it.
