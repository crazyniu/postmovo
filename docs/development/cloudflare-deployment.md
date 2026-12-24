# Cloudflare deployment

PostMovo runs only on Cloudflare and Supabase. Do not run it as a service on the development host.

- **App and API:** one Cloudflare Container (`deploy/cloudflare/app/`) runs the server with its web and worker roles. The Worker in front serves `app.postmovo.com`, `api.postmovo.com` (the HTTP API, see [API address](api-tokens.md#the-apis-own-host)), `mcp.postmovo.com` (the MCP endpoint, see [MCP](mcp.md#the-endpoints-own-host)) and `go.postmovo.com`, sets the client address and checks the container every minute. The container never sleeps, because scheduled posts need the worker.
- **Database:** Supabase PostgreSQL 17 through the **session** pooler (port 5432). The transaction pooler (6543) breaks `LISTEN/NOTIFY` and session locks. The session pool size must stay above the server's 20 connections; it is set to 35. The Data API is off and `anon` and `authenticated` have no table privileges: keep both that way.
- **Media:** the private R2 bucket `postmovo-media`. Its CORS rule allows uploads from `https://app.postmovo.com`.
- **Google sign-in:** Supabase Auth.
- **Public site:** the Cloudflare Pages project `postmovo` serves marketing and docs at `postmovo.com`.

## Deploy

Merging into `dev/postmovo-brand` deploys. When CI passes on the trunk, it compares the live revisions with the new commit and runs `Deploy app`, `Deploy site`, both or neither. Changes to Markdown, `docs/`, `tests/` or `.github/` alone deploy nothing. Never deploy from a development machine.

- The live revisions are at `https://app.postmovo.com/api/v1/version` and `https://postmovo.com/revision.txt`. Each deploy waits until its new revision answers and fails otherwise; the site's waits for `https://postmovo.com/build.txt`, which also names the workflow run.
- The site deploys once more on a day a blog or news article is due: see [Blog and news articles](postmovo-articles.md).
- The zone's Email Address Obfuscation is off (2026-12-23). It rewrote every address on the site into a link that answers 404 to search engines.
- To deploy by hand, run either workflow on `dev/postmovo-brand` in GitHub Actions.
- The new container applies pending schema files to the Supabase database when it starts, so a merged schema file is live within minutes.
- The workflows need the repository secrets `CLOUDFLARE_DEPLOY_TOKEN` (app) and `CLOUDFLARE_PAGES_TOKEN` (site, Pages write only).

To roll back the app, run `wrangler rollback` in `deploy/cloudflare/app/`; for the site, choose an earlier deployment in Cloudflare Pages. Schema files are not rolled back. Revert the change on the trunk as well, or the next merge deploys it again.

## Secrets

Set these on the Worker with `wrangler secret bulk`. Every variable or secret named `OPENPOST_*` or `POSTMOVO_*` reaches the server.

`OPENPOST_DATABASE_URL`, `OPENPOST_JWT_SECRET`, `OPENPOST_ENCRYPTION_KEY`, `OPENPOST_S3_ACCESS_KEY_ID`, `OPENPOST_S3_SECRET_ACCESS_KEY`, `OPENPOST_AUTH_SUPABASE_URL`, `OPENPOST_AUTH_SUPABASE_PUBLISHABLE_KEY`, `OPENPOST_PROVIDER_APPS`

Mail goes out through Cloudflare Email Sending for `postmovo.com`: `OPENPOST_EMAIL_PROVIDER=cloudflare`, `OPENPOST_EMAIL_FROM`, `OPENPOST_CLOUDFLARE_EMAIL_ACCOUNT_ID`, `OPENPOST_CLOUDFLARE_EMAIL_API_TOKEN` (an account token that can only send mail) and `OPENPOST_EMAIL_VERIFICATION_REQUIRED=true`. Change the first four together: the server refuses to start with only some of them.

A changed variable or secret starts a new Worker version. The Worker compares its settings with those the running server started with once a minute and restarts the server when they differ, so a new value works within about two minutes.

Keep `OPENPOST_ENCRYPTION_KEY` when moving data: stored channel tokens cannot be read without it.
