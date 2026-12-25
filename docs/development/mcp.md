# MCP server

How the MCP endpoint works and why. For customers: [AI assistants](https://postmovo.com/docs/mcp). Every tool with its parameters is in the generated [tool reference](https://postmovo.com/docs/mcp/mcp-guide/tool-reference); it is not repeated here.

## Endpoints

```txt
POST /mcp       # every operation as its own tool (default)
POST /mcp/code  # compact: search, query, execute
```

JSON-RPC over HTTP with `Authorization: Bearer <session or API token>`. The server answers `ping`, and `notifications/*` with `202` and no body. A successful tool call returns its text summary plus `structuredContent`, repeated as a JSON text block for clients that read text only. Private `_meta` values, such as upload tickets, never enter that text.

The server rejects untrusted browser origins, bodies that are not JSON or too large, unknown protocol versions and tokens without an MCP scope. `cli:full` tokens are accepted, so the `postmovo-mcp` proxy works.

`OPENPOST_MCP_MODE` decides what `/mcp` lists: `direct` (default), `search`, or `both`. It never changes permissions.

`?tools=list_posts,create_post` in either address makes `tools/list` return only the named tools, at most 50; on `/mcp/code` they come beside the search tools. Unknown names are left out and named in the `initialize` instructions. It saves context and grants nothing: the scope still decides, and a tool that is not listed can still be called by its name (`postmovo_mcp_selection.go`).

### The compact surface

- `search_operations` takes a plain question and returns up to ten operations with their schemas, safety annotations and the tool that runs them (`executionTool`). It returns nothing for an ambiguous change instead of guessing.
- `query_operation` runs read-only operations only; `execute_operation` runs only those that change something. The server checks this against the catalogue before it dispatches, so a client can ask for approval on `execute_operation` as a whole.
- Both go through the same authorisation, workspace check, validation, quota and log as the direct tools.
- The render tools stay listed directly, because clients need their metadata to load the widget.

The compact surface does not run code written by a model: the server has no sandbox for it.

### The endpoint's own host

The endpoint is `https://mcp.postmovo.com` (since 2026-12-24), set by `POSTMOVO_MCP_URL`. Assistants connected earlier use `https://app.postmovo.com/mcp`, which keeps answering.

`handlers/postmovo_mcp_host.go` runs before routing. On that host it maps `/` and `/mcp` to the app's `/mcp`, and `/code` and `/mcp/code` to `/mcp/code`. It also serves the OAuth metadata, the server card and `robots.txt`. A person who opens the address in a browser is sent to the setup guide; everything else answers 404, so the app itself never shows there.

- **Metadata names the address the client used.** Clients such as VS Code refuse protected-resource metadata whose `resource` differs from the configured URL.
- **One authorization server.** Sign-in, consent, tokens and the `iss` in redirects stay on the app's address.
- **Both addresses are one resource.** A client may request a token for either, and a token issued for one is accepted on the other. Other audiences are refused.
- **The app, the server card and the API catalogue show `POSTMOVO_MCP_URL`** when it is set (`mcp_url` in `GET /api/v1/feature-visibility`), and the app's `/mcp` otherwise.

## Sign-in and scopes

```txt
GET /.well-known/oauth-protected-resource[/mcp[/code]]
GET /.well-known/oauth-authorization-server
GET /oauth/authorize
POST /oauth/token
POST /oauth/register
```

- The flow is OAuth with PKCE (`S256`). A request without a scope gets `mcp:full`. The approval page can bind the token to one workspace; every tool then refuses another `workspace_id`.
- An access token lasts 90 days and comes with a refresh token (`op_renew_…`) that lasts 180 days. Renewing replaces both tokens in the same `api_tokens` row, so a person sees one entry per tool, and revoking it ends every token. A sign-in that an organization's identity provider vouched for has no refresh token.
- `mcp:read` lists and runs read-only operations and the `review_schedule` prompt. It never gets `execute_operation` or the upload ticket, and a cached call to a changing tool is refused.
- Any client that follows the standard can start the flow: with a client-metadata URL, by registering itself, or with any typed name when it returns to an app on the person's computer or to ChatGPT. The client's name is shown on the approval page and in Settings, never used to decide access.
- `/oauth/register` (RFC 7591) answers with a client ID that holds the tool's name and return addresses, signed with a key derived from the JWT secret. Nothing is stored, so tools that register again on every start leave nothing behind; a changed JWT secret makes them register once more. Every registered tool is a public client that may ask for both MCP scopes.
- Return addresses are HTTPS, `http://localhost` and loopback addresses on any port, or the link of an editor listed in `internal/oauthredirect`.
- An unauthenticated request gets `WWW-Authenticate` and `_meta["mcp/www_authenticate"]`. Redirects carry the issuer as `iss` (RFC 9207).
- A server card is served at `/.well-known/mcp/server-card.json`. It leaves sign-in to the OAuth metadata.

## Tools

Tools speak of posts and variants. The older names (`create_publication`, `renditions` and so on) are removed and refused. REST, CLI and the database keep publication and rendition.

- **Changes are safe to repeat.** An operation with `idempotency_key` replays its stored result. `delete_post`, `publish_post_now`, `delete_media` and `delete_comment` need a second call with `confirm=true`; the first only describes the effect.
- **Results.** A post change returns a status and `job_id` (empty without background work); `detail: full` returns the whole post. Failures name the kind, the message and what to do, never a network's raw answer.
- **Lists.** `list_posts` and `list_media` return 20 items (at most 100), `list_post_events` 100 (at most 200), each with `has_more`, `next_cursor` and `total_count`. `list_variant_comments` returns 50 (at most 100) in the network's order.
- **Media.** `upload_media_from_url` refuses private and local addresses. `upload_media_base64` takes 8 MiB. A client with a shell sends a file of up to 5 GB straight to storage: `create_media_upload` answers one signed request, `complete_media_upload` checks and saves the file. On an instance that keeps media on its disk the request goes to the upload address and is final. Clients with widgets use `render_local_media_upload`: its picker gets a ticket for one use within ten minutes, bound to the workspace and the person. All of them run the normal upload checks and quota.
- **YouTube.** Videos and comment replies wait for the person's approval in the app; the answer has `awaiting_approval` and the link. See [approvals](./approvals.md#youtube).
- **Limits.** Plans, quotas, membership and channel ownership are checked as in the web app.
- **PostMovo's own tools** (analytics, connect links, tags, templates, ideas board, uploads, deleting from a network, channel settings, approvals, posting times, saved texts and feeds) are one table in `postmovo_mcp_tools.go`. Each entry holds its schema, its answer's type and the REST handler method it calls, so permissions and limits have one owner. No tool approves a post: an assistant asks with `request_approval`, a person decides.
- **Connecting.** `list_accounts` marks a channel with `needs_reconnect`. `create_connect_link` answers a 30-minute page for the person; the assistant never sees a sign-in.
- **Analytics.** `get_analytics` reads stored numbers. A number no network reported is left out, never zero.
- **Docs.** `search_docs` searches the sections of `https://postmovo.com/docs/llms-full.txt`, read at most every six hours. The question stays on the server. While the file cannot be read, the built-in page list answers.
- **Not offered:** disconnecting channels, bulk changes, webhook settings. An assistant sends people to the app with `get_dashboard_link`.

Calls are stored in `mcp_tool_calls` with the client, the result and the duration, and shown in Settings; `GET /api/v1/mcp/activity` returns them.

### Widgets

`render_scheduler_widget` and `render_local_media_upload` load `ui://widget/…` resources: self-contained `text/html;profile=mcp-app` pages. The standard keys are under `_meta.ui`; the older ChatGPT names are mirrored under `_meta["openai/…"]`, with the content policy in camelCase and snake_case respectively. The upload picker calls `create_local_media_upload_ticket`, which only the widget can see.

## Errors

JSON-RPC errors are for protocol failures: a malformed request (`-32600`, `-32700`), an unknown tool, arguments that do not match the schema (`-32602`), or a result that breaks the advertised schema (`-32603`).

A failure while a tool runs is a result with `isError: true`, so the model can read it and recover. The first text block is the message, the second repeats it with a stable code:

```json
{
  "error": {
    "code": "workspace_role_required",
    "message": "this action needs edit access to this workspace",
    "status": 403,
    "retryable": false
  }
}
```

`issues` repeats the REST problem's field errors, and `next` says how to get out of it where that is known, for example `reconnect_required` or `revision_conflict`. `retryable` is true only when the same call can work a moment later.

Codes match the REST problem `code` where both share a check: `workspace_id_required`, `workspace_access_denied`, `workspace_role_required`, `workspace_outside_token_scope`, `not_found`, `invalid_input`, `revision_conflict`, `invalid_lifecycle_state`, `provider_readiness`, `temporary_unavailable`. A change with an `mcp:read` token returns `insufficient_scope`. Everything else is `invalid_arguments` or `internal_error`.

## Local proxy

`postmovo-mcp` from the CLI module forwards JSON-RPC between stdin/stdout and the remote `/mcp`, with the profile and token of the CLI. It reads newline-delimited JSON and the older `Content-Length` framing.
