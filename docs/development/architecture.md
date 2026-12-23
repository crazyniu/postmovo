# Architecture

One Go binary serves the API, the workers and the web app. PostgreSQL holds the data and the job queue; media lives in object storage or a local folder.

## Server

- Huma defines every route of the typed API, and its OpenAPI is the contract for the web app, SDK, CLI, n8n node and docs. Echo carries it and owns the few routes that are not JSON operations: uploads, public media, OAuth and MCP protocol endpoints, and the app's pages.
- Handlers check identity and input. Services own the rules. `internal/platform` owns everything a network does; its files share the interfaces in `adapter.go`, and optional abilities (analytics, comments, deletion) are separate interfaces.
- Durable work is a row in `jobs`: see [background jobs](background-jobs.md).
- `services/mediastore` is the only way to stored files. The media services own quota, thumbnails, signing and safe deletion.

## Web app

SvelteKit builds static files into `apps/web/build` with `index.html` as fallback and a route manifest, `app-routes.json`. `scripts/package-frontend.mjs` copies them into `apps/server/cmd/openpost/public`, and the server embeds them (`web_embedded.go`). `web.go` answers known app routes with the page and unknown paths with 404; API paths never fall back to the page. Development builds (`dev` tag) read the files from `OPENPOST_WEB_PATH`.

The oldest supported browser is Safari 16.4.

## Clients

The web app, API, CLI, SDK, n8n node and MCP server share the same operations, permissions and workspace boundaries. Connecting a channel happens in a browser, because networks need redirects and consent. MCP offers each operation as a tool at `/mcp`; `/mcp/code` offers search, query and execute tools for assistants with little context.

## Public site

`apps/marketing` and `apps/docs` build to static files. `scripts/compose-public-site.mjs` joins them into `dist/public-site` with the docs under `/docs`; `scripts/generate-agent-surfaces.mjs` adds the Markdown pages, `llms.txt` and the sitemap.
