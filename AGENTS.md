# PostMovo agent guide

PostMovo plans, publishes and measures social posts for creators and small teams. The hosted product at `app.postmovo.com` is what we build for. It started as a fork of OpenPost, so internal names still say `openpost`.

- A **Publication** is the post a person sees. It owns the idea, schedule, status and destinations.
- A **Rendition** is one destination's version, with its own account, text, media, format, time and network settings.

Product copy says posts, channels, workspaces and approvals. The code says Publication, Rendition, social account, workspace and review.

Read [How PostMovo works on this repository](docs/development/postmovo-fork.md) before the first change: language, branches, deployment, scope, and the facts the code does not show.

## Rules

- Everything in this repository is in English. It is public: no secrets, mail addresses, private remarks or business numbers.
- Work on a branch from `dev/postmovo-brand`, open a pull request, merge when CI is green. Merging deploys. Never commit to `main`.
- Follow Buffer for scope and behaviour. Delete code nobody uses.
- Keep network truth visible: real capabilities, limits, review state and failures. A post is always inspectable as draft, scheduled, queued, published, failed or retrying.
- Read every label you write in place. Use the fewest words that help someone choose, act or recover.
- Stage only your own files. Other worktrees and branches belong to other sessions.

## Commands

| Need                                       | Command                                                                       |
| ------------------------------------------ | ----------------------------------------------------------------------------- |
| Run the app from a checkout                | `bun dev`; wait for `OpenPost ready`                                          |
| Install test tools, translations, Chromium | `bun run setup` (`frontend`, `marketing` or `docs` for one site only)         |
| Check what you changed                     | `bun run check:affected`                                                      |
| One surface                                | `bun run check\|lint\|test\|build -- frontend\|backend\|cli\|marketing\|docs` |
| Go tests of one package                    | `bun run test -- backend ./internal/queue -run TestWorker`                    |
| Repository checks and script tests         | `bun run check -- policy`, `bun test ./scripts`                               |
| Unused Go code                             | `bun run check -- go-reachability`                                            |
| Contracts after an API change              | `bun run check -- contracts`                                                  |

Generated files (OpenAPI, TypeScript types, CLI and MCP references, tokens, theme icons, route manifest) are regenerated from their source, never edited. See [setup](docs/development/setup.md) and [testing](docs/development/testing.md).

## Where things are

| Area                    | Start at                                                                                                          |
| ----------------------- | ----------------------------------------------------------------------------------------------------------------- |
| Posts and their life    | `apps/server/internal/models/models.go`, `services/publications`, `services/lifecycle`, `services/publisher`      |
| Networks                | `apps/server/internal/platform/adapter.go` and one file per network; limits in `internal/providerlimits`          |
| Jobs                    | `apps/server/internal/jobregistry`, `internal/queue`; [background jobs](docs/development/background-jobs.md)      |
| HTTP API, MCP           | `apps/server/internal/api/handlers`; [MCP](docs/development/mcp.md), [API tokens](docs/development/api-tokens.md) |
| Media                   | `services/mediastore` (`BlobStorage`), `services/medialifecycle`                                                  |
| Plans and limits        | `services/postmovoplans`, `services/postmovobilling`                                                              |
| Web app                 | `apps/web/src/lib/postmovo` (pages), `src/lib/components/compose` (composer), `src/routes` (thin)                 |
| Shared controls, look   | `packages/ui`; rules in [DESIGN.md](DESIGN.md)                                                                    |
| Server reads in the web | `packages/query-catalog`; [server state](docs/development/server-state.md)                                        |
| Post previews           | `packages/social-preview`; [social previews](docs/development/social-previews.md)                                 |
| Public site             | `apps/marketing/src/routes/_postmovo`; [articles](docs/development/postmovo-articles.md)                          |
| Public docs             | `apps/docs/content/docs`; writing guide in `apps/docs/README.md`                                                  |
| CLI, SDK, n8n           | `apps/cli`, `packages/sdk`, `packages/n8n-nodes-openpost`                                                         |
| Deployment              | [Cloudflare deployment](docs/development/cloudflare-deployment.md)                                                |

Go paths in this file are under `apps/server/internal/` when they start with `services/`.

## Server

**Shape.** SvelteKit builds the interface and Go serves it. Echo handles HTTP, Huma owns OpenAPI, Bun ORM owns database access. PostgreSQL is the only database and the only queue. The binary's roles are `all`, `web`, `worker` and `migrate`.

**Posts**

- Page reads use stored state. Networks are called only in jobs or an explicit sync.
- `scheduled_at` is what the author chose; `actual_run_at` may include a random delay and is not the schedule. Published views use the recorded time.
- `renditions.position` is the destination order. Never derive it from timestamps or IDs.
- A revision covers authorship only: compare what was stored before and after the transaction, ignore delivery IDs and timestamps, keep explicit empty values.
- `source_overrides` holds one destination's text and media per thread segment. Missing means inherited, empty means left out.
- Mentions are UTF-8 byte spans with a stable identity beside the text; editor HTML is never stored. Read [mentions](docs/development/publication-mentions.md) and [polls](docs/development/publication-polls.md) before changing them.
- Defaults from channel groups are copied into a new post. Editing a group never changes existing posts.
- Text cards for networks without text posts are planned and drawn on the server (`internal/textcards`); the web shows its previews and never draws its own.

**Jobs**

- Create jobs only through `jobregistry.Enqueue` from the owning service. The registry owns retries, lane, deadline and dedupe key.
- `jobs.lease_generation` identifies a lease. `locked_at` only shows life, and `attempts` can reset.
- A self-scheduling job queues its next run before work that can fail.
- Wait for database state with `internal/pgnotify`: subscribe, read, read again on a notification, keep a slow re-check.

**Networks**

- A network write leaves a receipt through `providerwrite` before the call, so a retry never posts twice.
- Take limits from the official documentation, record source and date in `internal/providerlimits`, and use the same numbers in the capability list and the validator.
- A failed later page fails the whole collection. Never store a partial result as complete.
- Meta reads share one bounded walker: validate the host of every next page.
- Telegram publishing is authorised by its verified installation, not by a user sign-in.
- Stored tokens stay encrypted. Secrets never reach logs.

**Media**

- Uploads are untrusted: compare declared and detected type, bound decoded pixels, serve only passive formats inline through `setMediaResponseHeaders`.
- On S3, authorised browser reads of originals redirect to presigned URLs. Load a `/media/` source that is drawn into a canvas with `crossorigin`.
- Bound the connection and headers of a download, not the whole stream.

**API**

- Web, API, CLI and MCP share terms, permissions and workspace boundaries. Change the source and regenerate every client.
- Put body limits on `huma.Operation.MaxBodyBytes`; do not read the body before Huma.
- A rejected session answers `WWW-Authenticate: Bearer error="invalid_token"`. Only that signs a client out: other checks also answer 401.
- Sign-in of outside applications lives in `services/externalapps`, apart from social networks. MCP clients see and grant MCP scopes only, and MCP OAuth echoes the requested scopes.
- AI features go through `internal/ai`. Builder prompts and checks are in `services/publicationbuilder`; generated output is repaired at most once per stage.

**Database**

- A schema change is a new file in `internal/database/schema/`, applied once in its own transaction. Never edit a shipped file, never drop data because a feature went away.
- jsonb re-serializes: compare JSON by value (`require.JSONEq`, `database.SameJSON`).

## Web app

- Svelte 5 runes, the typed API client, and controls from `@openpost/ui/components/<name>`. Import the web library as `#lib/…` with the file's extension; there is no `$lib`.
- Open menus, popovers and selects through the `packages/ui` wrappers, not bits-ui: the wrappers also close when a drag handler stops the press.
- `@openpost/query-catalog` owns server reads. A mutation refreshes through its affected keys; a page keeps cached data visible while it reloads.
- Load the composer and its text from the same Publication response. A stale editor must hit a revision conflict, never overwrite newer text.
- A menu action that disables its own item uses `onSelect`, not `onclick`.
- Show failures through `lib/errors.ts`, at the cause when there is room, else as a toast. Never raw exception text.
- New text goes into `apps/web/messages/en.json` once; reuse `common_*`. Other languages fall back to English until translated. Remove a message from every language: `check-i18n` rejects unused ones.
- Arabic sets `dir="rtl"`: use logical classes (`ms`, `pe`, `start`, `text-start`). Pixel surfaces stay `dir="ltr"`.
- Join names with `commaList`, the parts of a line with `dotted` and a sign with `withSign` from `#lib/i18n.ts`; joined by hand they run the wrong way in Arabic.
- A `truncate` line and a field run the way their own words do (`style.css` in `packages/ui`), so names, addresses and codes need nothing more there; elsewhere put them in `<bdi>`. An Arabic text that begins with a Latin word or a value starts with U+200F, and a value in it stands between U+2068 and U+2069; `check-i18n` says where one is missing.
- Format shortcuts with `formatShortcut` from `#lib/shortcuts.ts`.
- `app.html` sets the colour scheme before anything loads. Keep its storage key equal to ModeWatcher's.
- The service worker caches public app files only, never API answers, signed-in pages or media. Test it on the production build.

## Public site and docs

- `scripts/generate-agent-surfaces.mjs` writes the Markdown pages, `llms.txt` and the sitemap from the same page lists as the HTML.
- Facts about the company come from `config/public-brand.json`. Never name an operator, a founding date, customers or ratings.
- Cloudflare allows 100 redirect rules after the first one with a wildcard: put fixed redirects first.
- The marketing styles list each web component they use as an `@source` line in `apps/marketing/src/routes/layout.css`; a test fails without it.
- API pages come from `apps/web/openapi.json` on every docs build.

## Tests

- A test names one failure it must catch and sits at the boundary that owns the behaviour: request, stored data, command output or rendered result. For a bug, show that it fails on the old code.
- Extend the nearest test before adding one. Do not test static text, CSS values or a copy of the implementation.
- Go tests need `OPENPOST_TEST_POSTGRES_URL` (`bun scripts/test-postgres.mjs url`). Get a database from `testdb.New(t)`; use `testdb.NewNoFK` only for rows production cannot create, with a comment.
- Fake network servers answer from fixtures written from the network's documentation, and check the request.
- Run web unit tests with Vitest (`bunx vitest run --project server <file>` in `apps/web`). Plain `bun test` does not know runes or translations.
- CI is the full run. Locally, run what you changed.

## Finish

1. The change does what was asked, in the code that owns it, with nothing duplicated.
2. Tests, contracts, docs and public text that describe the old behaviour are updated.
3. The pull request says what users notice, what was checked and what was not. Titles follow Conventional Commits.
4. After the merge, check that the live version answers with the new commit and look at the changed page.
