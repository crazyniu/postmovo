# API Tokens

OpenPost API tokens are account credentials for the REST API, MCP clients, the CLI, and automation. Create one token per client in **Settings → API**, give it the narrowest scope and workspace boundary that works, and revoke it when that client no longer needs access.

## Create and store a token

1. Enter a name that identifies the client or job.
2. Choose a scope and, when possible, one workspace.
3. Choose 30 days, 90 days, one year, a custom expiration date, or **Never**. The server rejects dates in the past or more than one year away.
4. Create the token and copy the full secret from the one-time result.

The full secret is never stored in plaintext and cannot be shown again. OpenPost lists only a short prefix, scope, workspace boundary, creation time, last use, expiration, and active, expired, or revoked status. If the secret is lost, revoke it and create a replacement.

An omitted or JSON `null` `expires_at` uses the finite 90-day default. A token never expires only when it is created with **Never**, which sends `never_expires: true`; a request that also sets `expires_at` is rejected. Such tokens, like tokens from older versions that have no expiration, work until they are revoked. The settings list shows them as never expiring, and `postmovo auth token list` prints `never`. Prefer a dated token for automation you can rotate.

## REST scopes

Use an `Authorization: Bearer <token>` header. REST scopes are operation allowlists, not route-prefix guesses. Unknown operations and legacy Echo routes fail closed, except for the named instance-hosted upload-session content step returned by the documented create-session operation.

`api:read` permits the documented read operations for workspaces, workspace settings, publishing accounts, provider readiness and capabilities, social sets, media metadata and usage, publications and events, validation, and posting schedules.

`api:write` includes `api:read` and permits the publication create, edit, rendition, schedule, publish-now, and retry operations; the complete media upload-session flow (create, a returned instance-hosted content URL when applicable, and complete), metadata update, favorite, trash, restore, batch delete, and analysis-retry operations; social-set changes; and posting-schedule changes. It does not grant the older direct or batch upload routes, account administration, billing, identity, token-management, or arbitrary MCP access.

The generated [API reference](https://postmovo.com/docs/api-reference) is the source for paths and request bodies. A `403` from a valid token means its scope or workspace boundary does not permit that operation.

No scope lets a token send to YouTube or read YouTube data. See [YouTube](approvals.md#youtube).

## The API's own host

The API is at `https://api.postmovo.com/v1` (since 2026-12-24), set by `POSTMOVO_API_URL`. Scripts written earlier use `https://app.postmovo.com/api/v1`, which keeps answering. The web app, provider callbacks, incoming webhooks and `/oauth` use the app's address only.

`handlers/postmovo_api_host.go` runs before routing. On that host it maps `/v1/...` to the app's `/api/v1/...`. It also serves `/api/v1/...` and `/media/...` unchanged, because answers name the next upload step, schemas and media files relative to the host that was asked, and because the SDK and the n8n node add `/api/v1` to their base URL. `/openapi.json`, the API catalogue and `robots.txt` answer too. A person who opens any other address in a browser is sent to the guide; everything else answers 404.

Both addresses are one OAuth resource: an app with REST scopes may name either in a token request, and its token works on both. Without `resource` it gets the app's address.

The app and the API catalogue show `POSTMOVO_API_URL` when it is set (`api_url` in `GET /api/v1/feature-visibility`).

## MCP and CLI scopes

- `mcp:read` exposes only query operations through MCP.
- `mcp:full` adds MCP operations that change OpenPost or call a social provider. The MCP client still controls its approval prompt.
- `cli:full` preserves the CLI and existing automation contract. It has broad REST access, including account-level commands. A workspace binding limits workspace-owned resources and retains account-level abilities. An unbound token owned by an instance administrator may set `intent=certification_test` when starting provider authorization and `execution_intent=certification_test` when queuing publication work.

REST scopes cannot call MCP, and MCP scopes cannot be used as generic REST credentials. This separation keeps each credential tied to its real client contract.

## Workspace boundaries

A workspace-bound token can use workspace-owned resources only in that exact workspace, subject to the user's current role there. Losing workspace membership also removes that workspace access. Creating a workspace is unavailable to workspace-bound tokens. Account-level operations remain available when the token's scope permits them; for example, workspace binding does not narrow the broad account-level commands in `cli:full`. An all-workspace token follows the account into workspaces joined later and retains the account-level commands allowed by its scope, so reserve it for deliberate account-wide automation.

The browser CLI approval page lets the user choose a workspace or all workspaces. The backend verifies current membership before saving a bound approval. CLI and MCP approval endpoints require a signed-in browser session, so an existing bearer token cannot authorize a new credential. See the [CLI guide](https://postmovo.com/docs/automate/cli) for the CLI device flow.

## Rotation and revocation

Create the replacement first, update the client, confirm it works, and then revoke the old token. Revocation is immediate and irreversible. Expired and revoked tokens are rejected before the requested operation runs, and their full secrets never appear in lists, logs, or activity views.
