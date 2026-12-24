# Analytics Architecture

Analytics is an optional platform feature, not part of the core publishing adapter. Publishing, analytics, comments, and inboxes use separate interfaces so a network can support only the features its API allows.

This page is for contributors changing analytics collection, storage, or presentation boundaries.

## Boundaries

`platform.AnalyticsAdapter` is optional and declares account and PostMovo-managed content support plus required scopes. Its methods return normalized counters. Missing keys mean “not reported”; zero means the provider returned a measured zero. Every metric carries a unit, aggregation meaning, provider source, and reporting period where applicable.

PostMovo only tracks content published through PostMovo. There is no inventory for content published elsewhere: no provider history reads, no discovery jobs, and no external analytics sources. The publishing `platform.Adapter` remains unchanged. `platform.CommentAdapter` and `platform.EngagementAdapter` stay separate from analytics. Each read path has its own access checks, cursors, data limits, and audit records.

## What the numbers mean

- **Visibility** is one lifetime count per published output: post impressions when the network reports them, else views; YouTube always uses video views. It counts displays and plays, repeats included, not people.
- A measured zero is a number. A missing measurement stays missing, shows as `-` and never outranks a zero.
- A date range selects posts published in it. Their totals are lifetime totals and are never labelled as received in that range. Follower changes come from daily snapshots.
- Every channel counts for itself: a destination has its own publishing time, and one that failed takes nothing from the others.
- A post is read less often as it ages, so one read can bring the views of a fortnight. Trends share a gain evenly over the days since the read before it (`postmovo_post_gains.go`); booked on the day of the read it would look like a sudden success.
- Totals, rankings and channel rows cover the whole filtered set, never only the page that is loaded. A post sent to several channels takes one place among the top posts.
- Do not claim causes, unique audiences or benchmarks against other customers.

## Persistence

- `analytics_account_snapshots` stores immutable normalized account measurements.
- `analytics_rendition_snapshots` stores one total per published Rendition. Thread segment IDs are collected together and PostMovo's own replies are removed from reply totals.
- `analytics_sync_states` stores the latest metrics, collection status, safe error code, last attempt and success, next due time, and unchanged streak.

Snapshots include workspace and provider identity for scoped queries and deletion. Raw provider payloads, remote media, access tokens, bot credentials, and webhook secrets are intentionally discarded.

## Jobs and cadence

The worker handles `analytics_sweep`, `analytics_account_sync`, and `analytics_rendition_sync`. A partial unique job index prevents duplicate active work for the same subject. The sweep runs every 15 minutes, queues only due subjects, and always schedules its successor.

Account checks start on a daily cadence. `postmovo_read_times.go` owns when a post is read:

| Age of the post | Pause between reads |
| --------------- | ------------------- |
| under 6 hours   | 1 hour              |
| under 1 day     | 3 hours             |
| under 3 days    | 12 hours            |
| under 1 week    | 1 day               |
| under 30 days   | 3 days              |
| older           | 14 days             |

Reading ends after a year. X ends after a week, once a day, because every read is paid for. Pinterest answers for 90 days and stories for one day; both are never asked after that, not even by hand, because a failed read would replace their last numbers. YouTube never ends: its numbers must be deleted when they are not renewed (`dataretention.YouTubeCacheAge`).

A sweep looks at every post of the first week and takes at most 100 older ones that are due per Workspace, those that waited longest first. Unchanged results double the pause once (X: up to 8×, because every read is paid for). A channel and a post in its first week are still read at least once a day, and the pause never exceeds 20 days, so YouTube's numbers do not expire between two reads. Stored backoff and `Retry-After` apply to scheduled and manual refresh alike.

An explicit Workspace refresh collects published renditions of any age through the permission, readiness, deduplication, and rate-limit gates. A refresh of one post leaves out networks asked within the last five minutes, and X until its next turn.

A post its network cannot find is looked for every 3 hours during its first two days, because a new post can take a while to appear, and counts as gone after that. TikTok names a public video only once everyone can see it. `platform.PublicIDResolver` asks for that id before a read, once a day while there is none (`post_not_public`), and keeps it together with the link (`postmovo_public_ids.go`).

Permission and unsupported states do not consume provider quota. PostMovo re-evaluates them during sweeps so reconnects and newly added adapter support recover without manual database changes. Rate limits preserve the last successful values and use the provider's retry hint when available.

The sweep uniqueness rule applies to pending sweeps. A running sweep can queue its successor, and worker recovery marks a stale running sweep complete when that successor already exists. Do not broaden the sweep index to pending and processing rows without changing this lifecycle.

## API and UI

`GET /api/v1/analytics` reads stored data only. The account, sort, range, and offset are bound into the opaque next cursor. It returns flat content references for publications, metric metadata, and totals and trends calculated before content pagination. Account growth remains explicitly account-wide. Page reads never call a provider. A program gets no YouTube numbers: `analytics/postmovo_youtube.go` narrows the channels to the others (see [YouTube](approvals.md#youtube)).

`GET /api/v1/analytics/publications/{id}` answers for one post: every destination it went out on, also those without numbers and those the network no longer has, how its views grew, and whether a read is under way. The post's details in the app use it.

`POST /api/v1/analytics/refresh` requires editor access and reconsiders collection without bypassing provider gates. With `publication_id` it asks for that post only.

The API preserves engagement and exposure types. The frontend declarations are regenerated from Huma through OpenAPI. Analytics is intentionally not a first-class CLI or MCP workflow; their parity documentation continues to mark it unavailable rather than publishing a divergent contract.

## Reporting windows

Overview and exports share the same range contract. `days` accepts 7, 30, 90, 365, or 0 for all time. Existing requests still default to 30 days. A custom range supplies both `from` and `to` as inclusive UTC calendar dates and takes precedence over `days`. The server resolves an inclusive start and exclusive end, caps the interval at the current time, and rejects incomplete, inverted, or invalid dates. Pagination binds the requested dates as well as the preset and account.

All time begins at the earliest stored published post or analytics snapshot in the Workspace. It does not initiate provider history reads. Published-content inventory follows the time each destination went out; trends include only measurements captured within the selected interval. Lifetime counters and account-wide current measurements retain their existing scope labels, so choosing a historical interval never relabels a lifetime total as activity during that interval. Exports use the resolved interval, and the web URL preserves the selected preset or custom dates.
