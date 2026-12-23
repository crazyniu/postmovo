# Server state in the web app

TanStack Query owns every cached server read. `@openpost/query-catalog` defines the reads, their keys, how long they stay fresh, their retries, and which keys a mutation refreshes. `@openpost/api-contract` holds the generated API types.

## Keys

- A workspace read has the workspace ID and every parameter that changes the result in its key. Credentials never appear in a key.
- The whole cache is cleared when the signed-in person changes. Changing the workspace keeps the other workspace's entries, but never shows them.
- Unsaved edits, the selected workspace, dialogs and toasts stay outside Query.

## Freshness

- Ordinary state is fresh for 30 seconds and kept for 30 minutes; catalogues and capabilities are fresh for five minutes. Live post and job state polls every 15 seconds while work is active.
- Reads retry once on network failures, 408, 425, 429 and 5xx. Mutations do not retry unless the operation is known to be repeatable.
- Query functions pass their abort signal on. Refetching on focus is opt-in.
- A full entity in a response seeds its detail key. A mutation refreshes only the lists, dates, states, channels and totals it touches.

## Loading

- Each page has one loading boundary for its first view and starts its reads together.
- Without data, wait 150 ms, then show a loader shaped like the content. Page actions, tabs and filters stay usable.
- Cached data stays visible while it refreshes. A failed refresh keeps it and adds a small notice; a failed first read shows an error with Retry.
- Show an empty state only after a successful answer with no results.

## Outside Query

Uploads, downloads, streams, OAuth redirects, one-time tokens, health checks and AI generation stay in their own adapters. One resource never has both Query and a hand-written cache.

`GET /api/v1/app/bootstrap` answers sign-in, workspaces and the selected workspace's settings in one request. Without valid credentials it answers the anonymous shape.
