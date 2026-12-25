# Cloudflare deployment

PostMovo runs only on Cloudflare and Supabase. Do not run it as a service on the development host.

- **App and API:** one Cloudflare Container (`deploy/cloudflare/app/`) runs the server with its web and worker roles. The Worker in front serves `app.postmovo.com`, `api.postmovo.com` (the HTTP API, see [API address](api-tokens.md#the-apis-own-host)), `mcp.postmovo.com` (the MCP endpoint, see [MCP](mcp.md#the-endpoints-own-host)) and `go.postmovo.com`, sets the client address and checks the container every minute. The container never sleeps, because scheduled posts need the worker.
- **Database:** Supabase PostgreSQL 17 through the **session** pooler (port 5432). The transaction pooler (6543) breaks `LISTEN/NOTIFY` and session locks. The session pool size must stay above the server's 20 connections; it is set to 35. The Data API is off and `anon` and `authenticated` have no table privileges: keep both that way.
- **Media:** the private R2 bucket `postmovo-media`. Its CORS rule allows uploads from `https://app.postmovo.com`.
- **Google and Apple sign-in:** Supabase Auth. See [Sign in with Apple](#sign-in-with-apple).
- **Public site:** the Cloudflare Pages project `postmovo` serves marketing and docs at `postmovo.com`.

## Deploy

Merging into `dev/postmovo-brand` deploys. When CI passes on the trunk, it compares the live revisions with the new commit and runs `Deploy app`, `Deploy site`, both or neither. Changes to Markdown, `docs/`, `tests/` or `.github/` alone deploy nothing. Never deploy from a development machine.

- The live revisions are at `https://app.postmovo.com/api/v1/version` and `https://postmovo.com/revision.txt`. Each deploy waits until its new revision answers and fails otherwise; the site's waits for `https://postmovo.com/build.txt`, which also names the workflow run.
- The server is away for a few seconds while the new version starts. The Worker holds requests for up to 25 seconds in that time. It repeats a read in any case, and a change only when the answer proves that no server saw it. A change that was on its way in the moment the old server stopped gets a 503 that asks to try again.
- The site deploys once more on a day a blog or news article is due: see [Blog and news articles](postmovo-articles.md).
- The zone's Email Address Obfuscation is off (2026-12-23). It rewrote every address on the site into a link that answers 404 to search engines.
- To deploy by hand, run either workflow on `dev/postmovo-brand` in GitHub Actions.
- The workflow applies pending schema files to the live database before it switches to the new version. When a file fails, or the live database is newer than the version, the deployment stops and the live version keeps running.
- The workflows need the repository secrets `CLOUDFLARE_DEPLOY_TOKEN` and `OPENPOST_DATABASE_URL` (app; the same address as on the Worker, so change both together) and `CLOUDFLARE_PAGES_TOKEN` (site, Pages write only).

## Roll back

A deployment runs the server image and the Worker of one commit, so going back means deploying the earlier commit again. `wrangler rollback` changes the Worker only, not the server behind it.

1. Find the last good CI run on the trunk, and its `Deploy app` job:

   ```sh
   gh run list --workflow ci.yml --branch dev/postmovo-brand --status success
   gh run view <run> --json jobs --jq '.jobs[] | select(.name | startswith("Deploy app")) | "\(.databaseId) \(.name)"'
   ```

2. Run that job again: `gh run rerun --job <id>`. It builds the image of the old commit, checks it, and switches once it starts on the live database. This takes about six minutes.
3. `https://app.postmovo.com/api/v1/version` names the old commit when it is done.
4. Revert the change on the trunk, or the next merge deploys it again.

Schema files are not rolled back. The older version starts when every file it does not know is marked `-- rollback: safe` (see [Database](postmovo-fork.md#database)). After an `unsafe` one the job stops at "Update the live database", the live version keeps running, and the fault has to be corrected on the trunk.

For the site, choose an earlier deployment in Cloudflare Pages.

## Secrets

Set these on the Worker with `wrangler secret bulk`. Every variable or secret named `OPENPOST_*` or `POSTMOVO_*` reaches the server.

`OPENPOST_DATABASE_URL`, `OPENPOST_JWT_SECRET`, `OPENPOST_ENCRYPTION_KEY`, `OPENPOST_S3_ACCESS_KEY_ID`, `OPENPOST_S3_SECRET_ACCESS_KEY`, `OPENPOST_AUTH_SUPABASE_URL`, `OPENPOST_AUTH_SUPABASE_PUBLISHABLE_KEY`, `OPENPOST_PROVIDER_APPS`

Mail goes out through Cloudflare Email Sending for `postmovo.com`: `OPENPOST_EMAIL_PROVIDER=cloudflare`, `OPENPOST_EMAIL_FROM`, `OPENPOST_CLOUDFLARE_EMAIL_ACCOUNT_ID`, `OPENPOST_CLOUDFLARE_EMAIL_API_TOKEN` (an account token that can only send mail) and `OPENPOST_EMAIL_VERIFICATION_REQUIRED=true`. Change the first four together: the server refuses to start with only some of them.

A changed variable or secret starts a new Worker version. The Worker compares its settings with those the running server started with once a minute and restarts the server when they differ, so a new value works within about two minutes.

## Payments

The plans go on sale when the four `OPENPOST_PADDLE_*` settings are on the Worker; `scripts/paddle-catalog.mjs` writes them to a file after it has set up the Paddle account. Set `POSTMOVO_FREE_PLAN_ENDS` to that moment in the same step, and turn on `plansOnSale` in the site's `_postmovo/pricing.ts`. Organizations made earlier keep the Free plan.

## Phone stores

The plans of the phone app need the `POSTMOVO_APP_STORE_*` and `POSTMOVO_GOOGLE_PLAY_*` secrets. The stores send their notifications here:

- App Store Server Notifications, version 2, production and sandbox: `https://app.postmovo.com/api/v1/plans/app-store/notifications`
- Google Play, through a Pub/Sub push subscription with authentication on: `https://app.postmovo.com/api/v1/plans/google-play/notifications`. The audience of its token is the same address.

App Review buys in the sandbox: the organization of its account must be in `POSTMOVO_STORE_TEST_ORGANIZATIONS`.

## Sign in with Apple

The website and the phone app must use the same Apple developer team: Apple then gives the app the same person ID, so an account made on the phone opens on the web with the same button. The button shows only while `OPENPOST_AUTH_SUPABASE_APPLE=true`.

1. At Apple, enable Sign in with Apple on the app's bundle ID, create a Services ID below it with the return address `https://<project>.supabase.co/auth/v1/callback`, and create a Sign in with Apple key.
2. In Supabase, enable the Apple provider. Client IDs: the Services ID first, then the bundle ID. The secret is a token signed with the key. Apple accepts it for **six months at most**: make a new one before it ends, or the button stops working on the web.
3. In Supabase, allow the redirect address `https://app.postmovo.com/api/v1/auth/oidc/apple/callback**`.
4. At Apple, under Sign in with Apple for Email Communication, register `postmovo.com` and the sender address. Without it, mail to people who hide their address is refused.
5. Set `OPENPOST_AUTH_SUPABASE_APPLE=true` on the Worker.

A person who hides their address and presses Apple on the sign-in page without an account gets a message, not a second, empty account. The sign-up page creates one.

Keep `OPENPOST_ENCRYPTION_KEY` when moving data: stored channel tokens cannot be read without it.
