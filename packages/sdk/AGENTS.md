# @postmovo/sdk: rules for coding agents

TypeScript client for the PostMovo API. Node 20+, Bun, or Cloudflare Workers. No runtime dependencies.

## Install and auth

```sh
npm install @postmovo/sdk
```

```ts
import { PostMovo } from "@postmovo/sdk";

const postmovo = new PostMovo({
  token: process.env.POSTMOVO_TOKEN,
  workspaceId: process.env.POSTMOVO_WORKSPACE_ID,
});
```

- Environment fallbacks: `POSTMOVO_TOKEN`, `POSTMOVO_WORKSPACE_ID` (then `POSTMOVO_WORKSPACE`), `POSTMOVO_URL` (then `POSTMOVO_INSTANCE`).
- Default origin is `https://api.postmovo.com`. For self-hosting set `baseUrl` to the origin, without `/api/v1`.
- Never hardcode or log the token. The SDK refuses HTTP origins unless `allowInsecureHttp: true`.
- `postmovo.workspaceId()` returns the default workspace or throws `missing_config`.
- Find IDs with `postmovo.workspaces.list()` and `postmovo.accounts.list(workspaceId)`.

## Publish flow

Create, validate, publish or schedule, then wait. Creating never publishes.

```ts
const draft = await postmovo.posts.create({
  workspace_id: postmovo.workspaceId(),
  title: "Launch day",
  content_profile: "short_text",
  source_text: "We just shipped the new import flow.",
  social_account_ids: ["acc_linkedin"],
});
await postmovo.posts.validate(draft.id, { throwOnInvalid: true });
const action = await postmovo.posts.publishNow(draft.id, draft.revision);
if (action.job_id) await postmovo.jobs.wait(action.job_id);
const post = await postmovo.posts.wait(draft.id);
```

- To publish later, set `scheduled_at` on `create` or `update`, then call `posts.schedule(id, revision)`. A scheduled job stays pending until its time, so do not `jobs.wait` for it in a short-lived process.
- Media: `postmovo.media.upload({ workspaceId, file, filename, mimeType, altText })`, then pass `media: [{ media_id: asset.id }]` to `create`.
- Per-account changes: `posts.upsertVariants(id, revision, variants)` replaces the whole destination set, so send every variant to keep. Read `accounts.destinationOptions(accountId)` before writing provider `settings`.
- `posts.retryFailed(id)` retries only failed variants. Never call `publishNow` again to retry.

## Revisions, retries, errors

- `publishNow`, `schedule`, `cancel`, and `remove` take the `revision` you last read. A stale value throws `conflict`: re-read the post, reconcile, then retry.
- The SDK retries one failed `GET` (429 or 5xx). It never retries a write. If a write response is lost, read the post first and write again only if the change is missing.
- `jobs.wait` throws `operation_failed` if the job fails, and `timeout` if it runs too long. It never reruns the action.
- A finished job does not mean every network published. Use `summarizePost(post)`: status is `complete`, `partial`, or `pending`. An outcome of `unknown` needs a read of the post or the network before any retry.
- Catch `PostMovoError` and switch on `error.code` and `error.disposition` (`never`, `after-delay`, `after-reconnect`, `reconcile-first`). Wait `retryAfterMs` on `rate_limited`. `reconcile-first` means the request may have run.
- Inbox actions: reuse the same `client_operation_id` when resending an interrupted action, or a reply can post twice.
- Tracked links: `links.create(workspaceId, requestId, links)` returns the first result when you repeat the same `requestId` and links. Creating a link never changes a post, so put `short_url` in the text yourself. `links.update` replaces every editable field.
- Store the post ID and `job_id` in your job output so a rerun checks instead of creating again.

## Read more

- Exported types, errors, and helpers carry JSDoc in `dist/*.d.ts`.
- Index for agents: https://postmovo.com/docs/llms.txt
- Markdown pages (append `.md`):
  - https://postmovo.com/docs/automate/sdk/index.md
  - https://postmovo.com/docs/automate/sdk/posts.md
  - https://postmovo.com/docs/automate/sdk/resources.md (every method and type)
  - https://postmovo.com/docs/automate/sdk/reliability.md
