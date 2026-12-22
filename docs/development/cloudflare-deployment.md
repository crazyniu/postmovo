# Cloudflare deployment

PostMovo runs only on Cloudflare and Supabase. Do not run it as a service on the development host.

- **App and API:** one Cloudflare Container (`deploy/cloudflare/app/`) runs the server with its web and worker roles. The Worker in front serves `app.postmovo.com` and `go.postmovo.com`, sets the client address and checks the container every minute. The container never sleeps, because scheduled posts need the worker.
- **Database:** Supabase PostgreSQL 17 through the **session** pooler (port 5432). The transaction pooler (6543) breaks `LISTEN/NOTIFY` and session locks. The session pool size must stay above the server's 20 connections; it is set to 35. The Data API is off and `anon` and `authenticated` have no table privileges: keep both that way.
- **Media:** the private R2 bucket `postmovo-media`. Its CORS rule allows uploads from `https://app.postmovo.com`.
- **Google sign-in:** Supabase Auth.
- **Public site:** the Cloudflare Pages project `postmovo`, deployed separately.

## Deploy

Run the `Deploy app` workflow on `dev/postmovo-brand`. It needs the repository secret `CLOUDFLARE_DEPLOY_TOKEN`. The new container applies pending schema files when it starts.

To roll back, run `wrangler rollback` in `deploy/cloudflare/app/`. Schema files are not rolled back.

## Secrets

Set these on the Worker with `wrangler secret bulk`. Every variable or secret named `OPENPOST_*` or `POSTMOVO_*` reaches the server.

`OPENPOST_DATABASE_URL`, `OPENPOST_JWT_SECRET`, `OPENPOST_ENCRYPTION_KEY`, `OPENPOST_S3_ACCESS_KEY_ID`, `OPENPOST_S3_SECRET_ACCESS_KEY`, `OPENPOST_AUTH_SUPABASE_URL`, `OPENPOST_AUTH_SUPABASE_PUBLISHABLE_KEY`, `OPENPOST_PROVIDER_APPS`

Keep `OPENPOST_ENCRYPTION_KEY` when moving data: stored channel tokens cannot be read without it.
